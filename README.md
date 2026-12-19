<div align="center">

<img src="logo.png" width="250" height="250">

# ARTEX - God (English Edition)

> **Notice**: This is an **English-translated edition** of [ARTEX-God](https://github.com/Xiao1an/ARTEX-God) (built on [ARTEX](https://github.com/Autumn-27/ARTEX)), with user-facing backend logs, prompts, tool schemas, error messages, and shell scripts translated to English. All core functionality and architecture remain faithful to the original project.

**Enhanced** edition of the autonomous AI penetration testing system ARTEX (Go backend + Next.js frontend)

Core enhancements: **post-exploitation (`getshell`)**, **batch FOFA asset targeting**, **tighter high-risk operation gates**, and **IoT/OT asset protocol support**

**An agent that actually finds vulnerabilities is a good agent.**

Ready out of the box — open an issue for any usage or deployment questions.

Feedback and criticism of **any** kind are welcome.

Because if I don't update it **today**, it'll be obsolete **next week**.

**Usage**:
1) Open the directory with an agent for one-click deployment (recommended).
2) On Windows, download and double-click `install.bat` in the project directory for guided setup.

</div>

---

## Original ARTEX README (Core Features & Architecture)

<div align="center">

# ARTEX

Autonomous AI Penetration Testing System (Go backend + Next.js frontend)

🌐 **Live Demo**: [https://artex-demo.vercel.app/](https://artex-demo.vercel.app/)

</div>

---

## Screenshots

> Try the full interactive experience on the [Live Demo](https://artex-demo.vercel.app/).

| Dashboard (Overview / Token Usage / Activity) | Task List |
| :---: | :---: |
| ![Dashboard](screenshots/dashboard.png) | ![Tasks](screenshots/tasks.png) |

| Task · Sessions (Conversations / Tool Calls) | Exploration Graph |
| :---: | :---: |
| ![Sessions](screenshots/sessions.png) | ![Exploration Graph](screenshots/graph.png) |

| Findings | Assets |
| :---: | :---: |
| ![Findings](screenshots/findings.png) | ![Assets](screenshots/assets.png) |

| Asset Coverage Graph (Force-directed · Tested Highlight · Fold/Expand Nodes) |
| :---: |
| ![Asset Coverage Graph](screenshots/assets_test.png) |

| Traffic Capture | Human-in-the-Loop Chat |
| :---: | :---: |
| ![Traffic](screenshots/traffic.png) | ![Chat](screenshots/chat.png) |

| Agent Management | LLM Config |
| :---: | :---: |
| ![Agents](screenshots/agents.png) | ![LLM](screenshots/llm.png) |

| Intercept Approval | Backend Logs |
| :---: | :---: |
| ![Intercept](screenshots/intercept.png) | ![Logs](screenshots/logs.png) |

---

## Approval Record Details

Global **Approval Records**, task-level **Intercept Approval**, and in-chat approval cards can all be expanded to inspect full details. Layout structure is inspired by [AegisHook's CallDetail.vue](https://github.com/RuoJi6/AegisHook/blob/main/web/src/components/CallDetail.vue), adapted to ARTEX components and theme.

## Asset Sync (ScopeSentry)

Sync assets directly from [ScopeSentry](https://github.com/Autumn-27/ScopeSentry) to avoid duplicate recon:

- Enter your ScopeSentry URL and API Key on the **Asset Sync** page;
- Choose targets by **Project** or **Task** and select asset types (domains / subdomains / IPs / ports / sites / endpoints…);
- Import in one click and map into company asset scopes so agents can explore immediately.

---

## Quick Start (Build, Configure & Run)

### Prerequisites

- **Go** `>= 1.26`
- **Node.js & npm** (for building the embedded Next.js frontend; optional if running backend-only or dev mode)
- **PostgreSQL** `>= 14` (running and accessible, with a database created e.g. `artex`)
- **LLM API Key** (`ANTHROPIC_API_KEY`, `OPENAI_API_KEY`, or any OpenAI/Anthropic-compatible endpoint configured in the UI)

---

### Step 1: Configure Database (`config.json` or `ARTEX_PG_DSN`)

Copy the example config and fill in your PostgreSQL credentials:

```bash
cp config.example.json config.json
```

Edit `config.json`:
```json
{
  "database": {
    "host": "127.0.0.1",
    "port": 5432,
    "user": "artex",
    "password": "yourpass",
    "dbname": "artex",
    "sslmode": "disable"
  }
}
```
> Alternatively, skip `config.json` and export `ARTEX_PG_DSN="postgres://artex:yourpass@127.0.0.1:5432/artex?sslmode=disable"`.

---

### Step 2: Build the Binary

**Option A — Single Binary with Embedded Frontend (Recommended for Production)**

```bash
# 1) Build static Next.js frontend
cd web && npm ci && npm run build:static && cd ..
# 2) Copy static export into Go embed directory
rm -rf server/webui/dist && cp -r web/out server/webui/dist
# 3) Build single binary with -tags embedui
CGO_ENABLED=0 go build -tags embedui -trimpath -o artex ./cmd/artex
```

*(Or use `./build.sh` to automate frontend build + binary compilation into `dist/`, or `./install.sh` for an interactive guided setup.)*

**Option B — Backend-Only Binary (for API-only or separate `./dev.sh` frontend)**

```bash
CGO_ENABLED=0 go build -o artex ./cmd/artex
```

---

### Step 3: Start ARTEX

```bash
./start.sh
```

- **Web UI & API**: `http://localhost:8787` (first visit redirects to `/setup` to create the `ARTEX` admin password)
- **Recording Proxy**: `127.0.0.1:8788` (used automatically by agents/tools; do **not** browse `:8788` directly — it is an HTTP proxy, not a web server)
- **Background mode**: `nohup ./start.sh > artex.log 2>&1 &`
- **Custom ports**: `./start.sh -addr :8787 -proxy 127.0.0.1:8788`

> Always launch via `./start.sh` (`start.bat` on Windows) rather than `./artex` directly so exit-code restarts and one-click UI updates work properly.

### Step 4: Configure LLM & Settings in the Web UI

1. Open **`http://localhost:8787`** and complete `/setup` (set your admin password for username `ARTEX`).
2. Go to **LLM Config** in the UI to add your provider/API key/model (or set `ANTHROPIC_API_KEY` / `OPENAI_API_KEY` in the environment before starting).
3. Go to **System Settings** to adjust worker concurrency (default: `3`), global proxy, or remote MCP servers (`http` Streamable HTTP or `sse` legacy SSE).

---

## Installation (All Options)

> Requires **PostgreSQL** and an **LLM** API key (`ANTHROPIC_API_KEY` or `OPENAI_API_KEY`, also configurable in the UI).

### Option 1: Guided Install Script

```bash
./install.sh
```

Guides you through PostgreSQL setup → generates `config.json` → builds the single Go binary with embedded frontend → starts `./artex`.

### Option 2: Prebuilt Binary (Releases)

Download the archive for your platform from [Releases](https://github.com/Xiao1an/ARTEX-God/releases). Extracting provides `artex`, `start.sh` (`start.bat` on Windows), `skills/`, and `config.example.json`:

```bash
cp config.example.json config.json   # fill in database settings
./start.sh                           # → http://localhost:8787
```

### Option 3: Cross-Platform Release Archives (`build.sh`)

`build.sh` embeds the frontend, strips debug symbols, and packages zip archives. Release mode defaults to Linux amd64/arm64, macOS amd64/arm64, and Windows amd64:

```bash
./build.sh --release
# Output: dist/artex-0.3.3-*.zip
```

UPX is disabled by default due to compatibility quirks with some kernels/virtualization/security policies. Customize targets with `ARTEX_TARGETS` or opt into `--upx` explicitly:

```bash
ARTEX_TARGETS=linux/amd64,windows/amd64 ./build.sh --release
./build.sh --target linux/amd64 --upx
```

---

## Updating

> Upgrades replace only the binary while preserving `./data` (`jwt.key`, SQLite, etc.), `./skills`, and PostgreSQL. **No manual DB migrations are needed** — `artex` runs `schema.sql` idempotently on every startup. Backing up `./data` and the DB before upgrading is still recommended.

### Private Release Update Source

One-click updates check and download releases from [Xiao1an/ARTEX-God Releases](https://github.com/Xiao1an/ARTEX-God/releases). The Go module path remains unchanged from upstream.

If the repository is private, export `ARTEX_UPDATE_GITHUB_TOKEN` (requiring only **Contents: read**) into the backend process environment. The token is used server-side only and never sent to browsers or committed to Git. Public repositories do not need a token.

```bash
# Safely export ARTEX_UPDATE_GITHUB_TOKEN in your shell or service unit first
./start.sh
```

A non-draft, non-prerelease GitHub Release with `artex-<version>-<os>-<arch>.zip` and `SHA256SUMS` must exist before in-app upgrades can appear. Pushing a `v*` tag triggers the release workflow to attach these artifacts.

### Option 1: One-Click UI Update (Recommended)

Open **System Settings** (`/system/settings`) → **Version & Updates** to check and install updates without SSHing into the server.

Clicking **Update**: downloads your platform archive → verifies `SHA256SUMS` → smoke-tests with `-h` → stages `artex.new` → exits so `start.sh` / `start.bat` swaps and restarts. The page refreshes automatically once the new version is live.

- **Safe on failure**: invalid checksums or failed smoke tests discard the staging file and keep the current binary; if a new binary fails to start 3 consecutive times, it rolls back automatically to `artex.old` (keeping the broken binary as `artex.failed`).
- **Rollback anytime**: the previous version is kept as `artex.old` with a **Rollback to Previous** button (note: DB schema does not roll back).
- **Restarts interrupt running tasks** — update when idle.
- **Disabled on dev builds**: builds tagged `dev` or with dirty `git describe` suffixes disable in-app updates to prevent overwriting local debug binaries.
- If a proxy is needed to reach GitHub, configure **Global Proxy** on the same page; updates enforce HTTPS and only download from GitHub domains.

### Option 2: Update Script

```bash
cd ARTEX-God
./update.sh
```

Optionally pulls latest commits via `git pull`, rebuilds the static frontend, and recompiles `./artex`.

### Option 3: Prebuilt Binary (Releases)

Download the new release zip from [Releases](https://github.com/Xiao1an/ARTEX-God/releases), stop the old process, replace `artex` and `skills/` (keeping `config.json` and `data/`), and restart:

```bash
cp -r <extracted>/skills ./ && cp <extracted>/artex ./
./start.sh
```

### Option 4: Rebuild from Source

```bash
git pull
cd web && npm ci && npm run build:static && cd ..
cp -r web/out server/webui/dist
CGO_ENABLED=0 go build -tags embedui -o artex ./cmd/artex
# Restart ./start.sh
```

---

## Configuration

**Database** (`config.json`, or override with `ARTEX_PG_DSN`):

```json
{
  "database": {
    "host": "127.0.0.1", "port": 5432,
    "user": "artex", "password": "yourpass",
    "dbname": "artex", "sslmode": "disable"
  }
}
```

**LLM**: `export ANTHROPIC_API_KEY=sk-...` (or `OPENAI_API_KEY`), or configure under **LLM Config** in the UI.
Optional: `ARTEX_LLM_PROVIDER`, `ARTEX_LLM_MODEL`, `ARTEX_LLM_BASE_URL`, `ARTEX_LLM_PROXY`.

**Concurrency**: Worker agents per task are configured in **System Settings** (default: 3).

**Common flags**: `./start.sh -addr :8787 -proxy :8788` (`-addr` serves frontend+API; `-proxy` is the recording MITM proxy). Flags are forwarded directly to `artex`.

### Reverse Proxy (HTTPS / Port 443 Only)

Frontend, API, and SSE share a single backend port (`:8787`), and live event streams use the **same origin** by default — so **`NEXT_PUBLIC_SSE_BASE` is not needed**. Expose only 443 publicly and keep 8787 internal.

SSE requires buffering to be disabled on the reverse proxy so events stream in real time. Nginx example:

```nginx
server {
    listen 443 ssl;
    server_name your.domain.com;
    # ssl_certificate / ssl_certificate_key ...

    location / {
        proxy_pass http://127.0.0.1:8787;
        proxy_set_header Host $host;
        proxy_set_header X-Forwarded-Proto $scheme;

        # Critical for SSE: disable buffering, long timeout, HTTP/1.1
        proxy_buffering off;
        proxy_cache off;
        proxy_read_timeout 3600s;
        proxy_http_version 1.1;
        proxy_set_header Connection "";
    }
}
```

> Only set `NEXT_PUBLIC_SSE_BASE` at **build time** if SSE must use a different origin (e.g., a separate subdomain); runtime env vars do not affect static exports.

---

## Development

### Manual Finding Retest

The **Retests** tab on task details lets you browse findings in that task, inspect prior verdicts/evidence, and trigger retests manually. Launching keeps you on the tab with a spinner and **Retesting** badge, automatically updating finding status when confirmed fixed.

You can also click **Retest** in the findings list (flat, grouped, or asset views) or **Start Retest** in finding details. Add optional patched version, test conditions, or limitations to launch an isolated `retester` agent session. Verdicts are **Still Reproducible**, **Fixed**, or **Inconclusive**; every verdict, evidence block, and session link is kept in finding details.

New backends seed an editable **Retester** (`retester`) agent configurable in Agent Management (prompt, LLM, budget, tools). If a retest completes successfully with verdict **Fixed**, finding status updates automatically to **Fixed** while keeping original evidence and reports. Running/failed/stopped/other verdicts leave status unchanged. Retests are deduplicated while running and can be re-triggered after stop, failure, or restart.

Retest history is currently viewable in finding details and sessions (not yet included in report exports, archive bundles, or auto-bound traffic). Demo mode generates clearly labeled mock records only.

### Running Locally & Testing

```bash
./dev.sh    # backend(:8787) + proxy(:8788) + next dev(:5173) → http://localhost:5173
```

- Backend: `go run ./cmd/artex` (omitting `-tags embedui` skips embedded frontend)
- Frontend: `cd web && npm run dev` (proxies `/api` to backend with HMR)
- Tests: `go test ./...`
- Mock preview (no backend): `cd web && NEXT_PUBLIC_MOCK=1 npm run dev`

---

## Architecture

ARTEX is a **multi-agent autonomous penetration testing platform**: single Go monolith (with embedded Next.js frontend) + PostgreSQL, powered by the [`norma`](https://github.com/Autumn-27/norma) SDK (`agentcore` / `tool` / `permission` / `harness` / `memory` / `transcript`). Its core is a **dual-graph architecture** paired with two autonomy mechanisms: **cross-worker execution trace sharing** and **a persistent shared planner todolist**.

### Layers

```mermaid
flowchart TB
  subgraph FE["Frontend Next.js (embedded via go:embed)"]
    UI["Dashboard · Tasks · Assets · Coverage · Traffic · Workspace · Settings"]
  end
  subgraph SRV["server (Go net/http)"]
    API["REST /api/* · JWT Auth · SSE"]
    ENG["engine scheduling loop"]
    MGR["Manager · task/engine/store lifecycle"]
  end
  subgraph AG["agent (norma SDK)"]
    GO["goals · decomposition + scope extraction"]
    PL["planner · sole intent generator"]
    WK["worker · executor ×N"]
    MA["mainagent · human-in-the-loop"]
  end
  subgraph DB["PostgreSQL"]
    AGRAPH["Asset Graph · assets / companies / task_scope"]
    EGRAPH["Exploration Graph · exploration_nodes / anchors / activity"]
  end
  subgraph SUB["Supporting Subsystems"]
    PROXY["Recording Proxy · MITM + CA capture"]
    GUARD["guard / intercept · tool approval gate"]
    ENR["enrich · async DNS / HTTP enrichment"]
    EXT["MCP · skills · memory · report"]
  end

  UI -->|HTTP| API
  API --> MGR --> ENG
  ENG --> PL
  ENG --> WK
  API --> MA
  API --> GO
  PL --> DB
  WK --> DB
  MA --> DB
  GO --> DB
  WK -->|"Full Bash / HTTP capture"| PROXY
  WK --> GUARD
  WK --> ENR
  PL -.-> EXT
  WK -.-> EXT
  MA -.-> EXT
```

| Layer | Responsibility |
| --- | --- |
| **Frontend** | Static Next.js export embedded via `go:embed`; visualizes tasks, assets, lineage, coverage, and human-in-the-loop chat |
| **server** | `net/http` routing, JWT auth, SSE; `Manager` owns task/engine/store lifecycle |
| **engine** | One `plannerLoop` + N worker goroutines per task; intent claiming, timeout, pause, and drain |
| **agent** | goals / planner / worker / mainagent; `ToolSet` exposes both graphs as LLM tools |
| **db** | Postgres persistence (pgx); idempotent schema initialization via `go:embed` |
| **Subsystems** | MITM recording proxy, approval gate, async enrichment, MCP/skills/memory/reports |

### Dual-Graph Architecture: Exploration Graph + Asset Graph

The system separates **what the objective is** from **what has been tested** into two independent graphs joined by anchors:

- **Asset Graph (global, shared)**: single source of truth across tasks (`root_domain / subdomain / ip / service / app / endpoint`), grouped by company with programmatic hierarchy and deduplication keys.
- **Exploration Graph (per-task)**: reasoning and execution history (`goal / intent / fact / finding / hint`) connected by `spawns / derived_from / yields / proves` lineage edges.
- **Connected via anchors**: `exploration_anchors(node_id, asset_id)` links intents/facts/findings to assets, enabling **asset test coverage** and the **coverage graph**.

```mermaid
flowchart LR
  subgraph EG["Exploration Graph (per-task · lineage)"]
    direction TB
    G["goal"]
    I1["intent A"]
    F1["fact"]
    I2["intent B"]
    FD["finding"]
    G -->|spawns| I1
    I1 -->|yields| F1
    F1 -->|derived_from| I2
    I2 -->|proves| FD
  end
  subgraph AG["Asset Graph (global · shared truth)"]
    direction TB
    RD["root_domain"]
    SD["subdomain"]
    SV["service"]
    EP["endpoint"]
    RD --> SD --> SV --> EP
  end
  I1 -. anchor .-> SD
  F1 -. anchor .-> SV
  I2 -. anchor .-> EP
  FD -. anchor .-> EP
```

> Division of labor: **planner** inspects graph state, evaluates goals, and dispatches **intents** only for uncovered directions; **worker** claims **one intent**, runs real tools, writes back new assets/facts/findings, and stops.

### Engine & Intent Lifecycle (Closed Loop)

```mermaid
sequenceDiagram
  autonumber
  participant EV as Graph-change debounce
  participant P as planner
  participant FR as frontier intent queue
  participant W as worker
  participant PX as Recording Proxy
  participant DB as Dual Graphs + activity

  EV-->>P: Wake up
  P->>DB: Read state (graph_overview + coverage/scope)
  P->>FR: Dispatch 0..N intents (with asset_ids)
  Note over P,FR: Most wake-ups dispatch 0 intents
  W->>FR: claimNext claims one intent
  W->>DB: Load raw asset context for asset_ids
  W->>PX: Execute real tools (Kali / Bash / HTTP)
  PX-->>W: Response (recorded + CA verified)
  W->>DB: Write back fact / asset / finding + activity steps
  DB-->>EV: Graph changed
  EV-->>P: Wake up again (closed loop)
```

### Cross-Worker Trace Sharing

Workers often uncover valuable clues (errors, responses, hidden params) in execution traces that never become formal facts. To avoid duplicate effort, workers can search peers' traces:

- `search_all_worker_traces(q)`: keyword search across **other workers' steps** in the same task (automatically excludes self), returning matches with `intent_id`.
- `list_worker_traces` / `get_worker_trace(intent_id, step_ids=[…])`: list prior workers and fetch exact step details.

```mermaid
flowchart LR
  WA["worker A (intent #12)"] -->|"activity per step"| ACT[("Exploration Graph · activity log")]
  WB["worker B (intent #34)"] -->|"activity per step"| ACT
  WC["worker C (intent #56)"] ==>|"1) search_all_worker_traces(q)"| ACT
  ACT ==>|"2) match steps from A/B (excl. self)"| WC
  WC ==>|"3) get_worker_trace(id, step_ids)"| ACT
  ACT ==>|"4) return full step output"| WC
```

### Shared Planner Todolist → Stable Multi-Step Chains

Multi-step attack chains (injection → creds → lateral movement → privesc) break if dispatched all at once. Because planner runs in a fresh session on every wake-up, it keeps a **persistent per-task todolist** across rounds, recording the chain once and dispatching each step only after prerequisite facts exist.

```mermaid
flowchart TB
  subgraph TODO["Shared todolist (per-task · persistent across wake-ups)"]
    direction LR
    T1["1 Injection  [done]"]
    T2["2 Creds      [active]"]
    T3["3 Lateral    [pending]"]
    T4["4 Privesc    [pending]"]
    T1 -.prereq met.-> T2 -.-> T3 -.-> T4
  end
  R1["Round 1 · dispatch ①"] --> T1
  R2["Round 2 (① yields fact) · dispatch ②"] --> T2
  R3["Round 3 (② yields fact) · dispatch ③"] --> T3
```

---

## References

- https://github.com/oritera/Cairn
- https://github.com/Autumn-27/ARTEX

## License & Disclaimer

### Open-Source License

This project is licensed under the **GNU Affero General Public License v3.0 (AGPL-3.0)**. See [LICENSE](LICENSE) in the repository root for full terms.

Anyone may freely use, modify, and distribute this project, provided **derivative works are also licensed under AGPL-3.0**; in particular, **if you modify and offer this software as a networked service, you must disclose the complete corresponding source code to its users**.

> ⚠️ **Important**: The open-source license does not restrict how software is used. The usage restrictions and disclaimer below constitute additional terms and notices from the authors — please comply strictly.

**ARTEX is strictly for personal learning, code research, and local technical verification. Do not use it to test any live system or website.**

### Permitted Scope

- Reading, studying, and researching the source code, and verifying technical concepts in **isolated local environments**;
- Non-offensive uses including personal learning, academic research, and code review.

### Prohibited Conduct

- **Strictly prohibited** from scanning, probing, exploiting, or attacking any website, online service, or networked system (regardless of authorization or ownership);
- Strictly prohibited from real-world penetration testing, red/blue exercises, or production environments;
- Strictly prohibited from unauthorized intrusion, data theft, extortion, DoS/DDoS, or any destructive or criminal activity;
- Strictly prohibited from any conduct violating applicable laws or regulations in your jurisdiction.

### Compliance Responsibility

Users are solely responsible for complying with all applicable cybersecurity, data protection, and computer-crime laws in their country or region (including, in mainland China, the Cybersecurity Law, Data Security Law, Personal Information Protection Law, and relevant judicial interpretations). **All legal liabilities and consequences arising from use of this tool rest solely with the user.**

### Disclaimer

This project is provided "AS IS" without warranties of any kind, express or implied. The authors and contributors assume no liability for any direct or indirect damages, data loss, system damage, or legal disputes resulting from using this tool. **By downloading, installing, or using this project, you acknowledge that you have read, understood, and agreed to all terms above.**
