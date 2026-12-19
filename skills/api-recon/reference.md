# api-recon — Reference Manual

Grep recipes, `config.json` templates, and troubleshooting. Run all greps against `js/`. For minified single-line bundles, run `js-beautify` or `sed 's/}/}\n/g'` if needed — contextual raw grep usually suffices.

## Script Notes

All files in `scripts/` are **reference templates**; tailor them to the target before running:

| Script | Typical Adjustments |
|---|---|
| `harvest_static.py` | Endpoint regex, webpack/Vite manifest parsing, micro-frontend `publicPath`, retries/concurrency |
| `runtime_harvest.js` | `neutralize` field names & success values, stub matching & body shapes, routes source, WS capture, `waitUntil`/`routeTimeout`/`proxy` |
| `preload.js` | `loginPathRe`, L1 stubs, `neutralize.fields`, `apiPattern`, L3 toggle, `recordDetail`, `observe.*`, `neutralizeVueRouter` |
| `spider_mpa.py` | `--exclude` destructive links, cookies, depth/max, same-origin filter |
| `extract_route_map.py` | `routeMap` / `routeLink` regex, KEY naming pattern |
| `build_perm_tree.py` | `userRouteAuth` parsing, `ROOTS`/`PREFIX_PARENT` hierarchy heuristics, outer stub field names |
| `config.json` | Single entry point for all site-specific settings above |

Put tailored scripts in the task working directory (e.g. `recon/`) and document changes in your report.

---

## A. Reversing the Three Auth Gates

### A1. Render Gate — "How does it check if logged in?"

```bash
grep -rhoaE '.{0,40}(isLogin|isAuthenticated|loggedIn|hasLogin|requireAuth)\b.{0,80}' js | head
grep -rhoaE 'function (getUser|getToken|getAuth)[0-9]?\([^)]*\)\{.{0,200}' js | head
grep -rhoaE '(localStorage|sessionStorage)\.getItem\("[^"]+"\)' js | sort -u
grep -rhoaE '(Cookies?|cookie)\.(get|load)\("[^"]+"\)' js | sort -u
grep -rhoaE '\batob\(|JSON\.parse\(|jwt|decode' js | head
```

Trace `isLogin = f(getUser())` → `getUser = decode(storage.read(KEY))` to identify **storage key**, **container** (Cookie vs localStorage), and **encoding**:

| Encoding | Config Forge Format |
|---|---|
| Plain string / `"1"` / token | `"value": "anything-truthy"` |
| `JSON.parse(x)` | `"value": "json:{\"id\":1,\"username\":\"admin\"}"` |
| `JSON.parse(atob(x))` | `"value": "b64json:{\"id\":1,\"username\":\"admin\"}"` |
| JWT | Unsigned/`alg:none` JWT, or bundle-embedded signing key |
| Encrypted (SM2/AES/RSA) | Look for hardcoded key; forge if render gate only decodes blob; otherwise rely on static |

→ Write into `cookies` / `localStorage`.

### A2. Interceptor Gate — "What triggers redirect to /login?"

```bash
grep -rhoaE '.{0,60}(interceptors\.response|axios|request\.use).{0,120}' js | head
grep -rhoaE '.{0,40}(response_code|errcode|errno|\bcode\b|\bret\b|\bstatus\b)\s*[=!]==?\s*[\-0-9]{1,4}.{0,60}' js | head -20
grep -rhoaE '.{0,40}(unauthorized|session.?expired|not.?logged|token.{0,10}invalid|未登录|登录已过期).{0,40}' js | head
grep -rhoaE '.{0,30}(location\.href|router\.(push|replace)|navigate)\([^)]*login[^)]*\)' js | head
```

Identify **field name**, **success value** (typically `0` or `200`), and **failure code causing redirect**. Verify with a junk session:

```bash
curl -sk -X POST -H 'Cookie: <fakekey>=junk' https://target/api/<protected> -d '{}' -H 'Content-Type: application/json'
```

→ Write into `neutralize.fields` + `neutralize.success`.

### A3. Content Gate — "Where do menus/permissions come from?"

```bash
grep -rhoaE '"/api[^"]*(permission|perm|role|menu|acl|resource|nav)[^"]*"' js | sort -u
grep -rhoaE '.{0,30}(menus|permissions|menuList|routeList|authList|role_permissions)\b.{0,120}' js | head
grep -rhoaE 'userRouteAuth|getResultTree|routeMap|routeLink|hasPermission|checkAuth' js | head
grep -rhoaE '([A-Z_][A-Z0-9_]*):\{name:"[^"]*",link:"/[^"]+"\}' js | head
```

**Two-layer data** (common in enterprise admin panels):

| API | Typical Payload | Consumer |
|---|---|---|
| `.../role_permissions` | `{ permissions: string[], role_type }` | Route guards, button ACLs |
| `.../permissions/all` | `tree[{ code, position, children }]` | Sidebar menu rendering |
| bundle `userRouteAuth` | `{ CODE: { url, name? } }` | code → frontend path |
| bundle `routeMap` | `{ KEY: { name, link } }` | Alias resolution (e.g. webpack `o.DASHBOARD`) |

Read the consumer code to confirm how `getResultTree(tree, permissions)` filters and what fields `v-if` / `hasAuth(code)` inspect.

**Manual forge** (small sites): add permissive payloads to `stubs`.
**Full permission tree restoration** (large sites): see **Section I**.

---

## B. config.json Template

```json
{
  "baseUrl": "https://target/",
  "runtimeMode": "both",
  "chromium": "/usr/bin/chromium",

  "cookies": [
    { "name": "auth", "value": "b64json:{\"id\":1,\"username\":\"admin\",\"role\":\"admin\",\"func\":{},\"permissions\":[\"*\"]}" }
  ],
  "localStorage": { "token": "faketoken", "isLogin": "1" },

  "neutralize": {
    "fields": ["response_code", "code", "errno", "ret", "status"],
    "success": 0,
    "flags": { "success": true, "message": "ok" }
  },
  "forward": true,
  "loginUrlPattern": "/login",
  "apiPattern": "/api/|/rest/|/graphql",

  "mockTier": "L1+L2",
  "recordDetail": true,
  "observe": {
    "storageReads": false,
    "cookieReads": false,
    "xhrHeaders": true
  },
  "neutralizeVueRouter": true,
  "stubs": [
    {
      "match": "permissions/all|/menu|role_permissions",
      "body": {
        "response_code": 0, "code": 0,
        "data": {
          "permissions": ["*"],
          "menus": [
            { "name": "dashboard", "path": "/dashboard", "show": true, "children": [] },
            { "name": "alert", "path": "/alert", "show": true, "children": [] }
          ]
        }
      }
    }
  ],

  "explore": {
    "clickTabs": true,
    "clickTables": true,
    "pushStateFallback": true,
    "maxMenuItems": 50
  },

  "routes": ["/dashboard", "/alert", "/asset", "/device", "/report", "/config", "/system"],
  "waitMs": 1500, "perRouteMs": 900, "headless": true,
  "waitUntil": "domcontentloaded",
  "routeTimeout": 12000,
  "proxy": "",

  "captureResponses": true, "recordWs": true, "respMax": 600
}
```

Field notes:
- `runtimeMode`: `depth` (Puppeteer), `coverage` (browser MCP), `both`
- `cookies[].value` prefixes: `b64json:` → base64(JSON); `json:` → raw JSON; unprefixed → literal
- `forward: true` forwards real requests and rewrites status codes; `false` stubs completely offline
- `mockTier`: preload tiers for coverage mode (e.g. `L1+L2`, `L1+L2+L3`)
- `routes`: from `routes.txt`; harness auto-appends discovered `<a href>` after forging menus
- `captureResponses` / `recordWs`: depth mode only
- `waitUntil`: use `domcontentloaded` for large SPAs to avoid hanging on `networkidle2`
- `routeTimeout`: per-route `page.goto` timeout (ms)
- `proxy`: passed to Puppeteer `--proxy-server` (or use `HTTP_PROXY` / `HTTPS_PROXY`)

### B1. Dual-Stub Template (`role_permissions` + `permissions/all`)

```json
"stubs": [
  {
    "match": "role_permissions",
    "body": {
      "response_code": 0,
      "data": {
        "permissions": ["MONITOR", "MONITOR_ALERT", "THREAT", "ASSETS_RISK"],
        "role_type": "SUPER_ADMIN"
      }
    }
  },
  {
    "match": "permissions/all",
    "body": {
      "response_code": 0,
      "data": [
        {
          "code": "MONITOR",
          "position": 1,
          "children": [
            { "code": "MONITOR_ALERT", "position": 1, "children": [] }
          ]
        }
      ]
    }
  }
]
```

Match outer field names (`response_code` / `code` / `data`) to Gate A2, and cover every leaf code in `permissions`.

---

## C. coverage Mode: preload Configuration

Edit the top `CONFIG` object in `scripts/preload.js` or replace prior to CDP injection:

```javascript
const CONFIG = {
  loginPathRe: /\/(login|signin)(\/|$|\?)/i,
  mockTier: 'L1+L2',
  forward: true,
  recordDetail: true,
  extractUrlsFromResponse: true,
  neutralizeVueRouter: true,
  observe: { storageReads: false, cookieReads: false, xhrHeaders: true },
  neutralize: { fields: ['response_code', 'code'], success: 0 },
  stubs: [ /* same as config.json stubs */ ],
  apiPattern: /\/(api|apis|v\d+|dev|internal|graphql)\//i,
};
```

Verify `window.__API_RECON_PRELOAD__ === true` and pathname stays stable.

Export recorded data:

```javascript
JSON.stringify({
  apis: [...window.__API_RECON_LOG__],
  detail: window.__API_RECON_DETAIL__,
  routes: [...(window.__API_RECON_ROUTES__ || [])],
  observe: window.__API_RECON_OBSERVE__,
}, null, 2)
```

---

## D. preload / runtime Hook Capabilities

| Capability | API Discovery Value | Support |
|---|---|---|
| Hook fetch / XHR.open | Captures URL/method | ✅ `recordDetail` + `__API_RECON_LOG__` |
| Hook XHR.setRequestHeader | Discovers Authorization etc. | ✅ `observe.xhrHeaders` |
| Hook localStorage/cookie reads | Confirms session keys | ⚠️ Optional `observe.storageReads/cookieReads` |
| Vue route extraction | Supplements `frontendRoutes` | ✅ `__API_RECON_ROUTES__` (loaded routes) |
| Vue guard neutralize / login block | Opens modules to fire APIs | ✅ `neutralizeVueRouter` + native nav block |
| React route extraction | Supplements routes | ⚠️ Static + clicking only |
| Login redirect block | Stays inside shell | ⚠️ Blocks login path only |
| Crypto library hooks (CryptoJS/SM) | Decrypts body params | ❌ Manual hook required on encoder input |
| Anti-debugging bypass | Needed if runtime blocks | ❌ Manual handling; static still works |

---

## E. Endpoint Extraction Regex (When Static Finds Too Few)

```bash
grep -rhoaE '"/[a-z][A-Za-z0-9_/\-]{3,}"' js | sort -u
grep -rhoaE '/api/[a-zA-Z0-9_./-]+' js | sort -u
```

---

## F. Troubleshooting

| Symptom | Cause → Fix |
|---|---|
| Very few static APIs | Endpoint dialect mismatch → widen regex (Section E) |
| Chunk count ≪ manifest | CSS-only or undeployed chunks; 404s retried |
| Runtime stays on login page | Render Gate wrong → recheck A1 key, container, encoding, domain |
| Enters shell, blank modules | Content Gate → forge menus (A3); verify `routes` paths |
| Only bootstrap/locale per route | Missing perm codes → restore tree (Section I); dual stubs |
| Sidebar present, child pages blank | Missing intermediate nodes or code mismatch vs `userRouteAuth` |
| Every API redirects to login | Interceptor Gate → check `neutralize`; handle nested fields |
| 0 WS frames | Subscription waits for interaction; increase `perRouteMs` |
| Empty response bodies | Real responses only captured when `forward: true` |
| Missing Chromium | Install Chromium or set `config.chromium` / `CHROMIUM` |
| Redirects despite heavy mocks | Hook injected late or missed `location.href` → document-start |
| Empty lists | Expected under L3; click tabs/settings/details |
| Redux actions mistaken for routes | Filter internal paths containing get/set/change/clear/toggle/upload |
| Vue still redirects | preload not injected at document-start |
| URLs in responses not logged | Enable `extractUrlsFromResponse` or inspect `__API_RECON_DETAIL__` |
| Unknown Authorization header | Enable `observe.xhrHeaders` or check DevTools |
| Runtime very slow / hangs | Use `waitUntil: domcontentloaded` and lower `routeTimeout` |
| Proxy errors | Verify `proxy` / env vars match curl port |

---

## G. Hardened Targets

When the server strictly enforces sessions (unforgeable signed cookies, server-rendered menus), runtime stops at the shell. Expected behavior:

- **Static suffices for endpoint enumeration** — paths live in client bundles.
- When authorized, run the same harness with a **real session** (`forward: true`, no neutralize) to capture live methods/params/responses.

---

## H. Single-Task Checklist

1. Confirm authorized scope
2. Read, tailor, and run `scripts/harvest_static.py` → review `api_static.txt`, `routes.txt`
3. Phase 1b: anchor expansion + binding layer → `param_candidates.json` (Section J)
4. Reverse A1/A2/A3 → write `config.json`
5. Read and tailor `runtime_harvest.js` / `preload.js`
6. `runtimeMode=depth`: `npm install` → run harvest script
7. `runtimeMode=coverage/both`: document-start preload → dynamic clicks + **param trigger matrix**
8. Blank modules → **Section I** permission tree → patch stubs → re-run
9. Multi-sample diff + error inference → `params_merged.json`
10. Merge → `site_map.json` + `api_merged.txt`, documenting coverage, gaps, and script edits

---

## I. Permission Tree Restoration (Phase 4 Deep Dive)

### I1. Locate the Auth Module

```bash
grep -l 'userRouteAuth' js/*.js
grep -l 'routeMap\|routeLink' js/*.js
grep -rhoaE 'getResultTree|role_permissions|permissions/all' js | head
```

Record permission API paths, response field names, and consuming chunk filenames.

### I2. Extract `routeMap`

```bash
python3 scripts/extract_route_map.py recon/js recon/
# Output: recon/route_map.json
```

If `[!] no routeMap pattern found`, relax the regex in `extract_route_map.py` or grep manually:

```bash
grep -rhoaE '([A-Z_][A-Z0-9_]*):\{name:"[^"]*",link:"/[^"]+"\}' js | head -20
```

### I3. Build Permission Tree + Stubs

```bash
python3 scripts/build_perm_tree.py recon/js recon/ --config recon/config.json
```

Adjust at the top of the script as needed: `DEFAULT_ROOTS`, `DEFAULT_PREFIX_PARENT`, `DEFAULT_EXTRA_PARENT`.

### I4. Check Stub Consistency

```bash
wc -l recon/perm_codes_all.txt
python3 -c "import json; m=json.load(open('recon/route_map.json')); r=set(json.load(open('recon/config.json'))['routes']); print('missing', [v['link'] for v in m.values() if v['link'] not in r])"
```

### I5. Re-run Runtime & Compare

```bash
node recon/runtime_harvest.js recon/config.json
```

| Before Forge | After Forge (Success) |
|---|---|
| Same 3–5 bootstrap calls per route | Different module APIs per route |
| Only `/api/locale/language` | Real `/api/web/...` module endpoints |
| Single-digit routes | 80–110+ routes from `route_map` |

### I6. If Still Failing

- **coverage mode**: click sidebar + tabs (permissions may gate lazy fetches)
- **stub shape**: compare nesting against a real authenticated response
- **extra guards**: grep `hasPermission|checkRole|func.` and add to `role_permissions.permissions`
- **static fallback**: paths remain in `api_static.txt`; keep `param_candidates.json` + captured samples

---

## J. Parameter Reversing (Phase 1b / 5b / 5c)

**Methodology, not a generic script.** Use regex for paths; use anchor expansion, UI binding traces, multi-sample diffs, and error inference for parameters.

### J1. Anchor Window Expansion

```bash
grep -n '"/api/user/list"' js/*.js
grep -rhoaE '.{0,120}("/api[^"]+").{0,200}' js | head
grep -rhoaE '(params|data|body|payload)\s*:\s*\{' js | head
grep -rhoaE '(get|post|put|delete|patch)\([^,]+,\s*\{' js | head
```

### J2. Wrappers & Transport Forms

```bash
grep -rhoaE '(axios|request)\.(get|post|put|delete|patch)\(' js | head
grep -rhoaE 'interceptors\.(request|response)' js | head
grep -rhoaE '(query|mutation)\s+\w+|gql`|graphql\(' js | head
grep -rhoaE '\$[a-zA-Z_]+\s*:\s*(Int|String|Boolean|\[)' js | head
grep -rhoaE 'FormData|\.append\(' js | head
grep -rhoaE 'path:\s*"/[^"]*:[^"]+"' js | head
grep -rhoaE 'useParams|route\.params|\$route\.params' js | head
```

### J3. Validation Gates — Required / Format / Enum

```bash
grep -rhoaE '(required|message|pattern|enum|validator)\s*:' js | head
grep -rhoaE 'yup\.|zod\.|async-validator|Form\.Item|a-form-item|el-form-item' js | head
grep -rhoaE 'rules\s*:\s*\[|name:\s*["\'][a-zA-Z_]+["\']' js | head
grep -rhoaE 'label.*value|options\s*:\s*\[' js | head
```

### J4. Binding Layer — Form → API

```bash
grep -rhoaE 'onFinish|handleSubmit|getFieldsValue|validateFields' js | head
grep -rhoaE '(pick|omit|transform|dayjs|moment)\(' js | head
```

Trace DevTools → Network → Initiator call stack upward from `fetch`/`send`.

### J5. Encrypted Parameters

```bash
grep -rhoaE 'encrypt|decrypt|sign|CryptoJS|sm2|sm3|sm4|RSA|AES' js | head
```

**Never guess fields from ciphertext** — hook the encoder function's **input** to capture plaintext payloads.

### J6. Parameter Trigger Matrix (Required in Phase 3)

| Action | Focus |
|---|---|
| Initial list load | Pagination defaults |
| Search | keyword, filters |
| Advanced filter | optional fields |
| Create / Edit | full entity |
| Bulk / Export | `ids[]`, `exportType` |
| Sort / Page | `sortField`, `order` |

Output `param_samples.json`: `[{ "path", "method", "action": "search", "body", "query", "headers" }]`

### J7. Confidence Criteria

| Level | Condition |
|---|---|
| **High** | Static callsite + ≥2 matching runtime samples |
| **Medium** | Static only, or 1 runtime sample |
| **Low** | Inferred from response/error only, unverified |
| **Pending** | Known statically, UI/permission not reached |

### J8. Quick Recipes by Scenario

| Scenario | Order |
|---|---|
| REST list page | J1 payload object → J6 4-action diff → J3 rules |
| Create/Edit form | J3 Form names → J4 submit chain → runtime submit + intentional blank 400 |
| GraphQL | J2 `variables` decl → runtime capture per operation |
| Encrypted body | J5 hook encoder input → plaintext before encryption |

### J9. Phase Mapping

| api-recon | Parameter Recon |
|---|---|
| Phase 1 Static | J1 anchor expansion |
| Phase 2 A2 Interceptor | Global injected fields (`tenantId`, `sign`) |
| Phase 3 Runtime | J6 trigger matrix + `param_samples.json` |
| Phase 4 Permission Tree | Unlocks module forms and full field sets |
| Phase 5 Merge | `params_merged.json` + confidence levels |

### J10. Troubleshooting

| Symptom | Handling |
|---|---|
| Static field never seen at runtime | Mark "pending"; restore permissions / open advanced filters / toggle selects |
| Multiple body shapes on same path | Normal — split entries by `action` |
| Fake stub responses | Inspect **outbound request** body/headers |
| 400 reports nested field | Check wrapper keys (`data`, `bizData`, `variables`) |
| GraphQL shows operation name only | Expand `variables` JSON; grep `$var: Type` statically |
