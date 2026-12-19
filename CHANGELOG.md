# Changelog

Notable changes to this project are documented in this file, following [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [Unreleased]

## [0.3.15] - 2026-10-07

### Intercept

#### Added

- **Built-in intercept rule "Destructive API Paths"**: Previous destructive HTTP rules matched only the `DELETE` **method**, while many apps trigger deletions via GET/POST (e.g. `curl 'http://t/api/user/delete?id=1'`). Added a `deny` rule covering `/delete /del /remove /unlink /erase /destroy` (must be followed by a delimiter so `/delivery`, `/details`, and `/delta` are not falsely blocked). Existing installs receive it on upgrade and can disable/delete it under **System → Command Intercept**.
- **Separate token usage tracking for LLM fallback approvals**: Added a dedicated usage card beneath the LLM Fallback Approval switch showing calls, input, output, cache read/write totals, and a 30-day daily mini bar chart.

### Finding Notifications

#### Added

- **IM notifications for discovered findings**: Added **System → Notifications**, supporting **DingTalk, Feishu, WeCom, generic Webhook, Telegram, and Email**. Multiple instances per type are supported with independent enable/disable, rate limit, and filter rules.
- **Realtime and Digest modes**: Realtime sends one message per finding; Digest batches findings on a global interval (default 30 min) with counts and severity breakdown.
- **Four-dimensional filtering**: Minimum severity, task/asset scope restriction, vuln-type keyword include/exclude (exclude wins), and status-change toggle (default off). Messages include a **View Details** button when a global callback URL is configured.
- **Delivery history & manual retry**: Lists status, attempts, error reason, and channel with filters; failed items can be re-queued with a reset retry count.
- **Masked credential echo**: Webhook URLs, signing secrets, bot tokens, and SMTP passwords echo only masked values with tail hints. Submitting the unchanged mask preserves the value; clearing deletes it.

#### Fixed

> Conclusions from a security audit after the initial implementation; each was reproduced, fixed, and covered by regression tests.

- **Fixed mask bypass allowing target URL swap while keeping stored credentials (Critical)**: Changing the target URL now requires explicitly supplying or clearing every credential field.
- **Fixed unescaped untrusted content in Markdown channels**: Finding titles, summaries, and asset URLs are now normalized to single lines and Markdown-escaped at each channel renderer.
- **Fixed SSRF surface on delivery URLs**: Blocked loopback, link-local, and metadata addresses at **dial time** (covering DNS rebinding) and disallowed cross-host redirects. Set `ARTEX_NOTIFY_ALLOW_LOCAL=1` only if local delivery is required; RFC1918 private networks remain allowed for internal SMTP relays.
- **Fixed credential leakage in error messages**: Redacted secrets embedded in DingTalk, WeCom, and Telegram URLs across `last_error`, delivery history, server logs, and UI toasts (keeping only `scheme://host` and cause).
- **Fixed silent loss on truncated digest messages**: Messages now pack whole items only, marking sent items delivered and leaving remaining items queued for the next message without consuming retries.
- **Fixed typo in `min_severity` silently disabling filtering**: Validated allowed values on write.
- **Fixed unreachable `rate_per_min = 0` (unlimited)**: Applied defaults in the API layer only when omitted rather than overwriting explicit `0` in the DB layer.
- **Fixed digest channels bypassing token bucket limits**: Claim counts now obey both rate limit quota and in-memory cap.
- **Fixed batch failure attribution dragging new deliveries down with old ones**: Retry/fail decisions are now evaluated per delivery.
- **Fixed unparseable digest snapshots being marked delivered**: Now explicitly marked failed with a reason.
- **Fixed per-round batch size exceeding lease duration**: Bounded batch size by `lease / timeout` with assertions locking the relationship.
- **Fixed Telegram truncation splitting HTML entities**: Truncation now avoids both partial tags and partial entities (e.g. `&amp`).
- **Fixed SMTP treating transient 4xx failures (e.g. 450 greylisting) as permanent**: 4xx responses now retry; 5xx remain permanent.
- **Fixed nested object masks being saved verbatim**: Submitting sentinel masks inside nested objects (e.g. `webhook.headers`) is now rejected explicitly.

#### Design Notes

- **Blind `INSERT` inside finding transaction**: `notification_events` writes inside a `SAVEPOINT` in the finding transaction without reading channel tables or user filters, so bad filters can never block saving critical findings.
- **Lease-based claiming**: `FOR UPDATE SKIP LOCKED` sets `sending` and pushes `next_attempt_at` forward as a lease without holding DB locks during delivery.
- **Rate limiting does not burn retry budget**: Quota is computed before claiming rows.

### Test Infrastructure

#### Fixed

- **Fixed cleanup ordering in company ICP ownership test**: Registered `d.Close()` via `t.Cleanup` before test cleanup so deletions run on a live connection and surface errors.

### Traffic

#### Added

- **Content search, path/status/length filters, and column sorting**: Filter by response body (full-text index), path, status code (exact or `2xx` buckets), and response length; sort by time, status, or length (persisted locally).
- **Clear All traffic button**: Deletes all traffic records (ignoring filters), removes stale host dirs, compacts storage, and reports freed bytes without affecting evidence already bound to findings.

#### Fixed

- **Fixed deleted traffic failing to reclaim disk space**: Enabled `auto_vacuum=incremental` for new index DBs and background chunked FTS merging/reclamation without blocking capture. Existing DBs log a hint; running **Clear All** once converts them to incremental vacuum mode.

### LLM

#### Fixed

- **Fixed custom session header missing on one-shot LLM calls**: Goal decomposition (round 0) and cold-node digests now attach a stable exploration session ID, fixing 400s on strict gateways and properly attributing token usage.

### Tools

#### Fixed

- **Fixed missing output truncation on MCP and custom HTTP tools**: Both now route through `actool.Capture` using the session's `MaxOutputChars` (default 30,000), spilling full output to disk when `ToolOutputDir` is set.
- **Upgraded `norma` to v0.4.3**: Harness enforces `CaptureOnce` uniformly for all tools.

### Deployment

#### Fixed

- **Fixed SSE activity stream behind reverse proxies**: Production builds now default to same-origin SSE instead of hardcoding `:8787`; dev keeps `:8787` to bypass Next.js buffering (`NEXT_PUBLIC_SSE_BASE` override preserved). Updated README with Nginx SSE proxy config.

### Findings

#### Fixed

- **Fixed missing scrollbar on asset-grouped findings view**: Applied height constraints directly to the asset tree's native scroll container.

### Database

#### Fixed

- **Capped connection pool size**: Set `MaxOpenConns=32`, matched `MaxIdleConns=32`, and added 30m max lifetime / 5m idle expiry to prevent exhausting PostgreSQL `max_connections` and improve connection reuse.

### Contributors

- [@Autumn-27](https://github.com/Autumn-27)

## [0.3.14] - 2026-09-24

### Task List

#### Added

- **Findings column in task list**: Displays counts by severity (`Crit / High / Med / Low`), color-coded when non-zero.

#### Changed

- **Narrowed Description / Goal columns**: Truncated long text with hover tooltips for full text.

### Exploration Graph & Planner Overview

#### Changed

- **Trimmed `graph_overview` with per-list caps**: Recent facts, completed intents, pending intents, cold digests, and finding details use latest-window + counts to prevent prompt bloat on long tasks.

#### Fixed

- **Removed duplicate reverse edges between digest and finding nodes after folding cold nodes**.

### Contributors

- [@Autumn-27](https://github.com/Autumn-27)

## [0.3.13] - 2026-09-19

### Asset Intercept

#### Added

- **Global asset blocklist rules**: Exact/fuzzy matching for domains, IPs, URLs, and CIDR ranges under **System → Asset Intercept**, seeded with default fuzzy blocks for `.gov` / `.gov.cn` and `.edu` / `.edu.cn`.
- **Execution-chain enforcement**: Checked before `add_intent` and `insert_assets`, blocking disallowed intents/assets and returning the reason to agents.
- **Task-level block/allow (allowlist) rules**: Independent of global rules, evaluated block-first then allowlist; editable during task creation and on task overview.
- **Task template support**: Templates can store a preset category and task-level intercept rules.

### Operation Review

#### Fixed

- **Tightened judge output protocol**: Capped comment length from 500 to 120 chars and required raw JSON without prose/code fences to minimize truncation-induced fail-open approvals.

### Task Archiving

#### Fixed

- **Skipped symlinks during archiving instead of failing the whole archive**: Logs skipped symlinks and archives regular files/directories safely without traversing outside the tree.

### Accounts & Compliance

#### Added

- **Added Terms of Use & Disclaimer modal before login**: Requires acknowledgement before signing in.

### License & Dependencies

#### Changed

- **Adopted AGPL-3.0 license** and expanded README license/disclaimer notes.
- **Upgraded `norma` to v0.4.1**.

### Contributors

- [@Autumn-27](https://github.com/Autumn-27)

## [0.3.12] - 2026-09-17

### Exploration Broadcast Feed

#### Added

- **Added Broadcast Feed tab to task details** (#144): Timeline view of exploration nodes with type filters, keyword search, sort order, pagination, day grouping, auto-refresh, and unread banner when paused off page 1.
- **Displayed node IDs on each row** (#145).
- **Expanded upstream/downstream links and anchored assets** (#147) with hover cards included in the feed payload.
- **Node ID search support** (#150): Match numeric IDs or `#41`.

### Intent Management

#### Added

- **Soft / Hard delete modes for intents** (#149): Requires a delete reason.
  - **Soft delete (default)**: Marks intent deleted while retaining node, outputs, lineage, and reason.
  - **Hard delete**: Removes the intent and exclusive descendant nodes while preserving token accounting, shared nodes, goals, and root facts.
  - Both notify the planner to replan.

### Operation Review

#### Added

- **Status and decision-source filters on approval records** (#139).

#### Fixed

- **Loaded pending approval requests independently of history pagination** (#133).

### Agent

#### Changed

- **Generalized Worker role description** (#138).

#### Fixed

- **Fixed cold-digest compactor never running**: Wired Compactor into per-task planners.

### Chat

#### Added

- **Multi-type `@` mentions with infinite-scroll pagination** (#135).

#### Fixed

- **Constrained long message bubbles inside the chat panel** (#137).
- **Fixed missing upload file error when creating a new conversation**: Snapshots `FileList` into an array before clearing the input element.

### Traffic

#### Fixed

- **Bound recording proxy to `127.0.0.1` by default** (#129, #130).

### Web

#### Fixed

- **Restored global header on static-export task list page**.
- **Added missing mock linked-traffic route for demo finding details**.

### Contributors

- [@Autumn-27](https://github.com/Autumn-27)
- [@RuoJi6](https://github.com/RuoJi6)
- [@dingpotian](https://github.com/dingpotian)

## [0.3.11] - 2026-09-15

### Operation Review

#### Added

- **Source jump-to-execution for approval records** (#125): Opens the originating conversation, pages to the exact `tool_use_id`, expands the call/output, and centers it in view across chats, Workers, planners, and Main Agent sessions.
- **Pagination for approval records** (#115).

#### Changed

- **Slimmed model review input** (#124, #125): Converged to versioned JSON with the full tool call, minimal real user context, and local working dir; Worker intent summaries and global context are excluded. Stores input snapshots and digests.

#### Fixed

- **Stripped Markdown code fences before parsing judge JSON** (#126) so fenced replies no longer fail open.

### Agent

#### Added

- **Experimental `noa` context compression** (`norma` v0.4.0): Opt-in model-driven compaction for Main Agent, Planner, Worker, and Chat, archiving original context under `<workDir>/noa/<sessionID>/` with automatic fallback to built-in compression.

#### Fixed

- **Returned explicit errors instead of nil-panicking when exploration tools run without task context**.

### MCP

#### Added

- **Legacy SSE MCP transport support** (#117).

### Traffic

#### Fixed

- **Port-aware host matching in `traffic_search`** (#114).
- **Isolated `traffic_search` description migration errors**.

### Web

#### Changed

- **Added dividers between finding options on the retest tab** (#122).

#### Fixed

- **Fixed demo task-detail crash**: Added empty side-question history mock route and defensive array normalization in `sideAPI.history`.

### Contributors

- [@Autumn-27](https://github.com/Autumn-27)
- [@RuoJi6](https://github.com/RuoJi6)

## [0.3.10] - 2026-09-13

### Web Search

#### Added

- **Official DeepSeek web search source**: Reuses the active LLM profile via DeepSeek's Anthropic-compatible `web_search_20250305` server tool (does not work on OpenAI endpoints, incurs an extra model call, bypasses egress proxy/traffic capture, returns title + link only).

### Agent

#### Added

- **Cross-worker trace lookup**: Added `search_all_worker_traces` and `get_worker_trace` so workers can reuse clues discovered by peer workers without duplicating work.
- **Granted `node_detail` to workers**.
- **Explicit planner notification for `add_hint` rounds**.

#### Changed

- **Softened global posture prompt** to encourage broader exploration and cross-intent reporting.
- **Streamlined worker boundary wording**.
- **Removed `related` parameter from `insert_assets`**.
- **Decoupled `task_scope` accumulation from the asset coverage toggle** (`list_untested_assets` remains hidden when coverage is off).

#### Fixed

- **Fixed cross-task asset leakage** (#59): Scoped `list_assets` to assets within the current task's and linked tasks' `task_scope` by ownership hierarchy (including CIDR matching for bare IPs).
- **Restored cross-worker trace tools accidentally unbound by an older migration**.
- **Stripped unsupported NUL (`\u0000`) escapes before persisting `/btw` JSONB checkpoints**.

### Triggers

#### Fixed

- **Deduplicated task description/goal text in merged trigger sessions**.

### Contributors

- [@Autumn-27](https://github.com/Autumn-27)

## [0.3.9] - 2026-09-11

### Agent

#### Added

- **Multi-session Main Agent** inside tasks (create, switch, reset context independently).
- **Persistent `/btw` side Q&A** with DB storage and restart survival.
- **`source_task_ids` on `spawn_task`** for read-only inheritance of assets and findings.

#### Changed

- Disabled cross-engagement memory for workers and streamlined worker prompts/tool descriptions.

#### Fixed

- **Empty-turn continuation hook for Workers**: Detects thinking-only `end_turn` stops and injects a bounded continuation instruction (default 2, reusing the Empty Response Retry setting; `-1` disables).
- Fixed `/btw` context budget and layout for long conversations, plus non-HTTPS request ID fallback.

### Traffic

#### Added

- Multi-evidence traffic binding per finding with ordering, notes, and roles.
- Automatic traffic evidence binding by the report agent before writing reports.
- Per-agent traffic binding toggle.

### Tasks

#### Added

- Session-level finding retesting in an isolated agent session.

### Intercept

#### Added

- Approval record detail drawer and execution audit snapshots.

### Assets

#### Added

- DSL search for task test assets.

### LLM

#### Fixed

- Sent custom session header during connection tests (fixes opencode zen 400).

### Network

#### Added

- Optional TLS verification skip for HTTP MCP servers with self-signed certs.

### UI

#### Added

- Collapsible agent-grouped conversation list with pinning and agent filter.
- Digest node rendering on the exploration graph.

#### Fixed

- Fixed white screen caused by auth credential desync.
- Clarified intercept messages as platform controls rather than target defenses.

### Deployment & Updates

#### Added

- **One-click UI updates** via System Settings with `SHA256SUMS` verification, `-h` smoke test, `start.sh` / `start.bat` watchdog swap, automatic rollback after 3 failed starts, manual rollback, and 30-min GitHub API cache.

#### Known Limitations

- Docker updates replace only the binary (not image toolchains) and revert on container recreate.
- Bundled `skills/` are not synced automatically on binary update.
- Updates restart the process and interrupt running tasks.

### Dependencies

#### Changed

- Upgraded `norma` to v0.3.7.

### Contributors

- [@Autumn-27](https://github.com/Autumn-27)
- [@RuoJi6](https://github.com/RuoJi6)

## [0.3.8] - 2026-09-09

### LLM

#### Added

- **Retry & Backoff settings tab**: Configurable counts and fixed intervals across all 5 retry layers (connect, empty response, same-provider safe window, rotation circuit breaker, intent re-run) with per-profile overrides for the inner 3 layers and hot reload.
- **Custom session header (`session_header_key`)**: Injects per-session ID headers (e.g. `conv-<id>`, `exp<x>-worker-i<intent>`) for prompt caching / sticky routing gateways.

#### Fixed

- Fixed `23502` NOT NULL error when saving LLM profiles with an empty session header.

### Agent

#### Added

- **In-place wall-clock timeout wrap-up** (`norma` v0.3.6).
- **Stall fallback alert** requiring planners to emit non-duplicate intents when idle with unmet goals.

#### Changed

- Moved intent, instructions, and anchor asset JSON into worker system prompt so compaction never drops them.
- Refined planner/worker default prompts and negative-conclusion evidence thresholds.
- Streamlined default worker tool bindings; removed planning/cross-worker tools from workers via one-time migration.

### Exploration Graph

#### Added

- **Cold-digest compression** with lossless storage, `cold_digests`/`cold_index`, and `expand_digest`/`expand_index` tools.
- Full `finding_list` included directly in `graph_overview` with readable asset labels.

#### Changed

- Replaced flattened `hosts` array in `graph_overview` with `host_count` and added `done_intents_total`.

### Tools

#### Changed

- Moved default `add_company_scope` binding from worker to planner.
- Bound `list_assets` to planner by default.

### Tasks

#### Added

- Added **Running Workers** column to the task list.

### Network

#### Added

- Added **Global Egress Proxy** setting (http/https/socks5 with optional auth), acting as MITM upstream when capture is on or injected directly into bash/WebFetch when off.

### UI

#### Fixed

- Clarified intent status labels (`exhausted` → Budget Exhausted, `blocked` → Execution Error, added `stopped` → Stopped).

### Dependencies

#### Changed

- Upgraded `norma` to v0.3.4.

### Contributors

- [@Autumn-27](https://github.com/Autumn-27)

## [0.3.7] - 2026-08-31

### LLM

#### Added

- Added **Output Limit (`max_tokens`)** and configurable request field name (`max_tokens` vs `max_completion_tokens` for OpenAI o-series/GPT-5), wired through all 5 agent entry points.
- Logged HTTP status codes and raw provider response bodies (capped at 4 KB) during connection tests.

#### Changed

- Enabled editing task LLM profile chains in any task status (including terminal states).

### Agent

#### Changed

- Reworked "message running worker" to reuse pause/resume + transcript resume over SSE.

### Tasks

#### Fixed

- Streamed task archive snapshots to fix OOM crashes on large tasks and closed SQLite journal recovery gaps.
- Reduced redundant frontend/backend queries for large task counts.

### Assets

#### Changed

- Removed the 256-rule cap on company asset scopes (retaining 1,024 chars/rule and 2 MiB body cap).

### Skills

#### Fixed

- Added pure-Go bzip2 and Zstandard decompression for skill `.zip` uploads and clear error messages for unsupported/encrypted archives.
- Switched skill filename validation from ASCII allowlist to Unicode denylist and added GBK fallback decoding for Windows zips.

### UI

#### Added

- Added flat **All Findings** default view (switchable with grouped view) and **By Asset** tree view on the findings page.

#### Fixed

- Fixed cramped mobile conversation panel layout.

### Dependencies

#### Changed

- Upgraded `norma` v0.3.2 → v0.3.3 and `golang.org/x/mod` v0.37.0 → v0.40.0.

### Contributors

- [@Autumn-27](https://github.com/Autumn-27)
- [@neouks](https://github.com/neouks)
- [@begininvoke](https://github.com/begininvoke)

## [0.3.6] - 2026-08-27

### LLM

#### Fixed

- Restored missing `streaming` field in profile DTO (#69).
- Connection tests now verify non-empty replies and match the configured streaming mode (#65).

### Agent

#### Changed

- Paginated `list_facts` with cursor and keyword filtering (#74).

### Tools

#### Added

- Added **Tool Call Stats** dialog on the Tool Executions page (#72).

### Dependencies

#### Changed

- Upgraded `norma` v0.3.1 → v0.3.2.

### Contributors

- [@Autumn-27](https://github.com/Autumn-27)

## [0.3.5] - 2026-08-25

### LLM

#### Added

- Per-profile streaming / non-streaming toggle (`stream:false`).
- OpenAI Responses API (`openai-responses`) profile format.
- Raw HTTP request/response wire recording in `llm_records` with Raw view & copy buttons.

### Chat

#### Changed

- Added explicit multi-select toggle mode for conversation lists.

### UI

#### Changed

- Persistent task-list sorting, direct inline rename icon, sheet polish, and traffic viewer refinements (#57).

#### Fixed

- Limited Worker asset badges to domain/IP and handled empty tags.

### Agent

#### Added

- Quantitative acceptance checks in planner prompts before calling `prove_goal`.

#### Changed

- Rewrote planner "0 intents" criteria and strengthened worker evidence thresholds for negative conclusions.

### Ops

#### Added

- Added `reset-password.sh` for local/Docker admin password resets using `pgcrypto` bcrypt hashes.

### Contributors

- [@Autumn-27](https://github.com/Autumn-27)
- [@neouks](https://github.com/neouks)

## [0.3.4] - 2026-08-24

### UI

#### Added

- Bulk category updates on the task list (including Uncategorized).

#### Changed

- Searchable category input with inline creation when creating tasks.

### Chat

#### Fixed

- Unified LLM resolution checks across global and session/agent bindings and refined unavailable notices.

### Agent

#### Added

- Direct intent dispatch by Main Agent on completed tasks (with user confirmation prompt before registering formal goals).

#### Changed

- `get_worker_trace` now returns up to 5 steps with `omitted_step_ids` notice instead of failing when more are requested.

#### Fixed

- Sorted task list by descending task ID for stable ordering.

### Assets

#### Fixed

- Used safe `try_inet()` casts in company scope recomputation and task scope checks to avoid crashes on malformed hostnames.

#### Changed

- Rejected hostnames in `ip`/`service`/`endpoint` asset `ip` fields with actionable errors.

### Contributors

- [@neouks](https://github.com/neouks)

## [0.3.3] - 2026-08-23

### Worker

#### Added

- Individual pause, resume, and cancel for running workers with `paused` state and execution fencing.
- Optional task concurrency limit with FIFO queueing.

#### Changed

- Increased default Worker wall-clock timeout from 600s to 1200s.
- Drove task status badges from real execution states.

#### Removed

- Removed Worker multi-select / bulk pause & resume UI and API.

### LLM

#### Added

- Ordered per-task LLM profile chains with automatic quota failover and manual switching.
- Optional global LLM Pool with rotation, fallback, health tracking, cooldown recovery, and manual reset.
- Always-on LLM usage ledger across tasks, sessions, models, and profiles.

#### Changed

- Resolution precedence: Agent binding → Task chain → Global.
- Blank proxy means direct connection (no env fallback); supports `socks5://user:pass@host:port`.

#### Fixed

- Same-provider pre-output retry for transient stream failures.

### UI

#### Added

- Task categories, task templates, multi-source task linking, company asset scopes, live task asset add/remove, finding deepening, conversation pinning/rename, traffic/tool drawers, configurable send shortcuts, and skill usage/missing stats.

#### Changed

- Server-side pagination for assets/findings, right-side drawer forms, auto-grow composer, shared Markdown renderer, and `0.3.3` version display.

#### Fixed

- Stopped misclassifying dotted plain text as ICP filings and fixed duplicate `{{.Now}}` variable keys.

### Agent

#### Added

- Multi-source read-only task inheritance, company scope tools, finding deepening, overview Goals card, and `steer_work` tool.

#### Changed

- Server-driven activity stream for Main Agent chat; named cancel reasons; pause preserves ability to start new Main Agent sessions.

### Constraints

#### Added

- Auto-extracted allow/deny operational constraints injected at highest priority into Planner/Worker prompts, with UI management.

### Intercept

#### Added

- LLM semantic judge fallback (`ALLOW`/`ASK`/`DENY`) alongside string/regex rules.

#### Fixed

- Hardened judge JSON parsing to avoid misreading `DENY` as allow.

### Traffic

#### Changed

- Moved traffic capture to SQLite with deduplicated blob overflow and trigram full-text search for millisecond deletes.

### Tasks & Assets

#### Added

- Per-task **Asset Coverage** toggle, `related` flag on `insert_assets`, and unified scope text parsing.

### Build

- Added `build.sh --release` for cross-platform zip bundles with optional `--upx` and release smoke tests.

### Contributors

- [@neouks](https://github.com/neouks)

## [0.3.2] - 2026-08-20

### Added

- Multi-task read-only inheritance, ordered LLM profile chains, individual worker pause/resume/cancel, task deletion cleanup options, optional task concurrency limits, asset/category pagination, and `build.sh` single-binary build script.

### Changed

- Dual coexistence of task chains and global pool, auto-grow chat input, shared Markdown renderer, streaming/non-streaming controls, and `0.3.2` version display.

### Fixed

- Removed optimistic echo on Main Agent chat to prevent cross-session bleed, fixed terminal-state task LLM chain edits, and fixed task deletion cleanup races.

### Contributors

- [@Autumn-27](https://github.com/Autumn-27)
- [@neouks](https://github.com/neouks)

[Unreleased]: https://github.com/Autumn-27/ARTEX/compare/v0.3.10...HEAD
[0.3.10]: https://github.com/Autumn-27/ARTEX/compare/v0.3.9...v0.3.10
[0.3.9]: https://github.com/Autumn-27/ARTEX/compare/v0.3.8...v0.3.9
[0.3.8]: https://github.com/Autumn-27/ARTEX/compare/v0.3.7...v0.3.8
[0.3.7]: https://github.com/Autumn-27/ARTEX/compare/v0.3.6...v0.3.7
[0.3.6]: https://github.com/Autumn-27/ARTEX/compare/v0.3.5...v0.3.6
[0.3.5]: https://github.com/Autumn-27/ARTEX/compare/v0.3.4...v0.3.5
[0.3.4]: https://github.com/Autumn-27/ARTEX/compare/v0.3.3...v0.3.4
[0.3.3]: https://github.com/Autumn-27/ARTEX/compare/v0.3.2...v0.3.3
[0.3.2]: https://github.com/Autumn-27/ARTEX/compare/v0.3.1...v0.3.2
