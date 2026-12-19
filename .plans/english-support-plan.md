# English Support Plan for ARTEX

## Goal
Add English language support so English speakers can read and interact with the ARTEX project, currently Chinese-only.

## Current State
- **Frontend**: All UI strings hardcoded in Chinese (Next.js/React)
- **Backend**: Go server error messages in Chinese
- **No i18n framework** currently used
- **Default language**: Chinese

## Affected Areas

### 1. Frontend UI Strings (web/src)
Critical navigation and interface labels:
- Sidebar groups: "功能", "系统"
- Page titles: "仪表盘", "对话", "任务", "发现", "流量", "工具执行", "LLM 录制", "资产", "资产同步", "工作空间"
- System sections: "工具", "通知推送", "拦截规则", "资产拦截", "审批记录", "日志", "系统配置"
- Authentication: "修改密码", "退出登录", "当前密码", "新密码", "确认新密码"
- Agent editor: Various toast messages, tab labels, configuration strings
- Trigger configuration: "定时", "发现 finding", "目标达成", "任务超时", "工具调用", "任务创建"
- Change password dialog strings

### 2. Go Server Error Messages (server/)
User-facing error strings returned via API:
- "请求正文过大", "企业名称已存在", "pattern 不能为空", "exact_ip 不是有效 IP 地址", etc.
- Database errors: "database unavailable"
- Validation: "name required", "invalid id", etc.
- Company/asset related: "已存在", "不存在", "无效"

### 3. Documentation (sidequestion/)
- Some Chinese strings in markdown files (sidequestion/CONTEXT_BUDGET.md, sidequestion/README.md)
- These are reference docs, lower priority for UI translation

## Plan

### Phase 1: Frontend Internationalization
Create a simple i18n system using JSON language files and a context provider.

**Steps:**
1. Create `web/public/locales/{en,zh}/strings.json` with all UI translations
2. Create a `LocalesProvider` component that detects user language preference
3. Update all frontend components to use the translation function
4. Add language selector in the UI (header or settings)
5. Set Chinese as default, with user preference persisted

**Language file structure** (example `public/locales/en/strings.json`):
```json
{
  "sidebar": {
    "features": "Features",
    "system": "System"
  },
  "pages": {
    "dashboard": "Dashboard",
    "chat": "Chat",
    "tasks": "Tasks",
    "findings": "Findings",
    "traffic": "Traffic",
    "commands": "Command Execution",
    "llm_records": "LLM Records",
    "assets": "Assets",
    "sync": "Asset Sync",
    "workspace": "Workspace"
  },
  "auth": {
    "change_password": "Change Password",
    "logout": "Logout"
  },
  ...
}
```

### Phase 2: Go Server Error Messages
Localize user-facing error strings.

**Steps:**
1. Create `server/locales/{en,zh}/errors.json` 
2. Create a helper function `ErrMsg(key, lang string) string` 
3. Update `writeErr` calls to use localized messages
4. Pass language preference from frontend (via API headers or query param)

### Phase 3: Language Preference & Persistence
- Store user language choice in localStorage or a cookie
- Detect browser language on first visit
- Provide language selector in user menu/settings

### Phase 4: Documentation (Lower Priority)
- Consider translating sidequestion docs if needed

## Risks & Considerations
1. **Complexity**: Many strings across multiple files - need systematic approach
2. **Consistency**: Ensure all UI strings are translated, not missed
3. **Go backend**: Error messages are mixed with logic - need careful refactoring
4. **URL routing**: Some paths contain Chinese, but these are functional, not UI strings
5. **User workflow**: Language switching should not break ongoing sessions

## Validation
- All navigation labels have English equivalents
- Error messages display in English when en locale selected
- Language preference persists across sessions
- No UI breakage when switching languages

## Next Steps
1. Create the plan file (done)
2. Implement Phase 1: Frontend i18n framework and JSON language files
3. Implement Phase 2: Go server localization
4. Implement Phase 3: Language preference UI and persistence
5. Test language switching across the application
