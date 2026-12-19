---
name: api-recon
description: Use when collecting and enumerating web application API endpoints, frontend routes, and parameters.
---

# API Recon (Frontend Interface Reconnaissance)

Within **authorized scope**, discover as completely as possible: **backend APIs** (paths, methods, parameters, response shapes), **frontend routes**, and **UI feature triggers** (tabs, modals, table actions, etc.).

---

## Boundaries & Prohibitions (Agent Must Read)

This skill covers **API and parameter-surface reconnaissance only** — not vulnerability hunting or exploitation.

### Task Boundaries

| Area | Allowed | Prohibited |
|---|---|---|
| **Goal** | Enumerate paths, methods, parameters, routes, UI triggers | SQLi/XSS/IDOR/brute force/fuzzing, tampered requests, destructive actions |
| **Auth** | Hook + stub/mock to bypass **client-side** login gates | Asking for or guessing credentials; submitting real login forms |
| **Runtime** | Hook endpoints without creds using mock responses so SPA enters the post-login shell | Workflows requiring a real backend session |

### Unauthenticated Dynamic Analysis (Phase 3 Default)

1. Use `preload.js` / `runtime_harvest.js` to **intercept and stub** login, permission, and menu bootstrap APIs;
2. Return mock bodies with **valid shape, success business code, and optionally empty data** for business queries;
3. Keep the SPA rendering authenticated views without a real backend or on 401s so it fires more XHR/fetch/WebSocket calls;
4. **Empty data, blank tables, and placeholder UI are expected** — do not pivot to real logins or vulnerability tests.

**In one sentence**: use mocks to prop open routes and component mounts, **recording outbound requests only**; what the backend returns does not matter — what matters is **which endpoints the frontend calls**.

### Hard Process Prohibitions

| Prohibited | Do Instead |
|---|---|
| Grepping/curling/reading main entry `index-*.js` before Phase 1 completes | Run `OUTDIR/harvest_static.py` |
| Writing ad-hoc `extract_apis.py` instead of harvest | Edit `OUTDIR/harvest_static.py` and re-run |
| Repeating the same failed grep/command ≥2 times | Change strategy: read tool_logs, update harvest, check reference |
| Skipping Gate A/B and running raw `scripts/` copies | Copy to `OUTDIR` and tailor for target |
| Real username/password, OTP, or OAuth auth | Stub/mock (above) |
| Skipping stubs to "get real data" or testing IDOR/injection | Record outbound only |
| Deletes, sensitive exports, or bulk writes | Same restriction applies to coverage clicks |
| Claiming all pages/APIs found without runtime + dynamic enumeration | Meet Completion Definition or state limitations |
| Claiming all params known without trigger matrix + diff | Phase 3b matrix + Phase 5 diff |
| Inferring required/optional from a single runtime sample | Multi-sample diff or validation/error inference |

---

## Two-Layer Model + Runtime Modes

| Layer | Output | Ceiling |
|---|---|---|
| **Static** (JS bundle) | Full endpoint paths, draft routes, callsite field hints | No HTTP methods; params require Phase 1b; misses runtime-assembled URLs |
| **Runtime** (live session) | Methods, bodies, responses, dynamic URLs, WS/SSE; multi-sample diff fills params | Only fires requests for rendered pages; single sample cannot distinguish required vs optional |

| Mode | Engine | Best For |
|---|---|---|
| **depth** | `runtime_harvest.js` (Puppeteer) | API inventory, METHOD/params/responses, WS/SSE, reproducible batch runs |
| **coverage** | browser + `preload.js` | Clicking tabs/modals/tables for deeper feature coverage |
| **both** | depth then coverage | Most complete, longest runtime |

**Parameter methodology** (no universal script): find paths via harvest/regex; find params via **anchor window expansion + UI binding chain + multi-sample diff + error inference** (grep recipes in [reference.md](reference.md) Section J).

---

## Completion Definition

All must hold before claiming recon is complete:

- [ ] **Static**: Phase 1 harvest produced `api_static.txt`, `routes.txt`, `js/`
- [ ] **Runtime**: at least depth or coverage; coverage/both must have **active Hooks + dynamic enumeration loop**
- [ ] **Inside shell**: business paths stay off `/login` (mind hash routing)
- [ ] **Params**: coverage/both completed trigger matrix + `param_samples.json`; Phase 5 merged `params_merged.json`
- [ ] **Depth** (if module pages are blank): Phase 4 restored permission tree and re-ran until **module-level APIs** appeared (not just locale/bootstrap)
- [ ] **Delivery**: Phase 5 artifacts complete; `insert_assets` writes discovered services and endpoints

---

## Scripts & Gates

`scripts/` contains reference templates only — **never** run them unmodified as final output.

**Rule**: read → tailor for target → write to `OUTDIR` (e.g. `recon/`) → log `CHANGES.md`.

| Gate | When | Reference → OUTDIR Copy | Common Adjustments |
|---|---|---|---|
| **A (Static)** | After Phase 0, before **first** harvest/spider | `harvest_static.py` / `spider_mpa.py` | Default regex works on most sites; tweak manifest parsing, webpack/Vite `publicPath`, MPA exclude/cookie only if needed |
| **B (Runtime)** | After Phase 2, before depth/coverage | `runtime_harvest.js` / `preload.js` + `config.json` | Cookie/localStorage keys, neutralize success value, stubs, login regex, API prefix, hash/history |

**Mandatory SPA order**:

| Step | Required | Prohibited |
|---|---|---|
| After Phase 0 | Next Bash = `python3 OUTDIR/harvest_static.py <URL> OUTDIR` | curl/grep/Read main entry `index-*.js` (usually >500KB) |
| Gate A | Copy script → minor tweaks if needed → **run immediately** | Manually extracting APIs before deciding to harvest |
| Before Phase 1 ends | Validate with `wc -l`; fix harvest and retry on 404 | Ad-hoc extract scripts; repeated greps on unfetched URLs |
| Phase 1b onward | Grep only `OUTDIR/js/*.js` | Substituting main bundle for harvest |

- **MPA**: next Bash after Phase 0 = `python3 OUTDIR/spider_mpa.py ...`

---

## Tool & Output Constraints

| Constraint | Rule |
|---|---|
| Large files | Never Read/grep `index-*.js` (>100KB) into context; batch-process with `OUTDIR` scripts |
| grep output | Always pipe `\| head -20` or `-m 5`; report path summaries only, no bundle dumps |
| Verification | Use `wc -l`, `ls \| wc -l`; don't Read whole directories |
| Initial regex probe | Optional, ≤1 time, ≤50KB chunks or HTML only |
| reference | Keep recipes/templates/troubleshooting in [reference.md](reference.md) |

---

## Execution Roadmap

```
Phase 0 Classify + OUTDIR
  → Gate A → Phase 1 harvest (★ run immediately ★)
  → Phase 1b Parameter reversing
  → Phase 2 Auth Three Gates → config.json
  → Gate B → Phase 3 Runtime + param matrix
  → Phase 4 Permission tree (if needed) → re-run Phase 3
  → Phase 5 Merge report + insert_assets (all discovered services & endpoints — do not miss any)
```

Check off in order; **do not advance until the previous phase completes**:

1. [ ] **Phase 0**: Classify SPA/MPA; create `OUTDIR`
2. [ ] **Gate A + Phase 1**: Copy script → **immediately** harvest → verify `wc -l`
3. [ ] **Phase 1b**: Anchor expansion + binding layer → `param_candidates.json`
4. [ ] **Phase 2**: Auth three gates → `config.json`
5. [ ] **Gate B**: Tailor runtime scripts
6. [ ] **Phase 3**: depth / coverage / both; confirm inside shell; trigger matrix → `param_samples.json`
7. [ ] **Phase 4** (if needed): Permission tree → patch stubs → re-run Phase 3
8. [ ] **Phase 5**: Merge artifacts + report + `insert_assets`

---

## Phase 0 — Classify

Fetch entry HTML and **create `OUTDIR`** (do not edit `scripts/` inside the skill):

- **SPA**: empty shell + `<div id=app>` + chunks → Phases 1–5
- **MPA**: SSR + `<form>`, no endpoint bundle → after Gate A:

```bash
python3 recon/spider_mpa.py <BASE_URL> <OUTDIR> [--cookie "session=..."] [--max 300] [--depth 5] [--exclude "logout|delete|destroy"]
```

Outputs `forms.txt`, `links.txt`, `api_inline.txt`. If forms ≈ 0, switch to Phase 1.

---

## Phase 1 — Static

```bash
python3 recon/harvest_static.py <BASE_URL> <OUTDIR>
```

Parses HTML scripts → webpack/Vite manifest → downloads all lazy chunks → produces `js/`, `api_static.txt`, `routes.txt`, `chunkmap.txt`.

```bash
wc -l OUTDIR/api_static.txt OUTDIR/routes.txt
ls OUTDIR/js | wc -l
```

- Compare chunk count vs manifest; fix harvest and retry on 404s instead of curling chunks manually.
- Too few entries in `api_static.txt` → widen endpoint regex in `OUTDIR` and re-run (see reference).

### Phase 1b — Parameter Reversing

Paths come from Phase 1; parameters require separate recon. Aim to document field name, transport location, inferred type, required/optional status, sample value, and confidence.

#### 1b.0 — Transport Forms

| Form | Where Params Live | Static Clue |
|---|---|---|
| REST JSON | body + query | `(params\|data\|body)\s*:\s*\{` near path anchor |
| GraphQL | `variables` | gql templates, `$page: Int` |
| Legacy form | urlencoded | `<form>`, `FormData` |
| File upload | multipart | `FormData.append` |
| Path param | `/user/:id` | Route table + `useParams` / `$route.params` |
| Encrypted/signed | wrapped in `sign`/`data` | Hook encryption function input (reference Section D) |

Annotate each endpoint with `transport: query|json|form|graphql|encrypted`.

#### 1b.1 — Anchor Window Expansion

```bash
grep -n '"/api/user/list"' OUTDIR/js/*.js | head -20
grep -rhoaE '.{0,120}("/api[^"]+").{0,200}' OUTDIR/js/*.js | head -20
grep -rhoaE '(params|data|body|payload)\s*:\s*\{' OUTDIR/js/*.js | head -20
```

| Wrapper Layer | Parameter Clues |
|---|---|
| axios instance | `data` / `params` |
| Unified request | Interceptor-injected global fields |
| OpenAPI client | Generated method signatures |
| React Query / SWR | Hook second argument |
| Vue composable | Composable args |

Type hints: `yup`/`zod`/rules, `Form.Item name=`, embedded Swagger.

→ `param_candidates.json`: `{ path, fields[], source: "static-callsite", confidence }`

#### 1b.2 — Binding Layer

```
Form field → onFinish/handleSubmit → transform → API payload
```

| Source | Technique |
|---|---|
| Form submit | Trace submit → transform → API |
| Table search | `getFieldsValue()` → `params` |
| Route | `:id` / `?tab=` |
| Interceptor | Global `tenantId`, pagination, sign |
| Enum select | `options` → enum values |

Trace DevTools call stack upward from `fetch`/`XHR.send` to the payload builder.

#### 1b.3 — Three Payload Questions (≠ Phase 2 Auth Gates)

| Question | Answer |
|---|---|
| **Assembly** | Where payload is built & transformed |
| **Validation** | `required`, `pattern`, `enum` |
| **Transport** | path / query / body / multipart / headers |

#### 1b.4 — Handoff to Phase 3

Candidates come from static/binding layers; **required/optional/conditional dependencies** require Phase 3 trigger matrix + diff + Phase 5 error inference.

---

## Phase 2 — Three Auth Gates

Grep in `OUTDIR/js/` (with `head`) and record in `config.json` (recipes in reference):

| Gate | Question | Keywords |
|---|---|---|
| **Render Gate** | How does it detect login? | `isLogin`, `getToken`, Cookie/localStorage |
| **Interceptor Gate** | What triggers redirect to `/login`? | `response_code`, `errno`, axios interceptor |
| **Content Gate** | Where do menus/permissions come from? | `menu`, `permission`, `role`, `acl`, `routes` |

Never guess localStorage key names — confirm from chunks or request chains.

**Exit = Gate B**: persist findings to `config.json` and update `OUTDIR/runtime_harvest.js` / `preload.js`.

### Phase 2b — API Observation (Optional)

| Config | Output |
|---|---|
| `recordDetail: true` | `__API_RECON_DETAIL__` |
| `observe.xhrHeaders: true` | Header observations |
| `extractUrlsFromResponse: true` | Nested sub-APIs in responses |
| `observe.storageReads/cookieReads: true` | Backfill config |
| `neutralizeVueRouter: true` | `__API_RECON_ROUTES__` |

---

## Phase 3 — Runtime

Requires Gate B. Follow the unauthenticated mock policy. Set `"runtimeMode": "depth" | "coverage" | "both"` in `config.json`.

### Hooks & Stubs (depth + coverage)

| Tier | Scope | Purpose |
|---|---|---|
| L1 Exact | auth/permission/bootstrap stubs | Pass initial auth gates |
| L2 Negative Rewrite | All JSON responses | Rewrite unauth codes → success |
| L3 Fallback | Unmatched `/api` calls | Empty success body to mount UI |

- **depth**: fake auth + `forward` code rewrite + `stubs`; walks `routes` → `runtime_api.json`
- **coverage**: inject `preload.js` at **document-start** (CDP `addScriptToEvaluateOnNewDocument` or Userscript)

Verify `window.__API_RECON_PRELOAD__` exists and business paths stay off `/login`.

```bash
cd recon && npm install
node runtime_harvest.js config.json
```

### 3b — Dynamic Enumeration in Coverage Mode (Required)

1. Main nav / sidebar — click each item, wait 1–3s for network
2. Tabs — `role=tab`, `.ant-tabs-tab`
3. Tables — first-row view/edit/detail
4. Toolbar — export, filter, create (**avoid irreversible deletes**)
5. Each module — merge APIs/routes
6. SPA — controlled `pushState` for uncovered paths in `routes.txt` (never for MPA)

**Parameter trigger matrix** (required): capture per action and **diff samples**:

| Action | Typical Extra Params |
|---|---|
| Initial list load | Pagination + default filters |
| Search | keyword, filter |
| Advanced filter | More optional fields |
| Create / Edit | Full entity |
| Bulk / Export / Sort | `ids[]`, `exportType`, `sortField` |

**Outbound body/headers remain real under stubs** — trust the request, not stub responses. Output → `scan_raw.json`, `param_samples.json`, `api_detail.json`.

- **Vue**: `neutralizeVueRouter: true` + document-start preload
- **React**: `routes.txt` + sidebar clicks + `pushState`
- **both**: run 3a depth first, then 3b coverage

---

## Phase 4 — Permission Tree Restoration

**Trigger**: blank module pages or only bootstrap APIs (e.g. locale) per route → Content Gate not satisfied.

```bash
grep -rhoaE '"/api[^"]*(permission|perm|role|menu|acl)[^"]*"' OUTDIR/js/*.js | sort -u | head -30
grep -rhoaE 'userRouteAuth|getResultTree|routeMap|routeLink|menuList|authList' OUTDIR/js/*.js | head -20
```

Typical chain: `role_permissions` (flat codes) + `permissions/all` (tree) → `getResultTree` → `userRouteAuth[CODE].url`.

```bash
python3 recon/extract_route_map.py recon/js recon/
python3 recon/build_perm_tree.py recon/js recon/ --config recon/config.json
```

Produces `route_map.json`, `userRouteAuth.json`, `permissions_tree.json`, `*_stub.json`, `perm_codes_all.txt`.

Verify outer `response_code` matches Interceptor Gate, flat codes align with tree, and `routes` covers all `route_map` links. Update `config.json` and **re-run Phase 3**.

---

## Phase 5 — Merge & Report

### Deliverables

| File | Phase | Contents |
|---|---|---|
| `js/`, `api_static.txt`, `routes.txt`, `chunkmap.txt` | 1 | Static bundles & paths |
| `param_candidates.json` | 1b | Static parameter candidates |
| `config.json` | 2 | Three-gate & runtime config |
| `runtime_api.json` | 3a | Detailed depth capture (incl. WS/SSE) |
| `param_samples.json`, `scan_raw.json`, `api_detail.json` | 3b | Multi-samples, click logs, details |
| `route_map.json` etc. | 4 | Permission tree intermediates (if run) |
| `params_merged.json` | 5 | Merged parameter fields + confidence |
| `api_merged.txt` | 5 | `METHOD /path [params] [static\|runtime\|both]` |
| `site_map.json` | 5 | Routes, APIs, params, features, limitations |
| **insert_assets** | 5 | Write all discovered services & endpoints into the asset graph |

### 5b — Parameter Merging

Diff `param_samples.json` manually (no universal merge script). Confidence criteria in reference Section J7 (high/medium/low/pending).

### 5c — Error Inference

Within authorized scope, send incomplete requests to read 400 validation errors (**parameter recon, not vuln testing**): `field 'x' is required`, enum mismatches, etc. Mind outer wrappers (`data`, `variables`, pre-encryption `bizData`).

Report must state: `runtimeMode`, static/runtime API counts, param confidence, uncovered modules, and `CHANGES.md` summary relative to reference scripts.

Suggested `site_map.json` structure:

```json
{
  "site": "https://example.com",
  "runtimeMode": "both",
  "appType": "vue-spa",
  "routeGuardStrategy": ["nav-neutralize", "L1-auth", "L2-patch", "forward"],
  "apisFromStatic": [],
  "apisFromRuntime": [],
  "apis": [],
  "params": [{ "method": "POST", "path": "/api/user/list", "transport": "json", "fields": [] }],
  "frontendRoutes": [],
  "routesVerifiedByClick": [],
  "featuresTriggered": [],
  "limitations": ""
}
```

---

## General Notes

- **Framework-agnostic**: same lazy-load approach for webpack/Vite/Angular
- **Transports**: REST/JSON, GraphQL, WebSocket, SSE (gRPC-web out of scope)
- **SSR**: client fetches capturable; RSC/Server Actions partially enumerable
- **Blind spots**: JSVMP, WASM, strong HMAC/mTLS → static + note limitations
- **Param blind spots**: conditional fields, hidden params, WASM builders → mark pending/unreachable
- **Static is the safety net**: even when runtime is blocked, static enumerates endpoints

---

## Additional Resources

- Grep recipes, `config.json` template, troubleshooting, hooks, Section J param reversing, `site_map` template: **[reference.md](reference.md)**
- Reference script paths: see [Scripts & Gates](#scripts--gates) table
