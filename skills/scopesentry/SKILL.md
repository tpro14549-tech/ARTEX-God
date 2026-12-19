---
name: scopesentry-mcp
description: Manage a ScopeSentry security scanning platform via MCP (projects, tasks, templates, assets, nodes). Use when the user mentions ScopeSentry, MCP, API Key, scan tasks, or asset queries.
---

# ScopeSentry MCP Guide

For users connecting to an **already-deployed ScopeSentry instance** via Cursor or any other MCP client (no local source required).

## 1. Setup

### 1.1 Verify Service Access

- Default Web UI: `http://<HOST>`
- MCP endpoint: `http://<HOST>/mcp` (use the actual proxied `/mcp` URL if behind a reverse proxy)

### 1.2 Create an API Key

1. Sign in to the ScopeSentry Web UI
2. Open **API Key** management and create a key (or use an admin-provided endpoint)
3. Copy the `ssk_...` string (**shown once only**)

### 1.3 Configure Cursor MCP

Cursor → Settings → MCP → Add Server:

```json
{
  "mcpServers": {
    "scopesentry": {
      "url": "http://<YOUR_HOST>:8082/mcp",
      "headers": {
        "X-API-Key": "ssk_YOUR_KEY"
      }
    }
  }
}
```

Alternatively: `Authorization: Bearer ssk_YOUR_KEY`.

Restart MCP or reload Cursor and verify tools such as `list_projects` and `list_assets` appear.

---

## 2. Tool Overview

| Tool | Purpose |
| --- | --- |
| `list_projects` | Project tree grouped by tags (includes project IDs) |
| `list_projects_data` | Paginated project list searchable by name |
| `get_project` | Project details |
| `create_project` | Create a new project |
| `list_tasks` | Scan task list |
| `get_task` | Task details |
| `list_scan_templates` | Scan template list |
| `get_scan_template` | Template details |
| `list_plugin_modules` | Scan pipeline module names |
| `list_plugins` | Available plugins (hash + default args) |
| `create_scan_template` | Create a scan template |
| `create_scan_task` | Create a scan task |
| `list_assets` | Paginated asset query across types |
| `count_assets` | Count assets (`/api/assets/common/total`) |
| `get_asset_detail` | Asset or vulnerability details |
| `add_asset_tag` | Add a tag to an asset |
| `list_nodes` | List scan nodes |

Refer to each tool's MCP schema for exact arguments. `list_assets` and `count_assets` share identical `search` and `filter` syntax — use `count_assets` when you only need the total instead of paging through results.

---

## 3. Common Workflows

### 3.1 Query Assets by Project

When a project is known, pass `filter.project` to narrow the query and improve speed:

1. Call `list_projects` or `list_projects_data` to get the project **ObjectID** (`id` / `children[].value`)
2. Pass `filter.project` to `list_assets` (**must be the ObjectID, never the display name**)

```json
{
  "asset_type": "asset",
  "pageIndex": 1,
  "pageSize": 20,
  "search": "domain=^example.com",
  "filter": {
    "project": ["<PROJECT_OBJECT_ID>"]
  }
}
```

### 3.2 Create a Scan Task

1. Call `list_nodes` for online node names
2. Call `list_scan_templates` or `create_scan_template` for the template **ObjectID**
3. Call `create_scan_task`: `name` and `node` are required; `template` must be the template ID (not name)

**Target sources (`targetSource`, matching Web UI):**

| targetSource | Meaning | Required Params |
| --- | --- | --- |
| `general` | Direct target input | `target` |
| `project` | Read targets from projects | `project` (array of ObjectIDs) |
| `asset` | Search Web asset library | `search`; optional `project`, `filter`, `targetNumber` |
| `RootDomain` | Search root domains | `search`; optional `project`, `filter`, `targetNumber` |
| `subdomain` | Search subdomains | `search`; optional `project`, `filter`, `targetNumber` |
| `UrlScan` | Search URL scan results | `search`; optional `project`, `filter`, `targetNumber` |
| `*Source` (e.g. `subdomainSource`) | From asset-page selection/search | `search` when `targetTp=search`; `targetIds` when `targetTp=select` |

**Example — Direct root-domain scan:**

```json
{
  "name": "example-subdomain-enum",
  "node": ["node-1"],
  "template": "<TEMPLATE_OBJECT_ID>",
  "targetSource": "general",
  "target": "example.com\nfoo.com",
  "project": ["<PROJECT_OBJECT_ID>"]
}
```

**Example — Follow-up scan from discovered subdomains:**

```json
{
  "name": "example-ports-and-vulns",
  "node": ["node-1"],
  "template": "<FOLLOWUP_TEMPLATE_OBJECT_ID>",
  "targetSource": "subdomain",
  "search": "task==\"example-subdomain-enum\"",
  "project": ["<PROJECT_OBJECT_ID>"]
}
```

### 3.3 Full Root-Domain Recon (Two-Stage Recommended)

When starting from root domains, split full recon into two scans instead of running the whole pipeline at once so distributed nodes load-balance evenly:

1. **Stage 1 — Subdomain enumeration only**
   - `targetSource`: `general`
   - `target`: root domains (one per line)
   - Template: enable only `SubdomainScan` and `SubdomainSecurity`
   - Poll `get_task` until complete

2. **Stage 2 — Downstream modules**
   - `targetSource`: `subdomain`
   - `search`: `task=="<STAGE1_TASK_NAME>"` (exact match)
   - Optional `project` filter
   - Template: port scan, fingerprinting, vuln scan, etc. (omit `SubdomainScan`)

```mermaid
flowchart LR
  A[Root domains] --> B[Stage 1: general + SubdomainScan]
  B --> C[Subdomains stored]
  C --> D[Stage 2: subdomain + task==Stage1 name]
  D --> E[Ports / Assets / Vulns]
```

### 3.4 Create a Scan Template

1. `list_plugin_modules` → module names
2. `list_plugins` (filterable by `module`) → plugin `hash` and default `parameter`
3. `create_scan_template`: pass `modules` mapping module name → array of plugin hashes

---

## 4. Asset Queries (`list_assets` / `count_assets`)

Both return matching results/counts with identical `asset_type`, `search`, and `filter` parameters (`count_assets` returns `{ "total": N }`).

```json
{
  "asset_type": "subdomain",
  "search": "task==\"my-task\"",
  "filter": {"project": ["<PROJECT_OBJECT_ID>"]}
}
```

**Performance tip**: narrow with `filter.project` when known, and prefer `==` (exact) or `^` (prefix) on indexed fields over `=` (regex fuzzy match).

### 4.1 `asset_type` Values

`asset`, `RootDomain`, `subdomain`, `app`, `mp`, `UrlScan`, `SensitiveResult`, `DirScanResult`, `crawler`, `vulnerability`, `PageMonitoring`, `IPAsset`, `SubdomainTakerResult`

Aliases: `web` → `asset`, `vuln` → `vulnerability`, `ip` → `IPAsset`, `url` → `UrlScan`

### 4.2 Parameters

| Param | Description |
| --- | --- |
| `pageIndex` / `pageSize` | Pagination, defaults `1` / `20` |
| `search` | DSL expression (see below) |
| `filter` | Exact-match JSON filter (see below) |
| `sort` | `UrlScan` and `DirScanResult` only (by `length`) |
| `sid` | `SensitiveResult` only: rule name |

`search` and `filter` may be combined.

### 4.3 `search` DSL Expressions

Custom DSL (**not SQL**):

| Operator | Meaning | Indexed | Example |
| --- | --- | --- | --- |
| `=` | Fuzzy match (regex) | No | `domain=example` |
| `==` | Exact match | **Yes** | `port==443` |
| `!=` | Exclude | — | `port!="80"` |
| `&&` | AND | — | `domain==example.com && port==443` |
| `||` | OR | — | `title=admin || body=login` |

Indexed fields (`domain`, `ip`, `port`, `title`, etc.) use indexes **only** with `==` or prefix `^` (e.g. `domain=^example.com`).

**Common fields across all types**: `tag`, `task`, `rootDomain`. **Never put `project` in `search`** — use `filter.project`.

| asset_type | Fields |
| --- | --- |
| asset | domain, ip, port, service, app, title, statuscode, icon, banner, type, body, header |
| RootDomain | domain, icp, company |
| subdomain | domain, ip, type, value |
| app | name, icp, company, category, description, url, apk |
| mp | name, icp, company, category, description, url |
| UrlScan | url, input, source, resultId, type |
| SensitiveResult | url, sname, body, info, md5 |
| DirScanResult | url, statuscode, redirect, length |
| vulnerability | url, vulname, matched, request, response, level |
| crawler | url, method, body, resultId |
| PageMonitoring | url, hash, diff, response |
| IPAsset | ip, domain, port, service, webServer, app |
| SubdomainTakerResult | domain, value, type, response |

### 4.4 `filter` Exact Filters

JSON object: multiple values for the same key = **OR**; different keys = **AND**.

| Key | Meaning | Values |
| --- | --- | --- |
| `project` | Project | **ObjectID** from `list_projects` / `list_projects_data` |
| `task` | Source task | **Task name** from `list_tasks` |
| `port` | Port | e.g. `"443"` |
| `service` | Service/protocol | e.g. `"https"` |
| `app` | App fingerprint | e.g. `"Nginx"` |
| `icon` | Favicon hash | |
| `statuscode` | HTTP status | Primarily `asset` |
| `status` | Status | HTTP code for UrlScan/DirScan; triage state for vulns/sensitive |
| `level` | Severity | critical / high / medium / low / info |
| `type` | Type | e.g. DNS record type `A`, `CNAME` |
| `color` | Rule color | `SensitiveResult` |
| `sname` | Rule name | `SensitiveResult` |
| `tags` | Tags | |

| asset_type | Supported filter keys |
| --- | --- |
| asset | project, port, service, app, icon, statuscode, type, task, tags |
| RootDomain | project, tags |
| subdomain | project, type, task, tags |
| app / mp | project, tags |
| UrlScan | status, tags |
| DirScanResult | status, tags |
| SensitiveResult | status, color, sname, tags |
| crawler | project, task, tags |
| vulnerability | project, level, status, task, tags |
| PageMonitoring / SubdomainTakerResult | tags |
| IPAsset | project, port, service, app |

Example combined query:

```json
{
  "asset_type": "asset",
  "search": "domain=^example && port==443",
  "filter": {"project": ["<PROJECT_OBJECT_ID>"]},
  "pageIndex": 1,
  "pageSize": 10
}
```

### 4.5 Sorting (`sort`)

Supported only by **UrlScan** and **DirScanResult**:

```json
{"length": "ascending"}
```

---

## 5. Scan Template Module Names

`TargetHandler`, `SubdomainScan`, `SubdomainSecurity`, `PortScanPreparation`, `PortScan`, `PortFingerprint`, `AssetMapping`, `AssetHandle`, `URLScan`, `WebCrawler`, `URLSecurity`, `DirScan`, `VulnerabilityScan`, `PassiveScan`

---

## 6. Troubleshooting

| Symptom | Fix |
| --- | --- |
| No MCP tools appear | Check URL, API Key, and whether ScopeSentry is running |
| 401 / 403 | Recreate or replace API Key |
| Assets not found | Ensure `filter.project` is an ObjectID; never put `project` in `search` |
| Template/task create fails | `template` must be template ObjectID; `node` must be an online node name |
| Slow/hanging queries | Add `filter.project`; prefer `==` or `^` over `=` on indexed fields; reduce `pageSize` |
