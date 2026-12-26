package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"lqbot/internal/accounts"
	"lqbot/internal/chatlog"
	"lqbot/internal/egress"
	"lqbot/internal/event"
	"lqbot/internal/model"
	"lqbot/internal/rich"
	"lqbot/internal/scheduler"
)

// 能力工具名（与 tools.go 中的联网工具统一排序，保证每轮工具列表前缀一致）。
const (
	toolSendMedia    = "send_media"
	toolCanvasRender = "canvas_render"
	toolGroupManage  = "group_manage"
	toolGroupQuery   = "group_query"
	toolQueryDB      = "query_database"
	toolHTTPRequest  = "http_request"
	toolScheduleTask = "schedule_task"
	toolExtraMaxChar = 2000 // 能力工具单次结果预算
	toolAttachMax    = 4    // 单条回复最多合并的媒体标记数
	toolSeparateMax  = 3    // 最多单独成条发送的媒体数（避免超过被动回复配额）
	aiButtonPrefix   = "ai:"
	httpToolTimeout  = 15 * time.Second
	httpMaxBodyBytes = 512 << 10
)

// MediaItem 素材库检索结果（清单注入与工具共用）。
type MediaItem struct {
	ID   uint64
	Name string
	Kind string
	Ref  string // 平台素材引用（qqbot-media://…）；本地素材为空
}

// CanvasBrief 画布模板摘要（AI 工具列清单用）。
type CanvasBrief struct {
	ID     uint64
	Name   string
	Width  int
	Height int
}

// capabilityTools 按固定顺序返回当前可用的能力工具声明。
// 依赖缺失的工具不下发，避免浪费每轮固定的 schema Token。
func (s *Service) capabilityTools(st Settings) []Tool {
	d := s.toolDeps()
	out := make([]Tool, 0, 7)
	out = append(out, sendMediaTool())
	// 生图结果先落素材库，再由 send_media 发送，避免正文里假装图片已发送。
	if img := s.imageSettings(); img.Enabled && d.MediaSave != nil {
		out = append(out, imageGenerateTool())
	}
	// 画布模板：渲染结果写入素材库后随回复发出，与 reply_canvas 动作共用同一套模板。
	if d.CanvasRender != nil {
		out = append(out, canvasRenderTool())
	}
	if d.GroupAdmin != nil && d.GroupManager != nil {
		out = append(out, groupManageTool())
	}
	if d.GroupManager != nil || d.GroupInfo != nil {
		out = append(out, groupQueryTool())
	}
	if d.KV != nil {
		out = append(out, queryDatabaseTool())
	}
	out = append(out, httpRequestTool())
	if d.ReloadTask != nil {
		out = append(out, scheduleTaskTool(st))
	}
	if st.MemoryTools {
		out = append(out, memoryTool())
	}
	return out
}

func sendMediaTool() Tool {
	return Tool{Type: "function", Function: ToolSchema{
		Name: toolSendMedia,
		Description: "把图片/语音/视频/文件发送给用户。" +
			"source 可填素材库 id（见【可用素材】清单）、素材库文件名、media://<id>、qqbot-media:// 平台图片或 http(s) 链接。" +
			"默认与本次文字回复合并为一条消息；separate=true 时该媒体单独成条发送（图片/文件各自一条）。" +
			"用户指定「平台素材 / 平台图片」时必须用清单里的 qqbot-media 链接，不能改用素材库 id；" +
			"用户说「换一张 / 换个」时必须改用另一个素材，不要重复发送同一条。用户没要求发送媒体时不要调用。" +
			"严禁在正文里用「[图片]」「[语音]」等占位文字假装发送；要发图必须调用本工具并传入素材地址。",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"kind":     map[string]any{"type": "string", "enum": []string{"image", "voice", "video", "file"}, "description": "媒体类型"},
				"source":   map[string]any{"type": "string", "description": "素材库 id、素材库文件名、media://id、qqbot-media:// 平台图片链接或 http(s) 链接"},
				"name":     map[string]any{"type": "string", "description": "可选：展示名称，仅用于说明"},
				"separate": map[string]any{"type": "boolean", "description": "true=该媒体单独作为一条消息发送；默认 false=随本次回复合并发送"},
			},
			"required": []string{"kind", "source"},
		},
	}}
}

// canvasRenderTool 画布模板渲染工具：template 留空时返回可用模板清单。
func canvasRenderTool() Tool {
	return Tool{Type: "function", Function: ToolSchema{
		Name: toolCanvasRender,
		Description: "用后台「画布模板」生成一张图片（签到卡、等级卡、数据卡等），生成结果会随本次回复发出。" +
			"不确定有哪些模板时先把 template 留空，工具会返回可用模板清单（含 ID、名称、尺寸）。" +
			"params 填模板里的变量键值（键名不带花括号），例如 {\"nickname\":\"小明\",\"score\":\"88\"}；" +
			"模板里没定义变量时可不填。禁止在正文里用「[图片]」占位假装已生成，必须调用本工具。",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"template": map[string]any{"type": "string", "description": "模板 ID 或名称；留空则返回可用模板清单"},
				"params": map[string]any{
					"type":                 "object",
					"description":          "模板变量键值对（键名不带花括号），值会替换模板中的 {key}",
					"additionalProperties": map[string]any{"type": "string"},
				},
				"caption": map[string]any{"type": "string", "description": "可选：随图片一起发送的说明文字，可由你直接写进回复正文，不要重复图片标记"},
			},
		},
	}}
}

func groupManageTool() Tool {
	return Tool{Type: "function", Function: ToolSchema{
		Name: toolGroupManage,
		Description: "执行群管理操作：撤回消息、禁言、解除禁言、踢人、发布公告。" +
			"撤回你自己 2 分钟内发出的消息无需管理员权限；撤回他人消息、禁言、踢人、公告需要触发者是群主或管理员。" +
			"参数不符合权限要求时工具会返回明确原因。",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"action":   map[string]any{"type": "string", "enum": []string{"recall", "mute", "unmute", "kick", "announce"}},
				"target":   map[string]any{"type": "string", "description": "action=recall 的撤回目标：消息 id（历史消息前 [消息ID:xxx] 标注的就是）；quote/引用=本条引用的消息；@昵称或昵称=该成员本群最近一条；一段文字=本群最近包含该关键词的消息；last/留空=你最近一次回复；all=2 分钟内你发的全部。不确定时留空，服务端会按用户原话判断（引用/我发的/成员昵称/关键词），不要回答获取不到消息 id"},
				"duration": map[string]any{"type": "integer", "description": "禁言秒数，1-2592000；action=mute 时必填"},
				"content":  map[string]any{"type": "string", "description": "公告正文；action=announce 时必填"},
			},
			"required": []string{"action"},
		},
	}}
}

func groupQueryTool() Tool {
	return Tool{Type: "function", Function: ToolSchema{
		Name:        toolGroupQuery,
		Description: "查询群信息与平台资料：机器人状态（含管理员权限）、群公告、成员资料、成员列表、用户头像链接（avatar）、主动同步平台资料到本地档案（refresh）。除 refresh 外均只读。",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"action": map[string]any{"type": "string", "enum": []string{"state", "info", "announce", "member", "members", "avatar", "refresh"}},
				"target": map[string]any{"type": "string", "description": "action=member/avatar/refresh 时的成员 openid；avatar 留空取当前提问者，refresh 留空刷新群资料"},
				"cursor": map[string]any{"type": "string", "description": "action=members/announce 时的翻页游标，留空取第一页"},
			},
			"required": []string{"action"},
		},
	}}
}

func queryDatabaseTool() Tool {
	return Tool{Type: "function", Function: ToolSchema{
		Name: toolQueryDB,
		Description: "只读查询后台「自定义数据表」中的记录。仅在用户询问数据表内容、名单、库存等业务数据时调用，" +
			"不知道表名时先不带 table 调用以列出全部表名。",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"table":   map[string]any{"type": "string", "description": "表名；留空则返回全部表名"},
				"keyword": map[string]any{"type": "string", "description": "key 模糊匹配关键词"},
				"limit":   map[string]any{"type": "integer", "description": "返回条数，默认 5，最大 20"},
			},
		},
	}}
}

func httpRequestTool() Tool {
	return Tool{Type: "function", Function: ToolSchema{
		Name: toolHTTPRequest,
		Description: "发起一次 HTTP 请求获取接口数据（返回文本/JSON）。仅当用户需要查询外部接口或搜索结果不足以回答时调用，" +
			"不要用于抓取普通网页正文（那是 fetch_url）。",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"url":    map[string]any{"type": "string", "description": "http/https 地址"},
				"method": map[string]any{"type": "string", "enum": []string{"GET", "POST"}, "description": "默认 GET"},
				"body":   map[string]any{"type": "string", "description": "POST 请求体（JSON 或表单文本）"},
			},
			"required": []string{"url"},
		},
	}}
}

func scheduleTaskTool(st Settings) Tool {
	return Tool{Type: "function", Function: ToolSchema{
		Name: toolScheduleTask,
		Description: "管理当前会话的定时任务（持久化，可在后台「定时任务」页查看/编辑/启停）。" +
			"用户要求「几分钟后提醒 / 每天几点发送 / 定时推送」时用 action=create；" +
			"用户询问已有定时任务时用 list；要求取消或暂停/恢复时用 cancel / toggle。不要用于普通回复。",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"action":  map[string]any{"type": "string", "enum": []string{"create", "list", "cancel", "toggle"}, "description": "操作类型，默认 create"},
				"content": map[string]any{"type": "string", "description": "action=create：到点发送的正文，支持富文本组件（含 [color:] 彩色文字）"},
				"delay_minutes": map[string]any{
					"type": "integer", "description": "一次性提醒的延迟分钟数（1-1440），与 cron 二选一",
				},
				"cron": map[string]any{
					"type": "string", "description": "周期任务的 5 段 cron（分 时 日 月 周），如每天 9 点：0 9 * * *；与 delay_minutes 二选一",
				},
				"name":    map[string]any{"type": "string", "description": "任务名称，可选"},
				"task_id": map[string]any{"type": "integer", "description": "action=cancel/toggle 时的任务 id（list 返回）"},
			},
			"required": []string{"action"},
		},
	}}
}

// runCapabilityTool 执行能力工具；失败时把原因作为工具结果返回，不中断对话。
func (s *Service) runCapabilityTool(ctx context.Context, call ToolCall, env *ToolEnv, attachments, separate *[]string) (string, bool) {
	if env == nil {
		return "该工具在当前场景不可用。", true
	}
	name := strings.TrimSpace(call.Function.Name)
	args := strings.TrimSpace(call.Function.Arguments)
	switch name {
	case toolImageGenerate:
		var in struct {
			Prompt    string `json:"prompt"`
			Size      string `json:"size"`
			Reference string `json:"reference"`
		}
		if err := decodeArgs(args, &in); err != nil {
			return "生成失败：参数不是合法 JSON。", true
		}
		reference := strings.TrimSpace(in.Reference)
		if reference == "" && env != nil && len(env.Images) > 0 {
			reference = env.Images[0]
		}
		ref, err := s.generateImageToMedia(ctx, in.Prompt, in.Size, reference)
		if err != nil {
			return "生成失败：" + err.Error(), true
		}
		// 复用 send_media 的发送链路：把生成图随本次回复发出去。
		return s.runCapabilityTool(ctx, ToolCall{Type: "function", Function: ToolFunction{
			Name: toolSendMedia, Arguments: fmt.Sprintf(`{"kind":"image","source":%q}`, ref),
		}}, env, attachments, separate)
	case toolCanvasRender:
		return s.runCanvasRender(ctx, args, attachments), true
	case toolSendMedia:
		var in struct {
			Kind     string `json:"kind"`
			Source   string `json:"source"`
			Name     string `json:"name"`
			Separate bool   `json:"separate"`
		}
		if err := decodeArgs(args, &in); err != nil {
			return "发送失败：参数不是合法 JSON。", true
		}
		resolved, err := s.resolveMediaSource(env, in.Kind, in.Source)
		if err != nil {
			return "发送失败：" + err.Error(), true
		}
		marker, err := s.mediaMarkerFor(env, in.Kind, resolved)
		if err != nil {
			return "发送失败：" + err.Error(), true
		}
		label := strings.TrimSpace(in.Name)
		if label == "" {
			label = marker
		}
		if in.Separate {
			// 单独成条：图片 / 文件各自作为一条消息发送，不并入主回复。
			if separate == nil {
				return "发送失败：当前场景不支持单独发送媒体。", true
			}
			if len(*separate) >= toolSeparateMax {
				return fmt.Sprintf("本次最多单独发送 %d 个媒体，该媒体未发送。", toolSeparateMax), true
			}
			*separate = append(*separate, marker)
			s.markMediaSent(env, resolved)
			return "将作为单独消息发送：" + label + "（不要再重复输出媒体标记）。", true
		}
		if attachments == nil {
			return "发送失败：当前场景不支持媒体附件。", true
		}
		if len(*attachments) >= toolAttachMax {
			return "本次回复附件已达上限（4 个），该媒体未加入。", true
		}
		*attachments = append(*attachments, marker)
		s.markMediaSent(env, resolved)
		return "已加入本次回复的附件：" + label + "（会随回复一起发出，不要再重复输出媒体标记）。", true
	case toolGroupManage:
		return s.runGroupManage(ctx, env, args), true
	case toolGroupQuery:
		return s.runGroupQuery(ctx, env, args), true
	case toolQueryDB:
		return s.runQueryDatabase(env, args), true
	case toolHTTPRequest:
		return s.runHTTP(ctx, args), true
	case toolScheduleTask:
		return s.runScheduleTask(ctx, env, args), true
	case toolMemoryManage:
		return s.runMemoryManage(env, args), true
	}
	return "", false
}

// runCanvasRender 渲染画布模板并加入本次回复附件；模板留空时返回可用清单。
func (s *Service) runCanvasRender(ctx context.Context, raw string, attachments *[]string) string {
	var in struct {
		Template string         `json:"template"`
		Params   map[string]any `json:"params"`
		Caption  string         `json:"caption"`
	}
	if err := decodeArgs(raw, &in); err != nil {
		return "生成失败：参数不是合法 JSON。"
	}
	d := s.toolDeps()
	if d.CanvasRender == nil {
		return "生成失败：当前未接入画布模板能力。"
	}
	refName := strings.TrimSpace(in.Template)
	if refName == "" {
		if d.CanvasList == nil {
			return "当前无法读取画布模板清单，请填写模板 ID 或名称后重试。"
		}
		items, err := d.CanvasList()
		if err != nil {
			return "读取画布模板失败：" + err.Error()
		}
		if len(items) == 0 {
			return "后台还没有可用的画布模板，请先在「画布模板」页创建并启用模板。"
		}
		var sb strings.Builder
		sb.WriteString("可用画布模板（template 填 ID 或名称）：\n")
		for i, it := range items {
			if i >= 20 {
				break
			}
			fmt.Fprintf(&sb, "#%d %s（%d×%d）\n", it.ID, it.Name, it.Width, it.Height)
		}
		return clipTool(strings.TrimRight(sb.String(), "\n"))
	}
	if attachments == nil {
		return "生成失败：当前场景不支持图片附件。"
	}
	if len(*attachments) >= toolAttachMax {
		return fmt.Sprintf("本次回复附件已达上限（%d 个），该画布图片未加入。", toolAttachMax)
	}
	ref, tplName, err := d.CanvasRender(ctx, refName, canvasBindings(in.Params))
	if err != nil {
		return "生成失败：" + err.Error()
	}
	if ref == "" {
		return "生成失败：渲染结果为空。"
	}
	*attachments = append(*attachments, "[img:"+ref+"]")
	hint := ""
	if c := strings.TrimSpace(in.Caption); c != "" {
		hint = "；附带文字可直接写进回复正文：" + clipRunes(c, 120)
	}
	return fmt.Sprintf("已生成画布图片「%s」并加入本次回复附件%s（不要再输出图片标记）。", tplName, hint)
}

// canvasBindings 归一化模板变量：键去掉 { }，值转字符串并限制长度 / 数量。
func canvasBindings(raw map[string]any) map[string]string {
	out := make(map[string]string, len(raw))
	for k, v := range raw {
		if len(out) >= 20 {
			break
		}
		key := strings.Trim(strings.TrimSpace(k), "{}")
		if key == "" {
			continue
		}
		var val string
		switch x := v.(type) {
		case string:
			val = x
		case float64:
			val = strconv.FormatFloat(x, 'f', -1, 64)
		case bool:
			val = strconv.FormatBool(x)
		case nil:
			continue
		default:
			b, err := json.Marshal(x)
			if err != nil {
				continue
			}
			val = string(b)
		}
		val = strings.TrimSpace(val)
		if val == "" {
			continue
		}
		if r := []rune(val); len(r) > 1000 {
			val = string(r[:1000])
		}
		out[key] = val
	}
	return out
}

// platformRefIndex 在任意文本里定位平台素材引用（qqbot-media://）的起始位置，未命中返回 -1。
func platformRefIndex(v string) int {
	return strings.Index(strings.ToLower(v), platformRefPrefix)
}

// sanitizePlatformRef 从模型给的 source 中提取干净的平台素材链接：
// 模型常把清单里的「文件名」「（已发过）」等说明一起抄进来，拼在 token 后面会导致
// 平台判定链接被篡改（40035010）或图片无法转存，客户端只剩「[图片]」占位文字。
func sanitizePlatformRef(v string) string {
	i := platformRefIndex(v)
	if i < 0 {
		return ""
	}
	rest := v[i+len(platformRefPrefix):]
	var sb strings.Builder
	sb.WriteString(platformRefPrefix)
	for _, r := range rest {
		// token 只用 URL 安全字符；出现中文、空格、括号、冒号等说明字符即视为结束
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' ||
			r == '-' || r == '_' || r == '.' || r == '~' || r == '%' || r == '/' || r == '+' || r == '=' {
			sb.WriteRune(r)
			continue
		}
		break
	}
	out := sb.String()
	if len(out) <= len(platformRefPrefix) {
		return ""
	}
	return out
}

const platformRefPrefix = "qqbot-media://"

// mediaMarkerFor 生成媒体标记。平台素材（qqbot-media://）只能按官方要求在 Markdown 中
// 引用，发送时由平台自动转存；preview_url 短时效且不允许持久化，不能拿来下载转发。
// 这里先校验引用确实存在：模型自己拼接 / 抄错的链接会导致客户端只显示「[图片]」占位。
func (s *Service) mediaMarkerFor(env *ToolEnv, kind, source string) (string, error) {
	if ref := sanitizePlatformRef(source); ref != "" {
		if !strings.EqualFold(strings.TrimSpace(kind), "image") {
			return "", fmt.Errorf("平台素材只能作为图片发送")
		}
		if !s.platformRefExists(env, ref) {
			return "", fmt.Errorf("平台素材链接无效或不属于本机器人，请从【可用平台图片】清单里选择，不要自己拼接或猜测链接")
		}
		return "[img:" + ref + "]", nil
	}
	return mediaMarker(kind, source)
}

// platformRefExists 校验平台图片引用是否在机器人当前有效图片清单内（最多 100 张）。
// 平台素材依赖未注入时不做校验（单元测试等场景）。
func (s *Service) platformRefExists(env *ToolEnv, ref string) bool {
	d := s.toolDeps()
	if env == nil || ref == "" || d.PlatformImages == nil {
		return true
	}
	items, err := d.PlatformImages(context.Background(), env.BotID, 100)
	if err != nil {
		return true
	}
	for _, it := range items {
		if strings.EqualFold(sanitizePlatformRef(it.Ref), ref) {
			return true
		}
	}
	return false
}

// mediaMarker 把素材来源转成富文本标记；数字 id 归一为 media://<id>。
func mediaMarker(kind, source string) (string, error) {
	kind = strings.ToLower(strings.TrimSpace(kind))
	switch kind {
	case "image", "voice", "video", "file":
	default:
		return "", fmt.Errorf("不支持的媒体类型 %q（只能是 image / voice / video / file）", kind)
	}
	src := strings.TrimSpace(source)
	if src == "" {
		return "", fmt.Errorf("缺少素材 id 或地址")
	}
	low := strings.ToLower(src)
	if platformRefIndex(low) >= 0 {
		if kind != "image" {
			return "", fmt.Errorf("平台素材只能作为图片发送")
		}
		ref := sanitizePlatformRef(src)
		if ref == "" {
			return "", fmt.Errorf("平台素材链接不完整，请重新从【可用平台图片】清单里复制完整链接")
		}
		return "[img:" + ref + "]", nil
	}
	if isDigits(src) {
		src = "media://" + src
	}
	if !strings.HasPrefix(strings.ToLower(src), "media://") {
		if _, ok := event.CleanURL(src); !ok {
			return "", fmt.Errorf("素材地址必须是 http(s) 链接、素材库 id 或文件名")
		}
	}
	tag := kind
	if kind == "image" {
		tag = "img"
	}
	return "[" + tag + ":" + src + "]", nil
}

// resolveMediaSource 把模型给的 source 归一为可直接发送的引用：
// 数字 id / media:// / http(s) / qqbot-media:// 原样保留，其余按素材库文件名或平台素材名检索。
func (s *Service) resolveMediaSource(env *ToolEnv, kind, source string) (string, error) {
	if env == nil {
		return "", fmt.Errorf("当前场景不可用")
	}
	src := strings.TrimSpace(source)
	if src == "" {
		return "", fmt.Errorf("缺少素材 id、文件名或地址")
	}
	kind = strings.ToLower(strings.TrimSpace(kind))
	low := strings.ToLower(src)
	// 模型可能整行照抄清单（如「猫.png → qqbot-media://…」「12:image:猫.png」），先做归一。
	if platformRefIndex(low) >= 0 {
		if kind != "image" {
			return "", fmt.Errorf("平台素材只能作为图片发送")
		}
		if ref := sanitizePlatformRef(src); ref != "" {
			return ref, nil
		}
	}
	if i := strings.IndexByte(src, ':'); i > 0 && isDigits(strings.TrimSpace(src[:i])) {
		return strings.TrimSpace(src[:i]), nil
	}
	switch {
	case isDigits(src), strings.HasPrefix(low, "media://"),
		strings.HasPrefix(low, "http://"), strings.HasPrefix(low, "https://"):
		return src, nil
	}
	d := s.toolDeps()
	// 本地素材库：按文件名 / 标签模糊检索，优先完全同名
	if d.Media != nil {
		if items, err := d.Media(kind, src, 5); err == nil && len(items) > 0 {
			for _, it := range items {
				if strings.EqualFold(strings.TrimSpace(it.Name), src) {
					return mediaItemRef(it), nil
				}
			}
			return mediaItemRef(items[0]), nil
		}
	}
	// 平台图片素材：按 image_id 或文件名匹配
	if kind == "image" && d.PlatformImages != nil {
		if items, err := d.PlatformImages(context.Background(), env.BotID, 100); err == nil {
			for _, it := range items {
				ref := strings.TrimSpace(it.Ref)
				if strings.EqualFold(ref, src) ||
					strings.EqualFold(strings.TrimSpace(it.Name), src) ||
					(src != "" && strings.HasSuffix(strings.ToLower(ref), strings.ToLower(src))) {
					return it.Ref, nil
				}
			}
		}
	}
	return "", fmt.Errorf("素材库里没有找到「%s」：请使用清单里的素材 id、文件名或链接", src)
}

// mediaItemRef 把检索结果转成出站引用。
func mediaItemRef(it MediaItem) string {
	if ref := strings.TrimSpace(it.Ref); ref != "" {
		return ref
	}
	return "media://" + strconv.FormatUint(it.ID, 10)
}

// mediaConvKey 会话键（与聊天历史的会话维度一致）。
func mediaConvKey(botID, scene, peerID string) string {
	return botID + "\x00" + scene + "\x00" + peerID
}

// markMediaSent 记录本会话刚发送的素材（最多 8 条），供清单标注「已发过」。
func (s *Service) markMediaSent(env *ToolEnv, ref string) {
	ref = strings.TrimSpace(ref)
	if env == nil || ref == "" {
		return
	}
	key := mediaConvKey(env.BotID, env.Scene, env.PeerID)
	s.sentMu.Lock()
	defer s.sentMu.Unlock()
	if s.sentMedia == nil {
		s.sentMedia = make(map[string][]string)
	}
	prev := s.sentMedia[key]
	out := make([]string, 0, len(prev)+1)
	out = append(out, ref)
	for _, v := range prev {
		if v == ref {
			continue
		}
		out = append(out, v)
	}
	if len(out) > 8 {
		out = out[:8]
	}
	s.sentMedia[key] = out
}

// recentMediaRefs 返回本会话最近发送过的素材引用集合。
func (s *Service) recentMediaRefs(botID, scene, peerID string) map[string]bool {
	s.sentMu.Lock()
	defer s.sentMu.Unlock()
	list := s.sentMedia[mediaConvKey(botID, scene, peerID)]
	if len(list) == 0 {
		return nil
	}
	out := make(map[string]bool, len(list))
	for _, v := range list {
		out[v] = true
	}
	return out
}

func isDigits(v string) bool {
	if v == "" {
		return false
	}
	for _, r := range v {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// runGroupManage 群管理写操作：
//   - 撤回：机器人自己 2 分钟内发出的消息无需管理员，其余消息需要管理员/群主；
//   - 禁言 / 解除 / 踢人 / 公告：必须管理员/群主。
//
// 身份优先取事件里的群角色，其次查成员接口，最后回落到后台授权名单。
func (s *Service) runGroupManage(ctx context.Context, env *ToolEnv, raw string) string {
	var in struct {
		Action   string `json:"action"`
		Target   string `json:"target"`
		Duration int    `json:"duration"`
		Content  string `json:"content"`
	}
	if err := decodeArgs(raw, &in); err != nil {
		return "操作失败：参数不是合法 JSON。"
	}
	st, err := s.Settings()
	if err != nil {
		return "操作失败：配置读取异常。"
	}
	if !st.AdminTools {
		return "操作未执行：后台「允许群管理写操作」开关未开启（「AI」页 → 群管理写操作）。"
	}
	if env.Scene != event.SceneGroup {
		return "操作未执行：仅群聊支持该操作。"
	}
	d := s.toolDeps()
	if d.GroupAdmin == nil {
		return "操作未执行：当前接入方式不支持群管理。"
	}
	if env.UserID == "" {
		return "操作未执行：事件没有携带操作者 openid，无法判断权限。"
	}
	action := strings.ToLower(strings.TrimSpace(in.Action))
	// 撤回自己的消息不要求管理员，先识别消息归属。
	var ownMsgIDs map[string]bool
	var recallTargets []string
	var recallDesc string
	if action == "recall" {
		var errMsg string
		recallTargets, ownMsgIDs, recallDesc, errMsg = s.resolveRecallTargets(env, in.Target)
		if errMsg != "" {
			return "操作未执行：" + errMsg
		}
	}
	verified, reason := s.verifyGroupAdmin(ctx, env, st)
	if action == "recall" {
		if !verified {
			for _, id := range recallTargets {
				if !ownMsgIDs[id] {
					return "操作未执行：撤回他人消息需要管理员或群主权限；" + reason
				}
			}
		}
	} else if !verified {
		return "操作未执行：该操作需要群主或管理员权限；" + reason
	}
	ga, err := d.GroupAdmin(env.BotID)
	if err != nil {
		return "操作未执行：当前接入方式不支持群管理。"
	}
	if action == "recall" {
		var (
			okCount int
			fails   []string
		)
		for _, id := range recallTargets {
			if err := ga.GroupOp(ctx, accounts.GroupOp{
				Op: accounts.GroupOpRecall, Scene: event.SceneGroup,
				GroupID: env.PeerID, MsgID: id,
			}); err != nil {
				fails = append(fails, id+": "+err.Error())
				continue
			}
			okCount++
		}
		s.log.Info("AI 执行群管理", "bot", env.BotID, "group", env.PeerID,
			"operator", env.UserID, "action", action, "recalled", okCount, "failed", len(fails))
		if len(fails) > 0 {
			if okCount == 0 {
				return "操作失败：撤回失败（" + strings.Join(fails, "；") + "）"
			}
			return fmt.Sprintf("操作部分执行：已撤回 %d 条，失败 %d 条（%s）。", okCount, len(fails), strings.Join(fails, "；"))
		}
		if okCount == 1 {
			if recallDesc != "" {
				return "操作已执行：已撤回 1 条消息（" + recallDesc + "）。"
			}
			return "操作已执行：recall。"
		}
		return fmt.Sprintf("操作已执行：已撤回 %d 条消息。", okCount)
	}
	op := accounts.GroupOp{Scene: event.SceneGroup, GroupID: env.PeerID}
	switch action {
	case "mute":
		op.Op = accounts.GroupOpMute
		op.UserID = strings.TrimSpace(in.Target)
		op.Duration = in.Duration
		if op.UserID == "" || op.Duration <= 0 {
			return "操作未执行：禁言需要目标 openid 与大于 0 的秒数。"
		}
		if op.Duration > 2592000 {
			op.Duration = 2592000
		}
	case "unmute":
		op.Op = accounts.GroupOpUnmute
		op.UserID = strings.TrimSpace(in.Target)
		if op.UserID == "" {
			return "操作未执行：解除禁言需要目标 openid。"
		}
	case "kick":
		op.Op = accounts.GroupOpKick
		op.UserID = strings.TrimSpace(in.Target)
		if op.UserID == "" {
			return "操作未执行：踢人需要目标 openid。"
		}
	case "announce":
		op.Op = accounts.GroupOpAnnounce
		op.Content = strings.TrimSpace(in.Content)
		if op.Content == "" {
			return "操作未执行：公告正文不能为空。"
		}
	default:
		return "操作未执行：未知操作 " + in.Action + "。"
	}
	if err := ga.GroupOp(ctx, op); err != nil {
		return "操作失败：" + err.Error()
	}
	s.log.Info("AI 执行群管理", "bot", env.BotID, "group", env.PeerID,
		"operator", env.UserID, "action", in.Action, "target", op.UserID, "msg", op.MsgID)
	return "操作已执行：" + in.Action + "。"
}

// botRecallWindow 平台允许机器人撤回自己消息的时间窗口。
const botRecallWindow = 2 * time.Minute

// recentBotMsgIDs 返回机器人最近 2 分钟在本会话发出的消息 id 集合，
// 以及「最近一次回复」实际发出的全部消息 id（文字 / 多个富媒体可能拆成多条）。
// 用于「撤回自己消息」免管理员校验：只能在 2 分钟内、且只能撤回机器人自己的内容。
func (s *Service) recentBotMsgIDs(env *ToolEnv) (map[string]bool, []string) {
	ids := make(map[string]bool)
	if s.history == nil || env == nil {
		return ids, nil
	}
	rows, _, err := s.history.List(chatlog.Query{
		BotID: env.BotID, Scene: env.Scene, PeerID: env.PeerID, Direction: "out", Limit: 20,
	})
	if err != nil {
		return ids, nil
	}
	var latest []string // rows 按 id 倒序，第一条窗口内记录即最近一次回复
	for _, r := range rows {
		if time.Since(r.CreatedAt) > botRecallWindow {
			continue
		}
		batch := make([]string, 0, 4)
		seen := make(map[string]bool, 4)
		add := func(id string) {
			id = strings.TrimSpace(id)
			if id == "" || seen[id] {
				return
			}
			seen[id] = true
			ids[id] = true
			batch = append(batch, id)
		}
		for _, id := range strings.Split(r.MsgIDs, ",") {
			add(id)
		}
		add(r.MsgID)
		if latest == nil && len(batch) > 0 {
			latest = batch
		}
	}
	return ids, latest
}

// recallLatestTarget 判断模型给的 target 是否表示「撤回最近一次回复」。
func recallLatestTarget(v string) bool {
	v = strings.ToLower(strings.TrimSpace(v))
	switch v {
	case "", "last", "latest", "上一条", "刚才", "刚才那条", "刚刚", "最近一条", "最新", "这条", "本次回复":
		return true
	}
	return false
}

// recallAllTarget 判断是否要撤回 2 分钟内机器人发出的全部消息。
func recallAllTarget(v string) bool {
	v = strings.ToLower(strings.TrimSpace(v))
	switch v {
	case "all", "全部", "全部消息", "所有", "所有消息", "刚才发的全部", "这次发的全部":
		return true
	}
	return false
}

// isQuoteRecallTarget 判断是否要撤回「本条消息引用/回复的那条消息」。
func isQuoteRecallTarget(v string) bool {
	v = strings.ToLower(strings.TrimSpace(v))
	switch v {
	case "quote", "引用", "引用消息", "被引用", "被引用的消息", "引用的消息", "回复的消息", "这条回复":
		return true
	}
	return false
}

// isMessageID 判断字符串是否像平台消息 id（避免把昵称/关键词误当成 id）。
func isMessageID(v string) bool {
	if len(v) < 8 || len(v) > 128 {
		return false
	}
	for _, r := range v {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_':
		default:
			return false
		}
	}
	return true
}

// resolveRecallTargets 解析撤回目标，支持消息 id / last / all / quote / 昵称 / 内容关键词。
// 返回目标消息 id、机器人自己的消息 id 集合、可读描述与失败原因。
func (s *Service) resolveRecallTargets(env *ToolEnv, raw string) ([]string, map[string]bool, string, string) {
	own, latestOwn := s.recentBotMsgIDs(env)
	target := strings.TrimSpace(raw)
	switch {
	case recallLatestTarget(target):
		// 模型常把所有撤回都写成 last；优先按用户原话判断真实目标
		// （引用消息 / 某位成员 / 引号里的关键词），避免永远只撤回上一条。
		if id, desc, ok := s.recallIntent(env); ok {
			return []string{id}, own, desc, ""
		}
		if len(latestOwn) == 0 {
			return nil, own, "", "最近 2 分钟内没有找到机器人自己发出的消息可撤回。"
		}
		return latestOwn, own, "机器人最近一次回复", ""
	case recallAllTarget(target):
		ids := make([]string, 0, len(own))
		for id := range own {
			ids = append(ids, id)
		}
		if len(ids) == 0 {
			return nil, own, "", "最近 2 分钟内没有找到机器人自己发出的消息可撤回。"
		}
		return ids, own, "机器人最近 2 分钟内的全部消息", ""
	case isQuoteRecallTarget(target):
		if strings.TrimSpace(env.QuoteID) == "" {
			return nil, own, "", "当前消息没有引用其他消息，无法撤回引用对象。"
		}
		return []string{env.QuoteID}, own, "被引用的消息", ""
	case isMessageID(target):
		return []string{target}, own, "消息 " + target, ""
	}
	// 昵称 / 内容关键词：在本群最近聊天记录里定位
	if s.history == nil || env == nil {
		return nil, own, "", "无法检索聊天记录，请改用消息 id、last 或 quote。"
	}
	rows, _, err := s.history.List(chatlog.Query{
		BotID: env.BotID, Scene: env.Scene, PeerID: env.PeerID, Limit: 50,
	})
	if err != nil {
		return nil, own, "", "读取聊天记录失败，请改用消息 id、last 或 quote。"
	}
	name := strings.TrimPrefix(target, "@")
	for _, r := range rows {
		if r.Direction != chatlog.DirectionIn || strings.TrimSpace(r.MsgID) == strings.TrimSpace(env.MsgID) {
			continue
		}
		if !strings.Contains(strings.ToLower(r.UserName), strings.ToLower(name)) {
			continue
		}
		if id := recallIDOf(r.MsgID, r.MsgIDs); id != "" {
			return []string{id}, own, "成员 " + r.UserName + " 的消息", ""
		}
	}
	for _, r := range rows {
		if strings.TrimSpace(r.MsgID) == strings.TrimSpace(env.MsgID) {
			continue
		}
		if !strings.Contains(r.Content, target) {
			continue
		}
		if id := recallIDOf(r.MsgID, r.MsgIDs); id != "" {
			return []string{id}, own, "内容包含「" + clipRunes(target, 20) + "」的消息", ""
		}
	}
	return nil, own, "", "本群最近 50 条消息里没有找到「" + clipRunes(target, 20) +
		"」，请改用消息 id、成员昵称、内容关键词、last 或 quote。"
}

// recallIntent 从用户原话判断撤回目标：引用消息 → 某位成员的消息 → 引号里的关键词。
// 用于模型把 target 一律写成 last 时兜底，避免「撤回别人消息」退化成撤回自己上一条。
func (s *Service) recallIntent(env *ToolEnv) (string, string, bool) {
	if env == nil {
		return "", "", false
	}
	q := strings.TrimSpace(env.Query)
	if q == "" || (!strings.Contains(q, "撤回") && !strings.Contains(q, "删除")) {
		return "", "", false
	}
	if env.QuoteID != "" && (strings.Contains(q, "引用") || strings.Contains(q, "回复的") || strings.Contains(q, "被引用")) {
		return env.QuoteID, "被引用的消息", true
	}
	if s.history == nil {
		return "", "", false
	}
	rows, _, err := s.history.List(chatlog.Query{
		BotID: env.BotID, Scene: env.Scene, PeerID: env.PeerID, Limit: 50,
	})
	if err != nil {
		return "", "", false
	}
	// 「撤回我发的」：取提问者自己上一条消息（排除当前触发消息）
	if strings.Contains(q, "我") && strings.TrimSpace(env.UserID) != "" {
		for _, r := range rows {
			if r.Direction != chatlog.DirectionIn || !strings.EqualFold(strings.TrimSpace(r.UserID), strings.TrimSpace(env.UserID)) {
				continue
			}
			if strings.TrimSpace(r.MsgID) == strings.TrimSpace(env.MsgID) {
				continue
			}
			if id := recallIDOf(r.MsgID, r.MsgIDs); id != "" {
				return id, "你自己上一条消息", true
			}
		}
	}
	// 昵称：用户原话里出现了某位成员的昵称，撤回该成员最近一条消息
	name, msgID := "", ""
	for _, r := range rows {
		if r.Direction != chatlog.DirectionIn {
			continue
		}
		cand := strings.TrimSpace(r.UserName)
		if len([]rune(cand)) < 2 || !strings.Contains(q, cand) {
			continue
		}
		if len([]rune(cand)) <= len([]rune(name)) {
			continue
		}
		if id := recallIDOf(r.MsgID, r.MsgIDs); id != "" {
			name, msgID = cand, id
		}
	}
	if msgID != "" {
		return msgID, "成员 " + name + " 的消息", true
	}
	// 引号里的关键词：撤回包含该内容的消息
	if kw := quotedKeyword(q); kw != "" {
		for _, r := range rows {
			if strings.TrimSpace(r.MsgID) == strings.TrimSpace(env.MsgID) {
				continue
			}
			if !strings.Contains(r.Content, kw) {
				continue
			}
			if id := recallIDOf(r.MsgID, r.MsgIDs); id != "" {
				return id, "内容包含「" + clipRunes(kw, 20) + "」的消息", true
			}
		}
	}
	return "", "", false
}

// quotedKeyword 取用户原话里引号包裹的内容（「」/“”/""/”）。
func quotedKeyword(q string) string {
	pairs := [][2]string{{"「", "」"}, {"“", "”"}, {"\"", "\""}, {"'", "'"}}
	for _, p := range pairs {
		start := strings.Index(q, p[0])
		if start < 0 {
			continue
		}
		rest := q[start+len(p[0]):]
		end := strings.Index(rest, p[1])
		if end <= 0 {
			continue
		}
		if kw := strings.TrimSpace(rest[:end]); kw != "" {
			return kw
		}
	}
	return ""
}

// recallIDOf 取一条聊天记录对应的可撤回消息 id：优先 MsgID，其次消息 id 列表的最后一条。
func recallIDOf(msgID, msgIDs string) string {
	if id := strings.TrimSpace(msgID); id != "" {
		return id
	}
	parts := strings.Split(msgIDs, ",")
	for i := len(parts) - 1; i >= 0; i-- {
		if id := strings.TrimSpace(parts[i]); id != "" {
			return id
		}
	}
	return ""
}

// verifyGroupAdmin 判断触发者是否群主/管理员：
// 事件角色 → 后台授权名单 → 群成员接口，全部失败时给出可操作的原因说明。
func (s *Service) verifyGroupAdmin(ctx context.Context, env *ToolEnv, st Settings) (bool, string) {
	role := strings.TrimSpace(env.Role)
	if isAdminRole(role) {
		return true, ""
	}
	// 授权名单按 openid 匹配，忽略大小写（用户手填时常见大小写不一致）
	if containsAny(st.AdminUsers, env.UserID) {
		return true, ""
	}
	hint := "可在后台「群管理授权名单」加入你的 openid（" + env.UserID + "）后重试。"
	d := s.toolDeps()
	if d.GroupManager == nil {
		return false, "当前接入方式无法查询群角色。" + hint
	}
	mgr, err := d.GroupManager(env.BotID)
	if err != nil {
		return false, "当前接入方式无法查询群角色。" + hint
	}
	m, err := mgr.GroupMember(ctx, env.PeerID, env.UserID)
	if err != nil {
		if isAPIUnavailable(err) {
			return false, "平台未开放「获取群成员信息」接口（错误码 11253），无法自动识别群主/管理员。" + hint
		}
		return false, "群成员接口查询失败（" + clipRunes(err.Error(), 80) + "）。" + hint
	}
	if m == nil {
		return false, "群成员接口没有返回你的资料。" + hint
	}
	role = strings.TrimSpace(m.MemberRole)
	if isAdminRole(role) {
		return true, ""
	}
	if role == "" {
		return false, "群成员接口没有返回你的角色。" + hint
	}
	return false, "你在群内的角色是 " + role + "，不是群主或管理员。"
}

// isAdminRole 判断群角色是否管理员/群主：
// 平台返回 member / admin / owner，部分通道会返回数字（1 管理员 / 2 群主）或中文。
func isAdminRole(role string) bool {
	switch strings.ToLower(strings.TrimSpace(role)) {
	case "owner", "admin", "administrator", "creator", "群主", "管理员", "1", "2":
		return true
	}
	return false
}

// isAPIUnavailable 判断错误是否为平台未开放接口（11253）。
func isAPIUnavailable(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "11253") || strings.Contains(msg, "无接口访问权限")
}

// runGroupQuery 只读查询群信息，结果按预算截断。
func (s *Service) runGroupQuery(ctx context.Context, env *ToolEnv, raw string) string {
	var in struct {
		Action string `json:"action"`
		Target string `json:"target"`
		Cursor string `json:"cursor"`
	}
	if err := decodeArgs(raw, &in); err != nil {
		return "查询失败：参数不是合法 JSON。"
	}
	d := s.toolDeps()
	switch strings.ToLower(strings.TrimSpace(in.Action)) {
	case "state":
		if d.GroupManager == nil {
			return "查询失败：当前接入方式不支持群信息查询。"
		}
		mgr, err := d.GroupManager(env.BotID)
		if err != nil {
			return "查询失败：" + err.Error()
		}
		st, err := mgr.GroupBotState(ctx, env.PeerID)
		if err != nil {
			return "查询失败：" + err.Error()
		}
		perm := permissionSummary(st.AdminPermissions)
		return clipTool(fmt.Sprintf("机器人角色：%s；入群时间：%s；可主动推送：%v；收消息设置：%s%s",
			accounts.GroupMemberRoleText(st.MemberRole), st.JoinedAt, st.AllowProactiveMsg, st.RecvMsgSetting, perm))
	case "info":
		if d.GroupInfo == nil {
			return "查询失败：当前接入方式不支持群基本信息查询。"
		}
		gp, err := d.GroupInfo(env.BotID)
		if err != nil {
			return "查询失败：" + err.Error()
		}
		info, err := gp.GroupInfo(ctx, env.PeerID)
		if err != nil {
			return "查询失败：" + err.Error()
		}
		if info == nil {
			return "查询失败：没有返回群信息。"
		}
		owner := ""
		if info.OwnerOpenID != "" {
			owner = "；群主 openid：" + info.OwnerOpenID
		}
		return clipTool(fmt.Sprintf("群名：%s；成员数：%d；分类：%s%s", info.Name, info.MemberNum, info.ClassText, owner))
	case "announce":
		if d.GroupManager == nil {
			return "查询失败：当前接入方式不支持群公告查询。"
		}
		mgr, err := d.GroupManager(env.BotID)
		if err != nil {
			return "查询失败：" + err.Error()
		}
		page, err := mgr.GroupAnnounces(ctx, env.PeerID, strings.TrimSpace(in.Cursor), 0)
		if err != nil {
			return "查询失败：" + err.Error()
		}
		if page == nil || len(page.Announces) == 0 {
			return "该群暂无公告或入群须知。"
		}
		var sb strings.Builder
		for _, a := range page.Announces {
			kind := "公告"
			if a.Type == "instruction" {
				kind = "入群须知"
			}
			pinned := ""
			if a.Pinned {
				pinned = "（置顶）"
			}
			fmt.Fprintf(&sb, "[%s]%s %s 发布：%s\n", kind, pinned, a.PublishTime, a.Content)
			if sb.Len() > toolExtraMaxChar {
				break
			}
		}
		if strings.TrimSpace(page.NextCursor) != "" {
			sb.WriteString("下一页游标：" + page.NextCursor)
		}
		return clipTool(sb.String())
	case "member":
		if d.GroupManager == nil {
			return "查询失败：当前接入方式不支持成员查询。"
		}
		target := strings.TrimSpace(in.Target)
		if target == "" {
			return "查询失败：请提供成员 openid。"
		}
		mgr, err := d.GroupManager(env.BotID)
		if err != nil {
			return "查询失败：" + err.Error()
		}
		m, err := mgr.GroupMember(ctx, env.PeerID, target)
		if err != nil {
			return "查询失败：" + err.Error()
		}
		return clipTool(fmt.Sprintf("%s（%s）：角色 %s，机器人 %v，入群 %s",
			m.Username, m.MemberOpenID, accounts.GroupMemberRoleText(m.MemberRole), m.Bot, m.JoinedAt))
	case "members":
		if d.GroupManager == nil {
			return "查询失败：当前接入方式不支持成员列表。"
		}
		mgr, err := d.GroupManager(env.BotID)
		if err != nil {
			return "查询失败：" + err.Error()
		}
		page, err := mgr.ListGroupMembers(ctx, env.PeerID, strings.TrimSpace(in.Cursor))
		if err != nil {
			return "查询失败：" + err.Error()
		}
		var sb strings.Builder
		for _, m := range page.Members {
			fmt.Fprintf(&sb, "%s（%s）%s\n", m.Username, m.MemberOpenID, accounts.GroupMemberRoleText(m.MemberRole))
			if sb.Len() > toolExtraMaxChar {
				break
			}
		}
		if strings.TrimSpace(page.NextCursor) != "" {
			sb.WriteString("下一页游标：" + page.NextCursor)
		}
		return clipTool(sb.String())
	case "avatar":
		return s.runAvatarQuery(env, strings.TrimSpace(in.Target))
	case "refresh":
		return s.runProfileRefresh(ctx, env, strings.TrimSpace(in.Target))
	}
	return "查询失败：未知操作 " + in.Action + "。"
}

// permissionSummary 汇总机器人管理员权限（仅列出已授权项），无可展示内容时返回空串。
func permissionSummary(items []accounts.BotPermissionItem) string {
	if len(items) == 0 {
		return ""
	}
	granted := make([]string, 0, len(items))
	for _, it := range items {
		if it.GroupAuthorized {
			granted = append(granted, accounts.BotPermissionText(it.Permission))
		}
	}
	if len(granted) == 0 {
		return "；管理员权限：未获得群主授权"
	}
	return "；已授权管理员权限：" + strings.Join(granted, "、")
}

// runAvatarQuery 生成用户头像链接：https://q.qlogo.cn/qqapp/{AppID}/{openid}/640。
// target 留空取当前提问者；频道用户 openid 不适用该规则。
func (s *Service) runAvatarQuery(env *ToolEnv, target string) string {
	if env.Scene == event.SceneChannel || env.Scene == event.SceneGuild {
		return "查询失败：频道场景暂不支持拼接头像链接。"
	}
	openid := strings.TrimSpace(target)
	if openid == "" {
		openid = strings.TrimSpace(env.UserID)
	}
	if openid == "" {
		return "查询失败：缺少用户 openid。"
	}
	d := s.toolDeps()
	appID := ""
	if d.BotInfo != nil {
		if b := d.BotInfo(env.BotID); b != nil {
			appID = strings.TrimSpace(b.AppID)
		}
	}
	if appID == "" {
		return "查询失败：当前账号未配置 AppID，无法拼接头像链接。"
	}
	return fmt.Sprintf("头像链接：https://q.qlogo.cn/qqapp/%s/%s/640\n（可作为图片发送或告知用户，链接不会过期）", appID, openid)
}

// runProfileRefresh 主动从平台拉取最新资料并更新本地档案：
// 指定 target 时刷新群成员，否则刷新当前群资料。
func (s *Service) runProfileRefresh(ctx context.Context, env *ToolEnv, target string) string {
	if env.Scene != event.SceneGroup {
		return "刷新失败：仅群聊支持同步群资料。"
	}
	d := s.toolDeps()
	now := time.Now()
	if target != "" {
		if d.GroupManager == nil {
			return "刷新失败：当前接入方式不支持成员信息查询。"
		}
		mgr, err := d.GroupManager(env.BotID)
		if err != nil {
			return "刷新失败：" + err.Error()
		}
		m, err := mgr.GroupMember(ctx, env.PeerID, target)
		if err != nil {
			return "刷新失败：" + err.Error()
		}
		updates := map[string]any{"role": strings.ToLower(strings.TrimSpace(m.MemberRole))}
		if m.Username != "" {
			updates["name"] = m.Username
		}
		res := s.store.GORM().Model(&model.GroupMember{}).
			Where("bot_id = ? AND group_id = ? AND user_id = ?", env.BotID, env.PeerID, target).
			Updates(updates)
		if res.Error != nil {
			return "刷新失败：写入成员档案出错。"
		}
		if res.RowsAffected == 0 {
			_ = s.store.GORM().Create(&model.GroupMember{
				BotID: env.BotID, GroupID: env.PeerID, UserID: target,
				Name: m.Username, Role: strings.ToLower(strings.TrimSpace(m.MemberRole)),
				FirstSeenAt: now, LastSeenAt: now,
			}).Error
		}
		return clipTool(fmt.Sprintf("已刷新成员档案：%s（%s），角色 %s。", m.Username, target,
			accounts.GroupMemberRoleText(m.MemberRole)))
	}
	if d.GroupInfo == nil {
		return "刷新失败：当前接入方式不支持群信息查询。"
	}
	gp, err := d.GroupInfo(env.BotID)
	if err != nil {
		return "刷新失败：" + err.Error()
	}
	info, err := gp.GroupInfo(ctx, env.PeerID)
	if err != nil {
		return "刷新失败：" + err.Error()
	}
	if info == nil {
		return "刷新失败：平台没有返回群信息。"
	}
	updates := map[string]any{
		"name": info.Name, "memo": info.Memo, "class_text": info.ClassText,
		"tags": strings.Join(info.Tags, ","), "member_num": info.MemberNum,
		"info_synced_at": now,
	}
	res := s.store.GORM().Model(&model.GroupProfile{}).
		Where("bot_id = ? AND group_id = ?", env.BotID, env.PeerID).Updates(updates)
	if res.Error != nil {
		return "刷新失败：写入群档案出错。"
	}
	if res.RowsAffected == 0 {
		_ = s.store.GORM().Create(&model.GroupProfile{
			BotID: env.BotID, GroupID: env.PeerID, Name: info.Name, Memo: info.Memo,
			ClassText: info.ClassText, Tags: strings.Join(info.Tags, ","), MemberNum: info.MemberNum,
			InfoSyncedAt: &now, FirstSeenAt: now, LastSeenAt: now,
		}).Error
	}
	return clipTool(fmt.Sprintf("已同步群资料：%s；成员数 %d；分类 %s。", info.Name, info.MemberNum, info.ClassText))
}

// runQueryDatabase 只读查询自定义数据表，按机器人隔离并限制条数。
func (s *Service) runQueryDatabase(env *ToolEnv, raw string) string {
	var in struct {
		Table   string `json:"table"`
		Keyword string `json:"keyword"`
		Limit   int    `json:"limit"`
	}
	if err := decodeArgs(raw, &in); err != nil {
		return "查询失败：参数不是合法 JSON。"
	}
	d := s.toolDeps()
	if d.KV == nil {
		return "查询失败：当前未接入自定义数据表。"
	}
	table := strings.TrimSpace(in.Table)
	if table == "" {
		names := d.KV.TableNames()
		if len(names) == 0 {
			return "当前没有可查询的数据表。"
		}
		return clipTool("可用数据表：" + strings.Join(names, "、"))
	}
	t, _, err := d.KV.TableByName(table)
	if err != nil {
		return "查询失败：" + err.Error()
	}
	limit := in.Limit
	if limit <= 0 {
		limit = 5
	}
	if limit > 20 {
		limit = 20
	}
	rows, total, err := d.KV.ListRows(t.ID, env.BotID, strings.TrimSpace(in.Keyword), nil, limit, 0)
	if err != nil {
		return "查询失败：" + err.Error()
	}
	if len(rows) == 0 {
		return fmt.Sprintf("表「%s」没有匹配记录。", table)
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "表「%s」共 %d 条，返回 %d 条：\n", table, total, len(rows))
	for _, r := range rows {
		body, _ := json.Marshal(r.Data)
		fmt.Fprintf(&sb, "- %s：%s\n", r.Key, string(body))
		if sb.Len() > toolExtraMaxChar {
			sb.WriteString("…（已截断）")
			break
		}
	}
	return clipTool(sb.String())
}

// runHTTP 通过统一出站客户端请求接口，只返回文本 / JSON 正文。
func (s *Service) runHTTP(ctx context.Context, raw string) string {
	var in struct {
		URL    string `json:"url"`
		Method string `json:"method"`
		Body   string `json:"body"`
	}
	if err := decodeArgs(raw, &in); err != nil {
		return "请求失败：参数不是合法 JSON。"
	}
	u := strings.TrimSpace(in.URL)
	lower := strings.ToLower(u)
	if !strings.HasPrefix(lower, "http://") && !strings.HasPrefix(lower, "https://") {
		return "请求失败：地址必须是 http/https。"
	}
	method := strings.ToUpper(strings.TrimSpace(in.Method))
	if method == "" {
		method = http.MethodGet
	}
	if method != http.MethodGet && method != http.MethodPost {
		return "请求失败：仅支持 GET / POST。"
	}
	var body io.Reader
	if method == http.MethodPost && strings.TrimSpace(in.Body) != "" {
		body = bytes.NewBufferString(in.Body)
	}
	cctx, cancel := context.WithTimeout(ctx, httpToolTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(cctx, method, u, body)
	if err != nil {
		return "请求失败：" + err.Error()
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json; charset=utf-8")
	}
	resp, err := egress.NewClient(httpToolTimeout, false).Do(req)
	if err != nil {
		return "请求失败：" + err.Error()
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, httpMaxBodyBytes))
	if err != nil {
		return "读取响应失败：" + err.Error()
	}
	ct := strings.ToLower(resp.Header.Get("Content-Type"))
	if !strings.Contains(ct, "json") && !strings.Contains(ct, "text") && !strings.Contains(ct, "xml") {
		return fmt.Sprintf("请求成功（HTTP %d），但响应不是文本（%s），已忽略正文。", resp.StatusCode, ct)
	}
	return clipTool(fmt.Sprintf("HTTP %d\n%s", resp.StatusCode, strings.TrimSpace(string(data))))
}

// runScheduleTask 管理当前会话的定时任务：持久化到 scheduled_tasks，
// 后台「定时任务」页可直接查看、编辑、启停、立即执行与查看历史。
func (s *Service) runScheduleTask(ctx context.Context, env *ToolEnv, raw string) string {
	var in struct {
		Action       string `json:"action"`
		Content      string `json:"content"`
		DelayMinutes int    `json:"delay_minutes"`
		Cron         string `json:"cron"`
		Name         string `json:"name"`
		TaskID       uint64 `json:"task_id"`
	}
	if err := decodeArgs(raw, &in); err != nil {
		return "定时任务失败：参数不是合法 JSON。"
	}
	action := strings.ToLower(strings.TrimSpace(in.Action))
	if action == "" {
		action = "create"
	}
	switch action {
	case "create":
		return s.createScheduledTask(env, in.Content, in.DelayMinutes, in.Cron, in.Name)
	case "list":
		return s.listScheduledTasks(env)
	case "cancel", "toggle":
		if in.TaskID == 0 {
			return "定时任务失败：缺少 task_id（可先 action=list 获取）。"
		}
		task, err := s.ownedScheduledTask(env, in.TaskID)
		if err != nil {
			return "定时任务失败：未找到属于当前会话的该任务。"
		}
		if action == "cancel" {
			if err := s.store.GORM().Delete(&model.ScheduledTask{}, task.ID).Error; err != nil {
				return "定时任务失败：删除任务出错。"
			}
			s.reloadScheduledTask(task.ID)
			return fmt.Sprintf("已取消定时任务 #%d（%s）。", task.ID, task.Name)
		}
		task.Enabled = !task.Enabled
		if err := s.store.GORM().Model(&model.ScheduledTask{}).Where("id = ?", task.ID).
			Update("enabled", task.Enabled).Error; err != nil {
			return "定时任务失败：更新任务出错。"
		}
		s.reloadScheduledTask(task.ID)
		if task.Enabled {
			return fmt.Sprintf("已启用定时任务 #%d（%s）。", task.ID, task.Name)
		}
		return fmt.Sprintf("已暂停定时任务 #%d（%s）。", task.ID, task.Name)
	default:
		return "定时任务失败：action 仅支持 create / list / cancel / toggle。"
	}
}

// createScheduledTask 创建一次性提醒（delay_minutes）或周期任务（cron）。
func (s *Service) createScheduledTask(env *ToolEnv, content string, delay int, cron, name string) string {
	content = strings.TrimSpace(content)
	if content == "" {
		return "定时任务失败：消息内容为空。"
	}
	if strings.TrimSpace(env.PeerID) == "" {
		return "定时任务失败：当前会话没有可投递的目标。"
	}
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		loc = time.Local
	}
	cron = strings.TrimSpace(cron)
	once := false
	next := time.Now().In(loc)
	if cron == "" {
		if delay < 1 {
			delay = 1
		}
		if delay > 1440 {
			delay = 1440
		}
		next = next.Add(time.Duration(delay) * time.Minute).Truncate(time.Minute)
		// 用具体日期生成 cron，任务只在该时刻触发一次（Once 执行后自动停用）。
		cron = fmt.Sprintf("%d %d %d %d *", next.Minute(), next.Hour(), next.Day(), int(next.Month()))
		once = true
	} else {
		first, err := scheduler.NextAfterIn(cron, time.Now(), loc)
		if err != nil {
			return "定时任务失败：cron 无效，应为 5 段（分 时 日 月 周），如每天 9 点：0 9 * * *。"
		}
		next = first
	}
	name = strings.TrimSpace(name)
	if name == "" {
		name = "AI 定时提醒"
	}
	if r := []rune(name); len(r) > 40 {
		name = string(r[:40])
	}
	st, _ := s.Settings()
	task := model.ScheduledTask{
		BotID: env.BotID, Scope: scheduler.ScopeAccount, Name: name,
		Type: scheduler.TypeMessage, Cron: cron, Timezone: "Asia/Shanghai",
		Scene: env.Scene, PeerID: env.PeerID,
		Text: content, Markdown: st.ReplyMarkdown || st.RichReply || hasRichSegment(rich.Parse(content)),
		Enabled: true, Once: once, Origin: "ai", Remark: "AI 创建",
	}
	if err := s.store.GORM().Create(&task).Error; err != nil {
		return "定时任务失败：写入任务失败。"
	}
	s.reloadScheduledTask(task.ID)
	// 回读 next_run_at（Reload 已按 cron 计算并落库）。
	var saved model.ScheduledTask
	_ = s.store.GORM().First(&saved, task.ID).Error
	if saved.NextRunAt != nil {
		next = saved.NextRunAt.In(loc)
	}
	if once {
		return fmt.Sprintf("已创建一次性定时任务 #%d，将于 %s 发送（可在后台「定时任务」查看）。", task.ID, next.Format("2006-01-02 15:04"))
	}
	return fmt.Sprintf("已创建周期定时任务 #%d（%s），下次执行 %s。", task.ID, cron, next.Format("2006-01-02 15:04"))
}

// listScheduledTasks 列出当前会话由 AI 创建的任务。
func (s *Service) listScheduledTasks(env *ToolEnv) string {
	var tasks []model.ScheduledTask
	if err := s.store.GORM().
		Where("bot_id = ? AND origin = ? AND scene = ? AND peer_id = ?", env.BotID, "ai", env.Scene, env.PeerID).
		Order("id DESC").Limit(20).Find(&tasks).Error; err != nil {
		return "查询定时任务失败。"
	}
	if len(tasks) == 0 {
		return "当前会话没有 AI 创建的定时任务。"
	}
	loc, _ := time.LoadLocation("Asia/Shanghai")
	var sb strings.Builder
	sb.WriteString("当前会话的定时任务：\n")
	for _, t := range tasks {
		status := "已停用"
		if t.Enabled {
			status = "启用中"
		}
		next := "—"
		if t.NextRunAt != nil {
			next = t.NextRunAt.In(loc).Format("2006-01-02 15:04")
		}
		kind := "周期"
		if t.Once {
			kind = "一次性"
		}
		fmt.Fprintf(&sb, "#%d %s [%s·%s] 下次：%s\n", t.ID, t.Name, kind, status, next)
	}
	return clipTool(strings.TrimSpace(sb.String()))
}

// ownedScheduledTask 取当前会话（bot + scene + peer）下的 AI 任务，避免跨会话操作。
func (s *Service) ownedScheduledTask(env *ToolEnv, id uint64) (*model.ScheduledTask, error) {
	var task model.ScheduledTask
	err := s.store.GORM().Where(
		"id = ? AND bot_id = ? AND origin = ? AND scene = ? AND peer_id = ?",
		id, env.BotID, "ai", env.Scene, env.PeerID,
	).First(&task).Error
	if err != nil {
		return nil, err
	}
	return &task, nil
}

// reloadScheduledTask 通知调度器重排（删除后调用可摘除 timer）。
func (s *Service) reloadScheduledTask(id uint64) {
	if fn := s.toolDeps().ReloadTask; fn != nil {
		fn(id)
	}
}

// mediaKeywords 媒体诉求关键词：命中才注入素材清单，避免每轮无谓消耗 Token。
var mediaKeywords = []string{
	"图", "照片", "表情", "素材", "语音", "视频", "文件", "配图", "动图", "发我", "来一张", "来张",
	"换一张", "换一个", "换张", "换个", "再发", "别的", "其他", "另一张", "另外一张", "不重复",
}

func hasMediaKeyword(query string) bool {
	for _, kw := range mediaKeywords {
		if strings.Contains(query, kw) {
			return true
		}
	}
	return false
}

// mediaKindHint 从提问推断想要的素材类型；无法判断时返回空串（不限制类型）。
func mediaKindHint(query string) string {
	switch {
	case strings.Contains(query, "语音"), strings.Contains(query, "音频"), strings.Contains(query, "声音"):
		return "voice"
	case strings.Contains(query, "视频"):
		return "video"
	case strings.Contains(query, "文件"):
		return "file"
	case strings.Contains(query, "图"), strings.Contains(query, "照片"), strings.Contains(query, "表情"),
		strings.Contains(query, "配图"), strings.Contains(query, "动图"), strings.Contains(query, "素材"):
		return "image"
	}
	return ""
}

// mediaNameHit 判断提问里是否点了素材名（忽略扩展名，至少 2 个字符才匹配）。
func mediaNameHit(name, query string) bool {
	base := strings.ToLower(strings.TrimSpace(name))
	if base == "" {
		return false
	}
	stem := base
	if i := strings.LastIndexByte(stem, '.'); i > 0 {
		stem = stem[:i]
	}
	if len([]rune(stem)) < 2 {
		return false
	}
	return strings.Contains(strings.ToLower(query), stem)
}

// mediaIDHit 判断提问里是否包含指定数字 id。
func mediaIDHit(id, query string) bool {
	if id == "" {
		return false
	}
	for _, part := range strings.FieldsFunc(query, func(r rune) bool { return r < '0' || r > '9' }) {
		if part == id {
			return true
		}
	}
	return false
}

// clipName 截断素材名，控制清单 Token 消耗。
func clipName(name string, max int) string {
	runes := []rune(strings.TrimSpace(name))
	if len(runes) <= max {
		return string(runes)
	}
	return string(runes[:max]) + "…"
}

// wantsPlatformMedia 用户是否明确指定「平台素材」（QQ 平台素材库，qqbot-media://）。
func wantsPlatformMedia(query string) bool {
	q := strings.ToLower(query)
	for _, kw := range []string{"平台素材", "平台图片", "平台媒体", "qqbot-media", "qq素材"} {
		if strings.Contains(q, kw) {
			return true
		}
	}
	return false
}

// wantsLocalMedia 用户是否明确指定「素材库」（本机素材库）。
func wantsLocalMedia(query string) bool {
	q := strings.ToLower(query)
	for _, kw := range []string{"素材库", "本地素材", "本地图片"} {
		if strings.Contains(q, kw) {
			return true
		}
	}
	return false
}

// materialBlock 生成紧凑素材清单：按提问推断类型、命中名称 / id 的排前面，
// 本会话已发送过的标注「已发过」，让模型在「换一张」时优先选其它素材。
// 用户明确说「平台素材」时只列平台图片，说「素材库」时只列本地素材，避免发错来源。
func (s *Service) materialBlock(snap snapshot, query string) string {
	d := s.toolDeps()
	if d.Media == nil && d.PlatformImages == nil {
		return ""
	}
	if !hasMediaKeyword(query) {
		return ""
	}
	kind := mediaKindHint(query)
	sent := s.recentMediaRefs(snap.BotID, snap.Scene, snap.PeerID)
	wantPlatform := wantsPlatformMedia(query)
	wantLocal := wantsLocalMedia(query)
	platformOnly := wantPlatform && !wantLocal
	localOnly := wantLocal && !wantPlatform

	type entry struct {
		line string
		hit  bool
		sent bool
	}
	entries := make([]entry, 0, 26)
	platformN := 0
	if d.PlatformImages != nil && (kind == "" || kind == "image") && !localOnly {
		if items, err := d.PlatformImages(context.Background(), snap.BotID, 6); err == nil {
			for _, it := range items {
				ref := strings.TrimSpace(it.Ref)
				if ref == "" {
					continue
				}
				name := clipName(it.Name, 30)
				if name == "" {
					name = "平台图片"
				}
				// 链接放在行尾：模型整行复制时不会把文件名拼进 token。
				e := entry{
					hit:  mediaNameHit(it.Name, query),
					sent: sent[ref],
				}
				if e.sent {
					name += "（已发过）"
				}
				e.line = name + " → " + ref
				entries = append(entries, e)
				platformN++
			}
		}
	}
	// 明确要平台素材时不再混入本地素材；平台没有可用素材时回退本地，避免清单为空。
	if d.Media != nil && (!platformOnly || platformN == 0) {
		items, err := d.Media(kind, "", 30)
		if err == nil {
			for _, it := range items {
				id := strconv.FormatUint(it.ID, 10)
				e := entry{
					line: id + ":" + it.Kind + ":" + clipName(it.Name, 40),
					hit:  mediaIDHit(id, query) || mediaNameHit(it.Name, query),
					sent: sent[id] || sent[mediaItemRef(it)],
				}
				if e.sent {
					e.line += "（已发过）"
				}
				entries = append(entries, e)
			}
		}
	}
	if len(entries) == 0 {
		return ""
	}
	sort.SliceStable(entries, func(i, j int) bool {
		if entries[i].hit != entries[j].hit {
			return entries[i].hit
		}
		return !entries[i].sent && entries[j].sent
	})
	if len(entries) > 20 {
		entries = entries[:20]
	}
	var sb strings.Builder
	if platformOnly && platformN > 0 {
		sb.WriteString("【可用平台图片】（用户指定使用平台素材，只能从这里选：source 整段填 qqbot-media 链接；不要使用本地素材库 id）\n")
	} else if platformOnly {
		sb.WriteString("【可用素材】（平台素材当前不可用，以下为本地素材库：source 填左侧 id）\n")
	} else if localOnly {
		sb.WriteString("【可用素材】（用户指定素材库：source 填左侧 id）\n")
	} else {
		sb.WriteString("【可用素材】（发送时调用 send_media：本地素材 source 填左侧 id，平台图片整段填 qqbot-media 链接；" +
			"用户说「换一张 / 换个」时必须选未标记「已发过」的素材，不要重复发送同一条）\n")
	}
	for _, e := range entries {
		sb.WriteString(e.line)
		sb.WriteByte('\n')
	}
	return strings.TrimRight(sb.String(), "\n")
}

// autoAttachMedia 兜底：用户要媒体、模型却只回了「[图片]」这类占位文字（没有真正调用
// send_media）时，按诉求自动挑一个还没发过的素材补进本次回复，避免用户只看到占位文字。
func (s *Service) autoAttachMedia(env *ToolEnv, query, content string, attachments []string) []string {
	if env == nil || len(attachments) >= toolAttachMax {
		return attachments
	}
	if !hasMediaKeyword(query) || !hasMediaPlaceholder(content) {
		return attachments
	}
	kind := placeholderMediaKind(content)
	if kind == "" {
		return attachments
	}
	if want := mediaKindHint(query); want != "" && want != kind {
		return attachments
	}
	ref, err := s.pickMedia(env, kind, query)
	if err != nil || ref == "" {
		return attachments
	}
	marker, err := s.mediaMarkerFor(env, kind, ref)
	if err != nil {
		return attachments
	}
	s.markMediaSent(env, ref)
	s.log.Info("AI 只输出媒体占位文字，已自动补发素材",
		"bot", env.BotID, "scene", env.Scene, "peer", env.PeerID, "kind", kind)
	return append(attachments, marker)
}

// pickMedia 按用户诉求挑一个本会话还没发过的素材：优先平台图片（用户点名「平台素材」时），
// 否则先用本地素材库，任意一侧为空时回退另一侧。
func (s *Service) pickMedia(env *ToolEnv, kind, query string) (string, error) {
	d := s.toolDeps()
	sent := s.recentMediaRefs(env.BotID, env.Scene, env.PeerID)
	unused := func(ref string) bool { return ref != "" && !sent[ref] }
	var local, platform []string
	if d.Media != nil {
		if items, err := d.Media(kind, "", 30); err == nil {
			for _, it := range items {
				ref := mediaItemRef(it)
				if unused(ref) && !sent[strconv.FormatUint(it.ID, 10)] {
					local = append(local, ref)
				}
			}
		}
	}
	if kind == "image" && d.PlatformImages != nil {
		if items, err := d.PlatformImages(context.Background(), env.BotID, 30); err == nil {
			for _, it := range items {
				if ref := sanitizePlatformRef(it.Ref); unused(ref) {
					platform = append(platform, ref)
				}
			}
		}
	}
	order := [][]string{local, platform}
	if wantsPlatformMedia(query) {
		order = [][]string{platform, local}
	}
	for _, list := range order {
		if len(list) > 0 {
			return list[0], nil
		}
	}
	return "", fmt.Errorf("没有可用素材")
}

func decodeArgs(raw string, out any) error {
	if raw == "" {
		return nil
	}
	return json.Unmarshal([]byte(raw), out)
}

// clipTool 按工具结果预算截断文本。
func clipTool(text string) string {
	text = strings.TrimSpace(text)
	if text == "" {
		return "没有结果。"
	}
	if runes := []rune(text); len(runes) > toolExtraMaxChar {
		return string(runes[:toolExtraMaxChar]) + "\n…（内容已截断）"
	}
	return text
}
