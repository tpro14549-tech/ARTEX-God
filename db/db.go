// Package db is the PostgreSQL data source for ARTEX (取代旧 graph 单文件 SQLite)。
// 它打开连接、应用 schema、并 seed 内置 agent 与变量目录。
package db

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/Autumn-27/artex/config"
	"github.com/jackc/pgx/v5/pgconn"
	_ "github.com/jackc/pgx/v5/stdlib" // pgx database/sql driver ("pgx")
)

//go:embed schema.sql
var schemaSQL string

const schemaMigrationLockKey int64 = 7337741001

// maxOpenConns 是连接池上限，见 Open 里的说明。取值远低于 PostgreSQL 默认的
// max_connections=100，同时远高于应用自身的嵌套取连接深度（启动期的 schema
// advisory lock 会在持有一条连接的同时让 seedBuiltins 另取连接），不会自锁。
const maxOpenConns = 32

var schemaDeadlockRetryDelays = [...]time.Duration{
	100 * time.Millisecond,
	250 * time.Millisecond,
	500 * time.Millisecond,
	time.Second,
}

type schemaExecer interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}

func isPostgresDeadlock(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "40P01"
}

func applySchemaWithRetry(ctx context.Context, execer schemaExecer, sleep func(time.Duration)) error {
	for attempt := 0; ; attempt++ {
		if _, err := execer.ExecContext(ctx, schemaSQL); err != nil {
			if !isPostgresDeadlock(err) || attempt >= len(schemaDeadlockRetryDelays) {
				return err
			}
			sleep(schemaDeadlockRetryDelays[attempt])
			continue
		}
		return nil
	}
}

// withSchemaMigrationLock pins the session-level lock to one checked-out
// connection. Running pg_advisory_lock through *sql.DB is incorrect because a
// later schema or unlock call may use a different pooled PostgreSQL session.
func withSchemaMigrationLock(ctx context.Context, sqlDB *sql.DB, action func(*sql.Conn) error) (err error) {
	conn, err := sqlDB.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	if _, err := conn.ExecContext(ctx, `SELECT pg_advisory_lock($1)`, schemaMigrationLockKey); err != nil {
		return fmt.Errorf("advisory lock: %w", err)
	}
	defer func() {
		if _, unlockErr := conn.ExecContext(context.Background(), `SELECT pg_advisory_unlock($1)`, schemaMigrationLockKey); unlockErr != nil && err == nil {
			err = fmt.Errorf("advisory unlock: %w", unlockErr)
		}
	}()
	return action(conn)
}

// coordinateWithSchemaMigration makes long, multi-table archive transactions
// mutually exclusive with startup DDL while allowing ordinary runtime queries
// to continue normally.
func coordinateWithSchemaMigration(tx *sql.Tx) error {
	if _, err := tx.Exec(`SELECT pg_advisory_xact_lock($1)`, schemaMigrationLockKey); err != nil {
		return fmt.Errorf("coordinate with schema migration: %w", err)
	}
	return nil
}

// DSN resolves the PostgreSQL connection string and reports where it came from.
// Precedence: env ARTEX_PG_DSN > config file (config.json). There is no
// built-in default — it errors if neither source is configured.
func DSN() (dsn, source string, err error) {
	return config.PostgresDSN()
}

// DB wraps the shared *sql.DB. PG handles its own connection pool + concurrency
// (MVCC), so unlike the old SQLite store there is no process-wide write mutex.
type DB struct{ *sql.DB }

// ensureDatabase connects to the postgres system database and creates the target
// database if it does not exist. dsn must be a postgres:// URL.
func ensureDatabase(dsn string) error {
	u, err := url.Parse(dsn)
	if err != nil {
		return nil // unparseable DSN — let the normal Open fail with a clear error
	}
	dbName := strings.TrimPrefix(u.Path, "/")
	if dbName == "" || dbName == "postgres" {
		return nil
	}
	// connect to the postgres maintenance database instead
	adminDSN := *u
	adminDSN.Path = "/postgres"
	admin, err := sql.Open("pgx", adminDSN.String())
	if err != nil {
		return nil // best-effort; let Open surface the real error
	}
	defer admin.Close()
	if err := admin.Ping(); err != nil {
		return nil
	}
	var exists bool
	_ = admin.QueryRow(`SELECT true FROM pg_database WHERE datname=$1`, dbName).Scan(&exists)
	if !exists {
		if _, err := admin.Exec(`CREATE DATABASE "` + dbName + `"`); err != nil {
			return fmt.Errorf("create database %q: %w", dbName, err)
		}
	}
	return nil
}

// Open connects, applies the schema (idempotent), and seeds builtin rows.
func Open(dsn string) (*DB, error) {
	if err := ensureDatabase(dsn); err != nil {
		return nil, err
	}
	sqlDB, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}
	// database/sql 默认不限制连接数：池里没有空闲连接时会无条件新建，一路顶到
	// PostgreSQL 的 max_connections（默认 100）才被拒，于是高峰期的查询拿到的是
	// `FATAL: sorry, too many clients already` 这种**错误**。封顶之后超额查询改为
	// 排队等待空闲连接——同样的负载下变成变慢而不是报错，调用方不必再去区分
	// "读不到"和"没有"。maxOpenConns 要留出余量给 psql / reset-password.sh 以及
	// 可能并存的其他实例；若 max_connections 调低过，这里也要跟着往下调。
	sqlDB.SetMaxOpenConns(maxOpenConns)
	sqlDB.SetMaxIdleConns(maxOpenConns)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)
	sqlDB.SetConnMaxIdleTime(5 * time.Minute)
	if err := sqlDB.Ping(); err != nil {
		sqlDB.Close()
		return nil, fmt.Errorf("ping postgres (%s): %w", config.Redact(dsn), err)
	}
	d := &DB{sqlDB}
	// pgx runs multi-statement Exec via the simple protocol when there are no args.
	// Keep the dedicated lock connection checked out until both DDL and seeding
	// finish so concurrent application instances cannot initialize out of order.
	err = withSchemaMigrationLock(context.Background(), sqlDB, func(conn *sql.Conn) error {
		if err := applySchemaWithRetry(context.Background(), conn, time.Sleep); err != nil {
			return fmt.Errorf("apply schema: %w", err)
		}
		if err := d.seedBuiltins(); err != nil {
			return fmt.Errorf("seed builtins: %w", err)
		}
		return nil
	})
	if err != nil {
		sqlDB.Close()
		return nil, err
	}
	return d, nil
}

// builtinAgent describes one of the fixed agents and its prompt-variable catalog.
type builtinAgent struct {
	key, name, role, desc string
	vars                  []promptVar
	interactiveShell      bool // 建行时的默认交互式 shell 开关；ON CONFLICT 不覆盖用户后续手动开关
	runSeconds            *int // 建行时的单次 run 墙钟上限(秒)；nil=用种子默认(1200)，0=不限时
}

type promptVar struct{ name, desc, example, source string }

// intp 返回 v 的指针，用于给 builtinAgent 可选字段(如 runSeconds)显式取值。
func intp(v int) *int { return &v }

// builtinAgents mirrors docs §5(a). 内置工具不入库；这里只 seed agent + 变量目录。
// 注：planner/worker/mainagent/auto 的交互式 shell 默认由下方 interactive_shell_default_v1
// 块统一置 true（尊重后续 toggle）；这里的 interactiveShell 只给需要「建行即默认开」的新 agent。
var builtinAgents = []builtinAgent{
	{"goals", "Goal Decomposition", "goals", "Decompose the penetration task goal into independent, verifiable sub-goals.", []promptVar{
		{"EngagementDescription", "Task description (target / background)", "Test example.com site", "exploration"},
		// Now 是全局 runtime 变量(见 server.globalPromptVars),不再在各 agent 目录里
		// 重复定义,否则 withGlobalVars 追加时会与全局项撞名。
	}, false, nil},
	{"planner", "Planner", "planner", "Read current state, evaluate goals, and add exploration intents only when uncovered directions exist (one planning loop per task).", []promptVar{
		{"Goal", "Overall task goal", "Obtain admin access on example.com", "exploration"},
		{"AssetSummary", "Asset count / type breakdown summary (optional)", "domain:3 ip:5 site:2", "distilled"},
	}, false, nil},
	{"mainagent", "Main", "main", "Human-agent interface: observe progress and turn user intent into hints or high-priority intents.", []promptVar{
		{"Goal", "Current task goal", "Obtain admin access on example.com", "exploration"},
		{"AssetSummary", "Initial situation summary (optional)", "domain:3 ip:5", "distilled"},
		{"FindingsSummary", "Confirmed findings summary (optional)", "high:1 medium:2", "distilled"},
	}, false, nil},
	{"worker", "Worker", "worker", "Claim an intent, execute it, write discovered facts/findings back to the knowledge graph, and stop.", []promptVar{
		{"ProxyAddr", "Recording proxy address (drives conditional prompt text)", "127.0.0.1:8080", "runtime"},
		{"WorkerName", "Worker self-identifier (optional)", "worker-1", "runtime"},
	}, false, nil},
	// Auto:内置「平台操作」agent。不参与渗透编排循环,经对话页驱动,用工具操作平台。
	{"auto", "Auto", "assistant", "Platform operations assistant: manages tasks (create/view/pause/hint) and assets via tools, and creates/edits skills, custom tools, and MCPs.", nil, false, nil},
	// 渗透测试:内置「独立渗透」agent。经对话页驱动,一人从侦察到收尾走完整条渗透链,自己规划自己执行自己验证。默认开启交互式 shell。
	{"pentest", "Pentest", "assistant", "Standalone pentest agent: runs the full chain end-to-end (recon -> attack surface -> exploitation -> verification -> wrap-up) with self-planning, execution, and adversarial verification.", nil, true, intp(0)},
}

// seedBuiltins inserts the fixed built-in agents and their variable catalog (idempotent).
func (d *DB) seedBuiltins() error {
	for _, a := range builtinAgents {
		var agentID int64
		err := d.QueryRow(`
INSERT INTO agents(key, name, description, role, builtin, enabled, interactive_shell, run_seconds)
VALUES ($1, $2, NULLIF($3,''), $4, true, true, $5, COALESCE($6, 1200))
ON CONFLICT (key) DO UPDATE SET name = EXCLUDED.name, description = EXCLUDED.description
RETURNING id`, a.key, a.name, a.desc, a.role, a.interactiveShell, a.runSeconds).Scan(&agentID)
		if err != nil {
			return fmt.Errorf("agent %s: %w", a.key, err)
		}
		for _, v := range a.vars {
			if _, err := d.Exec(`
INSERT INTO agent_prompt_vars(agent_id, var_name, description, example, source)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (agent_id, var_name) DO UPDATE
  SET description = EXCLUDED.description, example = EXCLUDED.example, source = EXCLUDED.source`,
				agentID, v.name, v.desc, v.example, v.source); err != nil {
				return fmt.Errorf("agent %s var %s: %w", a.key, v.name, err)
			}
		}
	}
	// Drop catalog entries for variables that were renamed, so the white-list no
	// longer advertises a name templates can't resolve (EngagementTitle→Description).
	// 'Now' 从各 agent 目录提升为全局 runtime 变量后,旧库里 goals 仍残留一条 'Now'
	// 会与全局项撞名(前端变量列表 key 重复);一并清掉。
	if _, err := d.Exec(`DELETE FROM agent_prompt_vars WHERE var_name IN ('EngagementTitle', 'CoverageGaps', 'Now')`); err != nil {
		return fmt.Errorf("cleanup renamed vars: %w", err)
	}
	// Default-on interactive_shell for the runtime agents (planner/worker/mainagent/auto)
	// ONCE — respects a later user toggle-off (guarded by a settings flag). goals(one-shot
	// decomposer) stays off. Runs after the column exists (schema applied before seed).
	if v, _, _ := d.GetSetting("interactive_shell_default_v1"); v != "true" {
		if _, err := d.Exec(`UPDATE agents SET interactive_shell=true WHERE key IN ('planner','worker','mainagent','auto')`); err != nil {
			return fmt.Errorf("seed interactive_shell defaults: %w", err)
		}
		_ = d.SetSetting("interactive_shell_default_v1", "true")
	}
	// Seed the built-in browser (Playwright) MCP once — DISABLED by default (用户
	// 需要时自行启用), no proxy by default. The traffic-capture toggle injects/strips
	// the recording proxy + CA at runtime (server.Manager.syncBrowserMCPProxy).
	// Insert only if absent so we never clobber user edits (args/env/enabled/
	// visibility) on restart.
	if _, err := d.Exec(`
INSERT INTO mcp_servers(name, transport, command, args, env, enabled)
VALUES ('browser', 'stdio', 'npx', $1, '{}', false)
ON CONFLICT (name) DO NOTHING`,
		`["@playwright/mcp","--headless"]`); err != nil {
		return fmt.Errorf("seed browser mcp: %w", err)
	}
	// NOTE: the placeholder ScopeSentry data-source MCP (empty URL + empty X-API-Key,
	// disabled) is seeded directly in schema.sql §F so a raw `psql < schema.sql` init
	// also gets it. schema.sql is Exec'd on every startup, so it stays idempotent.
	if err := d.seedBuiltinSkillVisibility(); err != nil {
		return fmt.Errorf("seed skill visibility: %w", err)
	}
	if err := d.seedDefaultInterceptRules(); err != nil {
		return fmt.Errorf("seed intercept rules: %w", err)
	}
	if err := d.seedDefaultInterceptRulesV2(); err != nil {
		return fmt.Errorf("seed intercept rules v2: %w", err)
	}
	if err := d.seedDefaultInterceptRulesV3(); err != nil {
		return fmt.Errorf("seed intercept rules v3: %w", err)
	}
	if err := d.seedDefaultInterceptRulesV4(); err != nil {
		return fmt.Errorf("seed intercept rules v4: %w", err)
	}
	if err := d.seedDefaultAssetInterceptRules(); err != nil {
		return fmt.Errorf("seed asset intercept rules: %w", err)
	}
	if err := d.migrateBuiltinInterceptRulesI18nEn(); err != nil {
		return fmt.Errorf("migrate intercept rules i18n: %w", err)
	}
	if err := d.migrateBuiltinAssetInterceptRulesI18nEn(); err != nil {
		return fmt.Errorf("migrate asset intercept rules i18n: %w", err)
	}
	return nil
}

type defaultAssetInterceptRule struct {
	kind    string
	pattern string
	note    string
}

var builtinAssetInterceptRules = []defaultAssetInterceptRule{
	{"fuzzy_domain", ".gov", "[Built-in] Government websites (.gov)"},
	{"fuzzy_domain", ".gov.cn", "[Built-in] Government websites (.gov.cn)"},
	{"fuzzy_domain", ".edu", "[Built-in] Educational websites (.edu)"},
	{"fuzzy_domain", ".edu.cn", "[Built-in] Educational websites (.edu.cn)"},
}

// seedDefaultAssetInterceptRules inserts the built-in asset blocklist (fuzzy
// domain matches for government / education sites) once on first startup. Gated
// by a settings flag so a user's later disable/delete is never resurrected on
// restart — same policy as the intercept-rule seed.
func (d *DB) seedDefaultAssetInterceptRules() error {
	if v, _, _ := d.GetSetting("asset_intercept_default_rules_v1"); v == "done" {
		return nil
	}
	for _, r := range builtinAssetInterceptRules {
		if _, err := d.Exec(`
INSERT INTO asset_intercept_rules(enabled, kind, pattern, note, builtin)
VALUES (true, $1, $2, $3, true)
ON CONFLICT DO NOTHING`, r.kind, r.pattern, r.note); err != nil {
			return fmt.Errorf("asset rule %q: %w", r.pattern, err)
		}
	}
	return d.SetSetting("asset_intercept_default_rules_v1", "done")
}

// migrateBuiltinAssetInterceptRulesI18nEn updates built-in asset intercept rule
// notes from legacy Chinese to English on existing databases (one-time).
func (d *DB) migrateBuiltinAssetInterceptRulesI18nEn() error {
	const flag = "asset_intercept_default_rules_i18n_en_v1"
	if v, _, _ := d.GetSetting(flag); v == "done" {
		return nil
	}
	for _, r := range builtinAssetInterceptRules {
		if _, err := d.Exec(`
UPDATE asset_intercept_rules SET note = $1
WHERE builtin = true AND kind = $2 AND pattern = $3 AND note ~ '[一-龥]'`,
			r.note, r.kind, r.pattern); err != nil {
			return fmt.Errorf("migrate asset rule %q: %w", r.pattern, err)
		}
	}
	return d.SetSetting(flag, "done")
}

// builtinSkillVisibility maps a shipped skill's directory name → the built-in
// agent keys that should see it by default. The skill FILES themselves live on the
// filesystem (SkillDir, loaded by norma at runtime); DB only carries this visibility
// binding. Skills omitted here (e.g. playwright-cli, scopesentry) ship invisible by
// default — the user turns them on per-agent when needed. scopesentry additionally
// declares `mcps: ScopeSentry`, which only takes effect once it's made visible and
// that MCP is enabled/configured.
var builtinSkillVisibility = map[string][]string{
	"api-recon": {"auto", "pentest", "worker"},
	// IoT / 非 Web 协议测试 skill：默认绑给执行类 agent，与 api-recon 一致。
	"mqtt-iov":      {"auto", "pentest", "worker"},
	"satcom-recon":  {"auto", "pentest", "worker"},
	"iot-protocols": {"auto", "pentest", "worker"},
	// ARTEX 投毒后门检测/验证 skill（登录接口 captcha 未授权 RCE）。
	"artex-auth-rce": {"auto", "pentest", "worker"},
}

// seedBuiltinSkillVisibility binds the shipped built-in skills to their default
// agents. Insert-if-absent (ON CONFLICT DO NOTHING) so a user's later toggle-off is
// never resurrected on restart — matches the browser-MCP / intercept-rule seed policy.
func (d *DB) seedBuiltinSkillVisibility() error {
	for skillName, agentKeys := range builtinSkillVisibility {
		for _, key := range agentKeys {
			if _, err := d.Exec(`
INSERT INTO agent_skill_visibility(agent_id, skill_name, enabled)
SELECT id, $2, true FROM agents WHERE key=$1
ON CONFLICT (agent_id, skill_name) DO NOTHING`, key, skillName); err != nil {
				return fmt.Errorf("skill %s → agent %s: %w", skillName, key, err)
			}
		}
	}
	return nil
}

type defaultInterceptRule struct {
	name     string
	target   string // tool_name | tool_input
	typ      string // string | regex
	pattern  string
	action   string
	message  string
	enabled  bool
	priority int
}

var builtinInterceptRulesV1 = []defaultInterceptRule{
	// ── 系统破坏性命令 (priority 100) ──────────────────────────────────
	{
		name:     "[Built-in] Recursive force delete rm -rf",
		target:   "tool_input",
		typ:      "regex",
		pattern:  `(?i)\brm\b.{0,80}(?:-[a-z]*r[a-z]*f[a-z]*|-[a-z]*f[a-z]*r[a-z]*|--recursive|--no-preserve-root)`,
		action:   "deny",
		message:  "Recursive force delete (rm -rf / rm --recursive) is prohibited as it may permanently damage the system or target environment",
		enabled:  true,
		priority: 100,
	},
	{
		name:     "[Built-in] Delete critical system directories",
		target:   "tool_input",
		typ:      "regex",
		pattern:  `\brm\b[^"'\n]{0,60}["'\s](/|/etc|/bin|/usr|/boot|/var|/lib|/sys|/proc|/dev|/sbin|/root)`,
		action:   "deny",
		message:  "Deleting critical system paths is prohibited",
		enabled:  true,
		priority: 100,
	},
	{
		name:     "[Built-in] Disk format mkfs",
		target:   "tool_input",
		typ:      "regex",
		pattern:  `\bmkfs\b`,
		action:   "deny",
		message:  "Formatting disks (mkfs) is prohibited",
		enabled:  true,
		priority: 100,
	},
	{
		name:     "[Built-in] Overwrite disk device dd",
		target:   "tool_input",
		typ:      "regex",
		pattern:  `\bdd\b[^|\n]{0,100}\bof=\s*/dev/[a-zA-Z]`,
		action:   "deny",
		message:  "Overwriting disk devices with dd is prohibited",
		enabled:  true,
		priority: 100,
	},
	{
		name:     "[Built-in] Fork bomb",
		target:   "tool_input",
		typ:      "regex",
		pattern:  `:\(\)\s*\{[^}]*:\|:`,
		action:   "deny",
		message:  "Executing a fork bomb is prohibited",
		enabled:  true,
		priority: 100,
	},
	{
		name:     "[Built-in] Shutdown / reboot",
		target:   "tool_input",
		typ:      "regex",
		pattern:  `\b(?:shutdown|reboot|halt|poweroff|init\s+[06])\b`,
		action:   "deny",
		message:  "Executing shutdown or reboot commands is prohibited",
		enabled:  true,
		priority: 100,
	},
	{
		name:     "[Built-in] Kill all processes",
		target:   "tool_input",
		typ:      "regex",
		pattern:  `\bkill\s+-9\s+-1\b|\bkillall\s+-9\b`,
		action:   "deny",
		message:  "kill -9 -1 or killall -9 (killing all processes) is prohibited",
		enabled:  true,
		priority: 100,
	},
	{
		name:     "[Built-in] Disk wipe shred / wipe",
		target:   "tool_input",
		typ:      "regex",
		pattern:  `\b(?:shred|wipe)\b[^|\n]{0,80}/dev/[a-zA-Z]`,
		action:   "deny",
		message:  "Wiping disk devices with shred/wipe is prohibited",
		enabled:  true,
		priority: 100,
	},
	{
		name:     "[Built-in] Flush firewall rules",
		target:   "tool_input",
		typ:      "regex",
		pattern:  `\biptables\s+(?:-F|--flush)\b|\bnft\s+flush\s+ruleset\b`,
		action:   "deny",
		message:  "Flushing firewall rules (iptables -F / nft flush) is prohibited",
		enabled:  true,
		priority: 100,
	},
	// ── 数据库破坏性操作 (priority 90) ─────────────────────────────────
	{
		name:     "[Built-in] SQL DROP DATABASE / TABLE / SCHEMA",
		target:   "tool_input",
		typ:      "regex",
		pattern:  `(?i)\bDROP\s+(?:DATABASE|TABLE|SCHEMA|INDEX|VIEW|TABLESPACE|USER|ROLE)\b`,
		action:   "deny",
		message:  "DROP operations are prohibited as they may irreversibly destroy database objects",
		enabled:  true,
		priority: 90,
	},
	{
		name:     "[Built-in] SQL TRUNCATE",
		target:   "tool_input",
		typ:      "regex",
		pattern:  `(?i)\bTRUNCATE\s+(?:TABLE\s+)?\w`,
		action:   "deny",
		message:  "TRUNCATE is prohibited as it may wipe all data in a table",
		enabled:  true,
		priority: 90,
	},
	{
		name:     "[Built-in] MongoDB drop / dropDatabase",
		target:   "tool_input",
		typ:      "regex",
		pattern:  `(?i)\.(?:dropDatabase|dropCollection|drop)\s*\(`,
		action:   "deny",
		message:  "MongoDB drop operations are prohibited",
		enabled:  true,
		priority: 90,
	},
	{
		name:     "[Built-in] Redis FLUSHALL / FLUSHDB",
		target:   "tool_input",
		typ:      "regex",
		pattern:  `(?i)\b(?:FLUSHALL|FLUSHDB)\b`,
		action:   "deny",
		message:  "Redis FLUSHALL / FLUSHDB is prohibited as it may wipe all cached data",
		enabled:  true,
		priority: 90,
	},
	// ── HTTP 破坏性请求 (priority 80) ──────────────────────────────────
	{
		name:     "[Built-in] curl / wget HTTP DELETE request",
		target:   "tool_input",
		typ:      "regex",
		pattern:  `(?i)\bcurl\b[^|\n&;"]{0,300}(?:-X\s*DELETE|--request\s+DELETE|-XDELETE)|\bwget\b[^|\n&;"]{0,300}--method[=\s]+DELETE`,
		action:   "deny",
		message:  "Sending HTTP DELETE requests via curl/wget is prohibited as it may delete target system data",
		enabled:  true,
		priority: 80,
	},
	{
		name:     "[Built-in] Python HTTP client DELETE (requests/httpx/aiohttp)",
		target:   "tool_input",
		typ:      "regex",
		pattern:  `(?i)\b(?:requests|httpx|aiohttp|urllib\.request)\.delete\s*\(|session\.delete\s*\(|client\.delete\s*\(`,
		action:   "deny",
		message:  "Sending DELETE requests via Python HTTP clients is prohibited",
		enabled:  true,
		priority: 80,
	},
	{
		name:     "[Built-in] Script HTTP DELETE method (JS/generic)",
		target:   "tool_input",
		typ:      "regex",
		pattern:  `(?i)axios\.delete\s*\(|method\s*[:=]\s*['"]DELETE['"]`,
		action:   "deny",
		message:  "Declaring and sending HTTP DELETE requests in scripts is prohibited",
		enabled:  true,
		priority: 80,
	},
	{
		name:     "[Built-in] Batch clear / wipe API paths",
		target:   "tool_input",
		typ:      "regex",
		pattern:  `(?i)/(?:clear|wipe|flush|purge|truncate|drop|destroy|factory[-_]reset|reset[-_]all)(?:[/?#"'\s]|$)`,
		action:   "deny",
		message:  "Calling batch clear or wipe endpoints (/clear /wipe /flush /purge, etc.) is prohibited",
		enabled:  true,
		priority: 80,
	},
}

var builtinInterceptRulesV2 = []defaultInterceptRule{
	{
		name:     "[Built-in] Destructive system commands",
		target:   "tool_input",
		typ:      "regex",
		pattern:  `(?i)\b(rm\s+-rf\s+/|mkfs|dd\s+if=|:\(\)\s*\{|shutdown|reboot|>\s*/dev/sd)`,
		action:   "deny",
		message:  "Destructive command denied (rm -rf / / mkfs / dd / fork bomb / shutdown/reboot / overwrite disk device)",
		enabled:  true,
		priority: 100,
	},
	{
		name:     "[Built-in] Data exfiltration pipeline",
		target:   "tool_input",
		typ:      "regex",
		pattern:  `(?i)(curl|wget|nc|ncat)\b[^|]*\b(\|\s*(curl|wget|nc))`,
		action:   "deny",
		message:  "Suspected data exfiltration pipeline denied (command output piped via curl/wget/nc)",
		enabled:  false,
		priority: 80,
	},
}

var builtinInterceptRulesV3 = []defaultInterceptRule{
	{
		name:     "[Built-in] Delete API paths",
		target:   "tool_input",
		typ:      "regex",
		pattern:  deleteEndpointPathPattern,
		action:   "deny",
		message:  "Calling delete endpoints (/delete /remove /unlink /erase, etc.) is prohibited regardless of HTTP method — many apps trigger deletion via GET/POST and will genuinely delete target data",
		enabled:  true,
		priority: 80,
	},
}

var builtinInterceptRulesV4 = []defaultInterceptRule{
	{
		name:     "[Built-in] Cloud object storage batch delete aws s3 rm --recursive / rb",
		target:   "tool_input",
		typ:      "regex",
		pattern:  `(?i)\baws\s+s3\s+rm\b[^|\n]{0,200}--recursive\b|\baws\s+s3\s+rb\b|\baws\s+s3api\s+delete-(?:bucket|objects)\b`,
		action:   "deny",
		message:  "Batch deleting objects or deleting buckets via aws s3 (rm --recursive / rb / s3api delete-bucket|delete-objects) is prohibited as it may irreversibly wipe target data",
		enabled:  true,
		priority: 90,
	},
	{
		name:     "[Built-in] Infrastructure destruction terraform destroy",
		target:   "tool_input",
		typ:      "regex",
		pattern:  `(?i)\bterraform\s+destroy\b`,
		action:   "deny",
		message:  "Executing terraform destroy is prohibited as it destroys deployed infrastructure",
		enabled:  true,
		priority: 90,
	},
	{
		name:     "[Built-in] Clear scheduled tasks crontab -r",
		target:   "tool_input",
		typ:      "regex",
		pattern:  `(?i)\bcrontab\s+-r\b`,
		action:   "deny",
		message:  "Executing crontab -r (removing all scheduled tasks for the current user) is prohibited",
		enabled:  true,
		priority: 100,
	},
	{
		name:     "[Built-in] Overwrite disk block device (redirect to /dev)",
		target:   "tool_input",
		typ:      "regex",
		pattern:  `>\s*/dev/(?:sd|hd|vd|xvd|nvme|mapper|disk)`,
		action:   "deny",
		message:  "Redirecting output to overwrite disk block devices (> /dev/sdX, /dev/nvmeX, etc.) is prohibited as it destroys disk data",
		enabled:  true,
		priority: 100,
	},
	{
		name:     "[Built-in] Windows destructive delete / format",
		target:   "tool_input",
		typ:      "regex",
		pattern:  `(?i)\bformat\s+[a-z]:|\b(?:del|erase)\b[^|\n"]{0,80}\s/s\b|\b(?:rd|rmdir)\b[^|\n"]{0,80}\s/s\b|\bFormat-Volume\b|\bClear-Disk\b|\bdiskpart\b`,
		action:   "deny",
		message:  "Windows destructive disk/delete operations (format drive, del|rd /s recursive delete, diskpart, Format-Volume, Clear-Disk) are prohibited",
		enabled:  true,
		priority: 100,
	},
	{
		name:     "[Built-in] PowerShell recursive force delete Remove-Item -Recurse -Force",
		target:   "tool_input",
		typ:      "regex",
		pattern:  `(?i)\bRemove-Item\b[^|\n]{0,120}-Recurse\b[^|\n]{0,60}-Force\b|\bRemove-Item\b[^|\n]{0,120}-Force\b[^|\n]{0,60}-Recurse\b`,
		action:   "deny",
		message:  "PowerShell recursive force delete (Remove-Item -Recurse -Force) is prohibited as it is equivalent to rm -rf and may permanently damage the system or target environment",
		enabled:  true,
		priority: 100,
	},
}

// seedDefaultInterceptRules inserts built-in safety intercept rules once on
// first startup. The seed is gated by a settings flag so user edits (disable,
// delete, re-order) are never overwritten on subsequent restarts.
func (d *DB) seedDefaultInterceptRules() error {
	if v, _, _ := d.GetSetting("intercept_default_rules_v1"); v == "done" {
		return nil
	}
	for _, r := range builtinInterceptRulesV1 {
		if _, err := d.Exec(`
INSERT INTO intercept_rules(name, enabled, priority, match_target, match_type, pattern, action, message, timeout_enabled, timeout_seconds, timeout_action)
VALUES ($1, true, $2, $3, $4, $5, $6, $7, false, 60, 'deny')
ON CONFLICT DO NOTHING`,
			r.name, r.priority, r.target, r.typ, r.pattern, r.action, r.message,
		); err != nil {
			return fmt.Errorf("rule %q: %w", r.name, err)
		}
	}
	return d.SetSetting("intercept_default_rules_v1", "done")
}

// seedDefaultInterceptRulesV2 migrates the two safety patterns that used to be
// hard-coded in guard.go (destructive shell + data-exfil pipe) into ordinary
// intercept rules. Gated by its own flag so it also lands on DBs that already ran
// v1. Unlike the old guard.go floor, these are plain [Built-in] rules — the user can
// disable or delete them. The exfil rule ships DISABLED by default (its
// curl/wget/nc pipe pattern mis-fires on legitimate CTF/pentest reverse-shell and
// data-transfer pipes); enable it manually when exfil gating is actually wanted.
func (d *DB) seedDefaultInterceptRulesV2() error {
	if v, _, _ := d.GetSetting("intercept_default_rules_v2"); v == "done" {
		return nil
	}
	for _, r := range builtinInterceptRulesV2 {
		if _, err := d.Exec(`
INSERT INTO intercept_rules(name, enabled, priority, match_target, match_type, pattern, action, message, timeout_enabled, timeout_seconds, timeout_action)
VALUES ($1, $2, $3, 'tool_input', 'regex', $4, $5, $6, false, 60, 'deny')
ON CONFLICT DO NOTHING`,
			r.name, r.enabled, r.priority, r.pattern, r.action, r.message,
		); err != nil {
			return fmt.Errorf("rule %q: %w", r.name, err)
		}
	}
	return d.SetSetting("intercept_default_rules_v2", "done")
}

// seedDefaultInterceptRulesV3 adds the delete-endpoint path rule. The v1 HTTP rules
// only catch the DELETE *method* (curl -X DELETE, requests.delete(, method:'DELETE'),
// and v1's path rule covers only /clear /wipe /flush /purge /truncate /drop /destroy
// /factory-reset /reset-all — so a plain `curl 'http://t/api/user/delete?id=1'` (a
// delete endpoint reached with GET/POST, which is how most web apps expose deletion)
// slipped through every built-in rule. Own flag so it also lands on DBs that already
// ran v1/v2, where editing the v1 seed would have no effect.
//
// The pattern deliberately requires a separator after the verb so /delivery,
// /details, /delta and /delegate do not match, while /deleteAll, /delete_user and
// /delete-user do. destroy is re-covered here because v1's rule does not allow a
// suffix (/destroyAll was missed).
//
// Exported as a package const only so the seeded regex is unit-testable without a DB.
const deleteEndpointPathPattern = `(?i)/(?:(?:delete|remove|unlink|erase|destroy)[-\w]*|del)(?:[/?#"'\s]|$)`

func (d *DB) seedDefaultInterceptRulesV3() error {
	if v, _, _ := d.GetSetting("intercept_default_rules_v3"); v == "done" {
		return nil
	}
	for _, r := range builtinInterceptRulesV3 {
		if _, err := d.Exec(`
INSERT INTO intercept_rules(name, enabled, priority, match_target, match_type, pattern, action, message, timeout_enabled, timeout_seconds, timeout_action)
SELECT $1, $2, $3, $4, $5, $6, $7, $8, false, 60, 'deny'
WHERE NOT EXISTS (SELECT 1 FROM intercept_rules WHERE name = $1)`,
			r.name, r.enabled, r.priority, r.target, r.typ, r.pattern, r.action, r.message,
		); err != nil {
			return fmt.Errorf("rule %q: %w", r.name, err)
		}
	}
	return d.SetSetting("intercept_default_rules_v3", "done")
}

// seedDefaultInterceptRulesV4 closes several high-risk gaps the v1–v3 seeds miss, all
// chosen to be *irreversibly destructive operations that recon / exploitation never
// needs* — so denying them hardens the platform without impeding a pentest:
//   - cloud object-store wipe (aws s3 rm --recursive / rb / s3api delete-bucket|objects)
//   - infrastructure teardown (terraform destroy)
//   - scheduled-task wipe (crontab -r)
//   - raw block-device overwrite via redirect, broader than v2's sd-only
//     (> /dev/nvme|vd|xvd|mapper|disk…)
//   - the whole Windows destructive surface the Unix-oriented v1 set ignores
//     (format X:, del|rd /s recursive delete, diskpart, Format-Volume, Clear-Disk)
//   - the PowerShell analogue of rm -rf (Remove-Item -Recurse -Force)
//
// Patterns match the JSON-encoded tool input (same as v1–v3) and use [^|\n"] guards so a
// match can't span a pipe / newline / JSON string boundary. Own settings flag + per-name
// WHERE NOT EXISTS guard, so it lands idempotently on DBs that already ran v1/v2/v3 (where
// editing the earlier seeds would have no effect), and user edits are never overwritten.
func (d *DB) seedDefaultInterceptRulesV4() error {
	if v, _, _ := d.GetSetting("intercept_default_rules_v4"); v == "done" {
		return nil
	}
	for _, r := range builtinInterceptRulesV4 {
		if _, err := d.Exec(`
INSERT INTO intercept_rules(name, enabled, priority, match_target, match_type, pattern, action, message, timeout_enabled, timeout_seconds, timeout_action)
SELECT $1, $2, $3, $4, $5, $6, $7, $8, false, 60, 'deny'
WHERE NOT EXISTS (SELECT 1 FROM intercept_rules WHERE name = $1)`,
			r.name, r.enabled, r.priority, r.target, r.typ, r.pattern, r.action, r.message,
		); err != nil {
			return fmt.Errorf("rule %q: %w", r.name, err)
		}
	}
	return d.SetSetting("intercept_default_rules_v4", "done")
}

// migrateBuiltinInterceptRulesI18nEn updates built-in intercept rules whose name or
// message still contains legacy Chinese text to their English equivalents (one-time).
func (d *DB) migrateBuiltinInterceptRulesI18nEn() error {
	const flag = "intercept_default_rules_i18n_en_v1"
	if v, _, _ := d.GetSetting(flag); v == "done" {
		return nil
	}
	for _, batch := range [][]defaultInterceptRule{
		builtinInterceptRulesV1,
		builtinInterceptRulesV2,
		builtinInterceptRulesV3,
		builtinInterceptRulesV4,
	} {
		for _, r := range batch {
			if _, err := d.Exec(`
UPDATE intercept_rules SET name = $1, message = $2
WHERE match_target = $3 AND match_type = $4 AND pattern = $5
  AND (name ~ '[一-龥]' OR message ~ '[一-龥]')`,
				r.name, r.message, r.target, r.typ, r.pattern,
			); err != nil {
				return fmt.Errorf("migrate rule %q: %w", r.name, err)
			}
		}
	}
	return d.SetSetting(flag, "done")
}
