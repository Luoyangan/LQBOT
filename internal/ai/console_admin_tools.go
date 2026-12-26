package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
)

// 通用后台接口桥：把管理后台的读 / 写接口直接暴露给助手，
// 用于覆盖数量庞大、迭代频繁的业务接口，避免逐个维护工具导致能力缺失。
// 写入仍然走确认卡片，并由管理员选择审批模式。
const (
	toolConsoleAPIRoutes = "admin_api_routes"
	toolConsoleAPIGet    = "admin_api_get"
	toolConsoleAPIWrite  = "admin_api_write"
)

// consoleAdminReady 是否已注入进程内调用能力。
func (s *Service) consoleAdminReady() bool {
	return s.toolDeps().AdminCall != nil
}

func consoleAPIRoutesTool() Tool {
	return Tool{Type: "function", Function: ToolSchema{
		Name: toolConsoleAPIRoutes,
		Description: "列出后台可调用的接口（方法 + 路径 + 用途）。当专用工具覆盖不到某个后台能力时，" +
			"先用本工具找到接口，再用 admin_api_get 查询或 admin_api_write 修改。",
		Parameters: map[string]any{"type": "object", "properties": map[string]any{}},
	}}
}

func consoleAPIGetTool() Tool {
	return Tool{Type: "function", Function: ToolSchema{
		Name: toolConsoleAPIGet,
		Description: "只读调用后台接口（GET），用于查询专用工具未覆盖的数据，如账号菜单、事件订阅、配置项、推送记录、Webhook 日志、" +
			"素材引用、数据表、统计等。path 取自 admin_api_routes 的 GET 项；路径参数请替换为真实 id。" +
			"返回 JSON 文本，API Key、Token、密码等敏感字段已自动脱敏为 ***，过长会截断。",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"path":  map[string]any{"type": "string", "description": "以 /admin/api/ 开头的路径，可含查询串"},
				"query": map[string]any{"type": "object", "description": "查询参数键值对，可空", "additionalProperties": map[string]any{"type": "string"}},
			},
			"required": []string{"path"},
		},
	}}
}

func consoleAPIWriteTool() Tool {
	return Tool{Type: "function", Function: ToolSchema{
		Name: toolConsoleAPIWrite,
		Description: "修改后台数据（POST/PUT/PATCH/DELETE）。适用于专用写工具未覆盖的能力，如账号、配置项、Webhook、开放 API Token、" +
			"推送草稿、数据表结构、素材信息、事件订阅等。调用后不会立即生效，会向管理员展示确认卡片。" +
			"通用写操作不提供自动回滚快照，调用前必须说明将修改什么、影响范围。",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"method": map[string]any{"type": "string", "enum": []string{"POST", "PUT", "PATCH", "DELETE"}, "description": "HTTP 方法"},
				"path":   map[string]any{"type": "string", "description": "以 /admin/api/ 开头的路径，路径参数替换为真实 id"},
				"body":   map[string]any{"type": "object", "description": "请求体 JSON，DELETE 可省略"},
			},
			"required": []string{"method", "path"},
		},
	}}
}

// consoleAPIRoutesText 返回接口目录（按资源分组，保持稳定顺序）。
func consoleAPIRoutesText() string {
	var b strings.Builder
	b.WriteString("后台接口目录（路径中的 {id}/{botID} 等需替换为真实值）：\n")
	for _, line := range consoleAPIRouteCatalog {
		b.WriteString(line)
		b.WriteString("\n")
	}
	b.WriteString("\n提示：GET 用 admin_api_get；其余方法用 admin_api_write。AI 助手自身的接口与登录/初始化/系统重启接口已禁用。")
	return b.String()
}

// consoleAPIRouteCatalog 常用接口清单（与 server.go 注册保持一致，按资源整理）。
var consoleAPIRouteCatalog = []string{
	"【总览】GET /admin/api/dashboard；GET /admin/api/stats；GET /admin/api/system；GET /admin/api/about；GET /admin/api/storage；GET /admin/api/update/check",
	"【账号】GET /admin/api/accounts；GET /admin/api/accounts/{id}；POST /admin/api/accounts；PUT /admin/api/accounts/{id}；DELETE /admin/api/accounts/{id}；PATCH /admin/api/accounts/{id}/enabled；POST /admin/api/account-qrcode（扫码接入）；GET /admin/api/account-qrcode/{task}（轮询扫码结果）",
	"【账号菜单与面板】GET /admin/api/accounts/{id}/menu；PUT /admin/api/accounts/{id}/menu；GET|POST /admin/api/accounts/{id}/panels；PUT|DELETE /admin/api/accounts/{id}/panels/{panelID}",
	"【规则】GET /admin/api/rules；GET /admin/api/rules/{id}；POST /admin/api/rules；PUT /admin/api/rules/{id}（需完整规则对象，更新规则请优先用 rule_save 传 id，不要用它传部分字段）；DELETE /admin/api/rules/{id}；PATCH /admin/api/rules/{id}/enabled；POST /admin/api/rules/test；POST /admin/api/rules/import；GET /admin/api/rules/export",
	"【规则合集】GET|POST /admin/api/rule-collections；PUT|DELETE /admin/api/rule-collections/{id}；PATCH /admin/api/rule-collections/{id}/enabled；PATCH /admin/api/rules/collection",
	"【规则版本】GET /admin/api/rules/{id}/versions；GET /admin/api/rules/{id}/versions/{version}；POST /admin/api/rules/{id}/versions/{version}/rollback",
	"【任务】GET|POST /admin/api/tasks；GET|PUT|DELETE /admin/api/tasks/{id}；POST /admin/api/tasks/{id}/run；GET /admin/api/tasks/{id}/runs",
	"【素材】GET /admin/api/media；POST /admin/api/media；GET /admin/api/media/{id}/refs；GET /admin/api/media/{id}/text；POST /admin/api/media/{id}；POST /admin/api/media/{id}/content；DELETE /admin/api/media/{id}；POST /admin/api/media/batch-delete；POST /admin/api/media/clean",
	"【推送】POST /admin/api/push/send；GET /admin/api/push/records；GET /admin/api/push/records/{id}；GET /admin/api/push/drafts；POST /admin/api/push/drafts；DELETE /admin/api/push/drafts/{id}；GET /admin/api/push/targets；GET /admin/api/push/passive",
	"【Webhook】GET|POST /admin/api/webhooks；GET|PUT|DELETE /admin/api/webhooks/{id}；PATCH /admin/api/webhooks/{id}/enabled；POST /admin/api/webhooks/{id}/test；GET|DELETE /admin/api/webhooks/{id}/logs",
	"【开放 API】GET /admin/api/extapi/tokens；POST /admin/api/extapi/tokens；PUT|DELETE /admin/api/extapi/tokens/{id}；POST /admin/api/extapi/tokens/{id}/rotate；POST /admin/api/extapi/tokens/{id}/toggle；GET|PUT /admin/api/extapi/switches",
	"【数据表】GET /admin/api/kv/tables；POST /admin/api/kv/tables；PUT|DELETE /admin/api/kv/tables/{id}；GET /admin/api/kv/tables/{id}/rows；POST /admin/api/kv/tables/{id}/rows；POST /admin/api/kv/tables/{id}/import；GET /admin/api/kv/tables/{id}/export；DELETE /admin/api/kv/rows/{id}",
	"【配置】GET /admin/api/config；PUT /admin/api/config/{group}/{key}；GET /admin/api/config/audit；GET /admin/api/management/settings；PUT /admin/api/management/settings；POST /admin/api/management/preview；POST /admin/api/management/copy",
	"【事件】GET /admin/api/events/catalog；GET /admin/api/events/logs；GET /admin/api/events/recent；GET /admin/api/events/subscriptions；PUT /admin/api/events/subscriptions/{id}",
	"【HTTP 变量】GET /admin/api/vars/catalog；GET /admin/api/vars/http；POST /admin/api/vars/http；PUT|DELETE /admin/api/vars/http/{id}；POST /admin/api/vars/http/test",
	"【用户与群】GET /admin/api/users；GET|PUT /admin/api/users/{id}；POST /admin/api/users/{id}/sync-info（读取平台用户信息，需好友关系）；DELETE /admin/api/users/{id}；POST /admin/api/users/batch；GET /admin/api/groups；GET|PUT /admin/api/groups/{id}；DELETE /admin/api/groups/{id}；GET /admin/api/groups/{id}/members；POST /admin/api/groups/{id}/sync-info；GET /admin/api/profiles/summary",
	"【频道】GET /admin/api/channels；GET /admin/api/channels/{id}；PUT /admin/api/channels/{id}；DELETE /admin/api/channels/{id}；POST /admin/api/channels/{id}/sync-info",
	"【聊天】GET /admin/api/chat/conversations；GET /admin/api/chat/messages；GET /admin/api/chat/attachment；POST /admin/api/chat/recall；POST /admin/api/chat/mute",
	"【平台操作（QQ 频道/群）】GET /admin/api/bot/{botID}/groups/{gid}/state；GET /admin/api/bot/{botID}/groups/{gid}/members；POST /admin/api/bot/{botID}/groups/{gid}/restrict；POST /admin/api/bot/{botID}/groups/{gid}/members/remove；POST /admin/api/bot/{botID}/groups/{gid}/blacklist；GET /admin/api/bot/{botID}/guilds；GET /admin/api/bot/{botID}/guilds/{gid}/channels；GET /admin/api/bot/{botID}/guilds/{gid}/roles；POST /admin/api/bot/{botID}/guilds/{gid}/announces；POST /admin/api/bot/{botID}/channels/{cid}/threads；PUT /admin/api/bot/{botID}/channels/{cid}/mic",
	"【AI 设置】GET|PUT /admin/api/ai/settings；POST /admin/api/ai/test；GET /admin/api/ai/usage；GET /admin/api/ai/usage/records；GET|DELETE /admin/api/ai/memory；GET|DELETE /admin/api/ai/memory/long",
	"【外观】GET|PUT /admin/api/appearance；GET /admin/api/appearance/background；GET /admin/api/overlay；GET /admin/api/buttons/bindings",
	"【通知】GET /admin/api/notices；POST /admin/api/notices/read；GET|PUT /admin/api/notify/email；POST /admin/api/notify/email/test",
	"【备份】GET /admin/api/backup/export；POST /admin/api/backup/import",
}

// runConsoleAPIGet 只读调用后台接口。
func (s *Service) runConsoleAPIGet(ctx context.Context, raw string) string {
	var in struct {
		Path  string            `json:"path"`
		Query map[string]string `json:"query"`
	}
	if err := decodeArgs(raw, &in); err != nil {
		return "查询失败：参数不是合法 JSON。"
	}
	p, err := consoleAdminPath(in.Path, in.Query)
	if err != nil {
		return "查询失败：" + err.Error()
	}
	call := s.toolDeps().AdminCall
	code, body, err := call(ctx, "GET", p, nil)
	if err != nil {
		return "调用后台接口失败：" + err.Error()
	}
	if code >= 400 {
		return fmt.Sprintf("后台接口返回 %d：%s", code, clip(strings.TrimSpace(string(body)), 1200))
	}
	return clipTool(fmt.Sprintf("GET %s → %d\n%s", p, code, maskSensitiveJSON(body)))
}

// sensitiveFieldNames 需要脱敏的字段名（小写，含子串匹配）。
var sensitiveFieldNames = []string{
	"api_key", "apikey", "token", "secret", "password", "passwd",
	"private_key", "tls_key", "cert_key", "access_key", "access_token",
	"refresh_token", "client_secret", "app_secret", "bot_secret",
	"master_key", "encrypt_key", "webhook_secret",
}

// maskSensitiveJSON 对接口返回的 JSON 递归脱敏：命中敏感字段名的值替换为 ***。
// 非 JSON 内容原样返回，保证工具结果始终可读。
func maskSensitiveJSON(body []byte) string {
	text := strings.TrimSpace(string(body))
	if text == "" {
		return ""
	}
	var v any
	if err := json.Unmarshal(body, &v); err != nil {
		return text
	}
	masked, err := json.Marshal(maskSensitiveValue(v))
	if err != nil {
		return text
	}
	return string(masked)
}

// maskSensitiveValue 递归遍历并脱敏。
func maskSensitiveValue(v any) any {
	switch t := v.(type) {
	case map[string]any:
		for k, val := range t {
			if isSensitiveField(k) {
				if s, ok := val.(string); ok && s == "" {
					delete(t, k)
					continue
				}
				t[k] = "***"
				continue
			}
			t[k] = maskSensitiveValue(val)
		}
		return t
	case []any:
		for i := range t {
			t[i] = maskSensitiveValue(t[i])
		}
		return t
	default:
		return v
	}
}

// isSensitiveField 判断字段名是否属于敏感字段。
func isSensitiveField(name string) bool {
	low := strings.ToLower(strings.TrimSpace(name))
	if low == "" {
		return false
	}
	for _, key := range sensitiveFieldNames {
		if strings.Contains(low, key) {
			return true
		}
	}
	return false
}

// consoleAdminPath 校验并拼装后台路径，禁止越权与自调用。
func consoleAdminPath(raw string, query map[string]string) (string, error) {
	p := strings.TrimSpace(raw)
	if p == "" {
		return "", fmt.Errorf("path 不能为空")
	}
	if i := strings.IndexByte(p, '?'); i >= 0 {
		p = p[:i]
	}
	if !strings.HasPrefix(p, "/admin/api/") {
		return "", fmt.Errorf("只允许 /admin/api/ 开头的路径")
	}
	for _, deny := range consoleAdminDenyPrefixes {
		if strings.HasPrefix(p, deny) {
			return "", fmt.Errorf("该接口不允许助手调用：%s", deny)
		}
	}
	// 二进制预览与整包导出不适合作为文本工具结果。
	if strings.HasSuffix(p, "/raw") || p == "/admin/api/backup/export" {
		return "", fmt.Errorf("二进制/整包下载接口不允许助手调用，请改用对应的 JSON 查询接口")
	}
	u := p
	vals := url.Values{}
	for k, v := range query {
		if strings.TrimSpace(k) == "" {
			continue
		}
		vals.Set(k, v)
	}
	if len(vals) > 0 {
		u += "?" + vals.Encode()
	}
	return u, nil
}

// consoleAdminDenyPrefixes 助手自身接口 / 登录 / 初始化 / 危险系统操作 / 流式与二进制下载。
var consoleAdminDenyPrefixes = []string{
	"/admin/api/ai/console/",
	"/admin/api/login",
	"/admin/api/logout",
	"/admin/api/password/",
	"/admin/api/setup/",
	"/admin/api/system/shutdown",
	"/admin/api/system/restart",
	"/admin/api/stream",
	"/admin/api/chat/stream",
}

// decodeAdminWrite 解析通用写操作参数。
func decodeAdminWrite(raw string) (method, path string, body []byte, err error) {
	var in struct {
		Method string          `json:"method"`
		Path   string          `json:"path"`
		Body   json.RawMessage `json:"body"`
	}
	if err := decodeArgs(raw, &in); err != nil {
		return "", "", nil, err
	}
	m := strings.ToUpper(strings.TrimSpace(in.Method))
	switch m {
	case "POST", "PUT", "PATCH", "DELETE":
	default:
		return "", "", nil, fmt.Errorf("method 只支持 POST/PUT/PATCH/DELETE")
	}
	p, e := consoleAdminPath(in.Path, nil)
	if e != nil {
		return "", "", nil, e
	}
	if len(in.Body) > 0 && string(in.Body) != "null" {
		body = in.Body
	}
	return m, p, body, nil
}
