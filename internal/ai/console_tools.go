package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"gorm.io/gorm"

	"lqbot/internal/model"
)

// 后台助手只读工具名（与机器人工具同名但参数与权限不同）。
const (
	toolConsoleUsage = "usage_summary"
	toolConsoleDocs  = "docs_search"

	toolConsoleRules    = "rule_search"
	toolConsoleTasks    = "task_search"
	toolConsoleLogs     = "log_search"
	toolConsoleMedia    = "media_search"
	toolConsoleAccounts = "account_search"
	toolConsoleGroups   = "group_list"
	toolConsoleTodo     = "todo_write"
)

// consoleImageTool 后台助手的生图工具：生成后保存为会话产物并写入素材库，便于预览、下载与复用。
func consoleImageTool() Tool {
	return Tool{Type: "function", Function: ToolSchema{
		Name: toolImageGenerate,
		Description: "生成或修改图标 / 矢量插画：模型输出 SVG 代码，框架渲染为图片，结果保存为本次会话产物（可在悬浮窗查看或下载），同时存入素材库。" +
			"prompt 写清图标主题、风格、配色与构图，改图时 reference 填原图地址。",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"prompt":    map[string]any{"type": "string", "description": "图标主题或修改要求：主题、风格、配色、构图等"},
				"size":      map[string]any{"type": "string", "description": "可选尺寸，如 1024x1024、1024x1792；留空使用默认尺寸"},
				"reference": map[string]any{"type": "string", "description": "可选：要修改的原图（http/https）"},
			},
			"required": []string{"prompt"},
		},
	}}
}

// consoleTools 后台助手工具声明（固定顺序，便于缓存命中）。
func (s *Service) consoleTools() []Tool {
	tools := []Tool{
		consoleTodoTool(),
		consoleAskTool(),
		consoleMemorySearchTool(),
		consoleArtifactTool(),
		consoleSpawnTool(),
		queryDatabaseTool(),
		consoleUsageTool(),
		consoleGroupQueryTool(),
		consoleDocsTool(),
		consoleSkillSearchTool(),
		consoleSkillReadTool(),
		consoleRuleSearchTool(),
		consoleCollectionSearchTool(),
		consoleRuleDetailTool(),
		consoleRuleActionSchemaTool(),
		consoleRuleLintTool(),
		consoleTaskDetailTool(),
		consoleTaskSearchTool(),
		consoleLogSearchTool(),
		consoleMediaSearchTool(),
		consoleAccountSearchTool(),
		consoleGroupListTool(),
	}
	if img := s.imageSettings(); img.Enabled {
		tools = append(tools, consoleImageTool())
	}
	tools = append(tools, consoleDataTools()...)
	// 通用后台接口桥：覆盖专用工具之外的业务能力。
	if s.consoleAdminReady() {
		tools = append(tools, consoleAPIRoutesTool(), consoleAPIGetTool())
	}
	if s.consoleWriteEnabled() {
		tools = append(tools, consoleWriteTools()...)
		if s.consoleAdminReady() {
			tools = append(tools, consoleAPIWriteTool())
		}
	}
	return tools
}

// consoleTodoTool 待办工具：复杂任务先列步骤，执行中回写状态，便于前端展示进度。
func consoleTodoTool() Tool {
	return Tool{Type: "function", Function: ToolSchema{
		Name: toolConsoleTodo,
		Description: "维护本次任务的待办清单。任务需要 2 步以上（多次查询、比对、再给建议）时，先调用本工具列出步骤；" +
			"每完成一步再次调用，回传完整清单并把已完成项标为 done。参数 items 为步骤数组，最多 20 项。",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"items": map[string]any{
					"type": "array",
					"items": map[string]any{
						"type": "object",
						"properties": map[string]any{
							"title":  map[string]any{"type": "string", "description": "步骤描述"},
							"status": map[string]any{"type": "string", "enum": []string{"pending", "in_progress", "done", "failed"}, "description": "当前状态"},
						},
						"required": []string{"title", "status"},
					},
				},
			},
			"required": []string{"items"},
		},
	}}
}

// parseConsoleTodos 解析待办参数并规范步骤序号。
func parseConsoleTodos(raw string) ([]ConsoleTodo, bool) {
	var in struct {
		Items []ConsoleTodo `json:"items"`
	}
	if err := decodeArgs(raw, &in); err != nil || len(in.Items) == 0 {
		return nil, false
	}
	if len(in.Items) > 20 {
		in.Items = in.Items[:20]
	}
	for i := range in.Items {
		in.Items[i].Step = i + 1
		switch strings.TrimSpace(in.Items[i].Status) {
		case "pending", "in_progress", "done", "failed":
		default:
			in.Items[i].Status = "pending"
		}
		in.Items[i].Title = strings.TrimSpace(in.Items[i].Title)
	}
	return in.Items, true
}

func consoleRuleSearchTool() Tool {
	return Tool{Type: "function", Function: ToolSchema{
		Name:        toolConsoleRules,
		Description: "按关键字查询规则（返回规则 id、名称、启用状态、优先级、匹配方式）。需要规则 id 时先调用本工具；用户提到规则名但不确定 id 时也先查这里。",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"keyword": map[string]any{"type": "string", "description": "规则名称关键字，可空"},
				"bot_id":  map[string]any{"type": "string", "description": "只看某个机器人账号的规则，可空"},
				"limit":   map[string]any{"type": "integer", "description": "最多返回条数，默认 10，最大 20"},
			},
		},
	}}
}

func consoleTaskSearchTool() Tool {
	return Tool{Type: "function", Function: ToolSchema{
		Name:        toolConsoleTasks,
		Description: "查询定时任务列表（返回任务 id、名称、cron、启用状态、最近执行时间与错误）。启停任务前先用本工具确认 id。",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"keyword": map[string]any{"type": "string", "description": "任务名称关键字，可空"},
				"limit":   map[string]any{"type": "integer", "description": "最多返回条数，默认 10，最大 20"},
			},
		},
	}}
}

func consoleLogSearchTool() Tool {
	return Tool{Type: "function", Function: ToolSchema{
		Name:        toolConsoleLogs,
		Description: "查询最近的事件日志（收到的消息、命中的规则、是否被拦截）。可按关键字、机器人账号、群号、事件类型过滤，用于排查“机器人为什么没回复”或查看某个事件的明细。",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"keyword":    map[string]any{"type": "string", "description": "消息内容关键字，可空"},
				"bot_id":     map[string]any{"type": "string", "description": "机器人账号 id，可空"},
				"group_id":   map[string]any{"type": "string", "description": "群号，可空"},
				"event_name": map[string]any{"type": "string", "description": "平台事件名（如 GROUP_AT_MESSAGE_CREATE），可空"},
				"kind":       map[string]any{"type": "string", "description": "归一事件类型，可空"},
				"limit":      map[string]any{"type": "integer", "description": "最多返回条数，默认 10，最大 50"},
			},
		},
	}}
}

func consoleMediaSearchTool() Tool {
	return Tool{Type: "function", Function: ToolSchema{
		Name: toolConsoleMedia,
		Description: "查询素材库。图片素材可在回答中用 Markdown 图片语法直接展示：![名称](/admin/api/media/{id}/raw)。" +
			"用户想看图片、表情包、语音或文件时调用。",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"keyword":  map[string]any{"type": "string", "description": "名称或标签关键字，可空"},
				"kind":     map[string]any{"type": "string", "enum": []string{"image", "voice", "video", "file"}, "description": "素材类型，可空表示全部"},
				"category": map[string]any{"type": "string", "description": "分类，可空"},
				"limit":    map[string]any{"type": "integer", "description": "最多返回条数，默认 8，最大 12"},
			},
		},
	}}
}

func consoleAccountSearchTool() Tool {
	return Tool{Type: "function", Function: ToolSchema{
		Name:        toolConsoleAccounts,
		Description: "查询机器人账号列表（id、名称、AppID、启用状态）。需要 bot_id 时先用本工具。",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"keyword": map[string]any{"type": "string", "description": "账号 id 或名称关键字，可空"},
			},
		},
	}}
}

func consoleGroupListTool() Tool {
	return Tool{Type: "function", Function: ToolSchema{
		Name: toolConsoleGroups,
		Description: "查询框架已记录的群档案：可回答“有几个群”“哪些群”“哪个群人最多”等问题，" +
			"返回群总数、封禁数、按机器人账号分布与群列表（群号、名称、成员数、状态）。" +
			"用户询问群数量或群列表时优先调用本工具，不要回答“没有能力”。",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"keyword": map[string]any{"type": "string", "description": "群名称或群号关键字，可空"},
				"bot_id":  map[string]any{"type": "string", "description": "只看某个机器人账号下的群，可空"},
				"limit":   map[string]any{"type": "integer", "description": "最多返回条数，默认 20，最大 50"},
			},
		},
	}}
}

func consoleUsageTool() Tool {
	return Tool{Type: "function", Function: ToolSchema{
		Name:        toolConsoleUsage,
		Description: "查询 AI 调用用量统计（总次数、成功/失败、Token 总量与最近记录）。用户询问调用量、花费、失败情况时调用。",
		Parameters:  map[string]any{"type": "object", "properties": map[string]any{}},
	}}
}

func consoleGroupQueryTool() Tool {
	return Tool{Type: "function", Function: ToolSchema{
		Name: toolGroupQuery,
		Description: "只读查询某个机器人账号下指定群的信息：state=机器人群内状态，info=群名称与成员数，" +
			"member=单个成员资料，members=成员列表，avatar=成员头像链接。必须先知道 bot_id 与群号 group_id；" +
			"不确定时先询问用户，不要编造。不支持任何修改操作。",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"action":   map[string]any{"type": "string", "enum": []string{"state", "info", "member", "members", "avatar"}, "description": "查询动作"},
				"bot_id":   map[string]any{"type": "string", "description": "机器人账号 id"},
				"group_id": map[string]any{"type": "string", "description": "群号 / 群 openid"},
				"target":   map[string]any{"type": "string", "description": "action=member/avatar 时的成员 openid"},
				"cursor":   map[string]any{"type": "string", "description": "action=members 的翻页游标"},
			},
			"required": []string{"action", "bot_id", "group_id"},
		},
	}}
}

func consoleDocsTool() Tool {
	return Tool{Type: "function", Function: ToolSchema{
		Name:        toolConsoleDocs,
		Description: "在框架内置资料（页面地图、规则与变量、事件、富文本组件、AI 配置、常见排查）中检索片段。框架功能与配置问题优先用本工具核实。",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"query": map[string]any{"type": "string", "description": "检索关键词"},
			},
			"required": []string{"query"},
		},
	}}
}

// runConsoleTool 执行后台助手工具；失败原因作为工具结果返回，不中断对话。
func (s *Service) runConsoleTool(ctx context.Context, call ToolCall, sessionID string) string {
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
			return "生成失败：参数不是合法 JSON。"
		}
		data, mime, err := s.generateImage(ctx, in.Prompt, in.Size, in.Reference)
		if err != nil {
			return "生成失败：" + err.Error()
		}
		art, err := s.saveConsoleImageData(sessionID, "生成图片", data, mime)
		if err != nil {
			return "生成失败：" + err.Error()
		}
		mediaID, merr := s.saveImageMedia(data, mime)
		if merr != nil {
			return fmt.Sprintf("已生成图片《%s》（%s，%d 字节），产物链接：%s；写入素材库失败：%v",
				art.Title, art.MIME, art.Size, art.URL, merr)
		}
		return fmt.Sprintf("已生成图片《%s》（%s，%d 字节），产物链接：%s；已存入素材库（素材 id %d，可在素材库页或聊天中发送）",
			art.Title, art.MIME, art.Size, art.URL, mediaID)
	case toolQueryDB:
		return s.runQueryDatabase(&ToolEnv{Kind: "console"}, args)
	case toolConsoleUsage:
		return s.usageSummaryText()
	case toolGroupQuery:
		return s.runConsoleGroupQuery(ctx, args)
	case toolConsoleDocs:
		var in struct {
			Query string `json:"query"`
		}
		if err := decodeArgs(args, &in); err != nil {
			return "检索失败：参数不是合法 JSON。"
		}
		out := consoleKnowledge(in.Query)
		if out == "" {
			return "没有检索到相关框架资料。"
		}
		return clipTool(out)
	case toolConsoleSkillSearch:
		return s.runConsoleSkillSearch(args)
	case toolConsoleSkillRead:
		return s.runConsoleSkillRead(args)
	case toolConsoleRules:
		return s.runConsoleRuleSearch(args)
	case toolConsoleCollections:
		return s.runConsoleCollectionSearch(args)
	case toolConsoleRuleDetail:
		return s.runConsoleRuleDetail(args)
	case toolConsoleActionDoc:
		return s.runConsoleRuleActionSchema(args)
	case toolConsoleRuleLint:
		return s.runConsoleRuleLint(args)
	case toolConsoleTaskDetail:
		return s.runConsoleTaskDetail(args)
	case toolConsoleTasks:
		return s.runConsoleTaskSearch(args)
	case toolConsoleLogs:
		return s.runConsoleLogSearch(args)
	case toolConsoleMedia:
		return s.runConsoleMediaSearch(args)
	case toolConsoleAccounts:
		return s.runConsoleAccountSearch(args)
	case toolConsoleGroups:
		return s.runConsoleGroupList(args)
	case toolConsoleUsers:
		return s.runConsoleUserSearch(args)
	case toolConsoleMembers:
		return s.runConsoleMemberList(args)
	case toolConsoleChannels:
		return s.runConsoleChannelSearch(args)
	case toolConsoleChat:
		return s.runConsoleChatHistory(args)
	case toolConsoleNotices:
		return s.runConsoleNoticeSearch(args)
	case toolConsoleMemorySearch:
		var in struct {
			Query string `json:"query"`
			Limit int    `json:"limit"`
		}
		if err := decodeArgs(args, &in); err != nil {
			return "检索失败：参数不是合法 JSON。"
		}
		return s.consoleMemoryText(sessionID, in.Query, in.Limit)
	case toolConsoleArtifact:
		return s.runConsoleArtifact(ctx, sessionID, args)
	case toolConsoleSpawn:
		return s.runConsoleSubAgent(ctx, sessionID, args)
	case toolConsoleAPIRoutes:
		return consoleAPIRoutesText()
	case toolConsoleAPIGet:
		return s.runConsoleAPIGet(ctx, args)
	case toolWebSearch:
		return s.runConsoleWebSearch(ctx, args)
	case toolFetchURL:
		return s.runConsoleWebFetch(ctx, args)
	}
	return "未知工具：" + name
}

// consoleLimit 归一化工具返回条数（1..max）。
func consoleLimit(v, def, max int) int {
	if v <= 0 {
		return def
	}
	if v > max {
		return max
	}
	return v
}

// enabledLabel 统一输出启用状态文案。
func enabledLabel(on bool) string {
	if on {
		return "启用"
	}
	return "停用"
}

// banLabel 统一输出封禁状态文案。
func banLabel(banned bool) string {
	if banned {
		return "已封禁"
	}
	return "正常"
}

func (s *Service) runConsoleRuleSearch(raw string) string {
	var in struct {
		Keyword string `json:"keyword"`
		BotID   string `json:"bot_id"`
		Limit   int    `json:"limit"`
	}
	if err := decodeArgs(raw, &in); err != nil {
		return "查询失败：参数不是合法 JSON。"
	}
	db := s.store.GORM().Model(&model.Rule{})
	if kw := strings.TrimSpace(in.Keyword); kw != "" {
		db = db.Where("name LIKE ?", "%"+kw+"%")
	}
	if botID := strings.TrimSpace(in.BotID); botID != "" {
		db = db.Where("bot_id = ? OR bot_id = ''", botID)
	}
	var rows []model.Rule
	limit := consoleLimit(in.Limit, 10, 20)
	if err := db.Order("priority DESC, id DESC").Limit(limit).Find(&rows).Error; err != nil {
		return fmt.Sprintf("查询失败：%v", err)
	}
	if len(rows) == 0 {
		return "没有找到匹配的规则。"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "共命中 %d 条规则（最多显示 %d 条）：", len(rows), limit)
	for _, r := range rows {
		fmt.Fprintf(&b, "\n#%d %s（%s，priority=%d，match=%s", r.ID, r.Name, enabledLabel(r.Enabled), r.Priority, ruleMatchLabel(r.MatchType))
		if r.BotID == "" {
			b.WriteString("，共享规则")
		} else {
			b.WriteString("，账号 " + r.BotID)
		}
		if r.CollectionID > 0 {
			fmt.Fprintf(&b, "，合集 #%d", r.CollectionID)
		}
		b.WriteString("）")
	}
	return clipTool(b.String())
}

func ruleMatchLabel(m string) string {
	if strings.TrimSpace(m) == "" {
		return "任意"
	}
	return m
}

func (s *Service) runConsoleTaskSearch(raw string) string {
	var in struct {
		Keyword string `json:"keyword"`
		Limit   int    `json:"limit"`
	}
	if err := decodeArgs(raw, &in); err != nil {
		return "查询失败：参数不是合法 JSON。"
	}
	db := s.store.GORM().Model(&model.ScheduledTask{})
	if kw := strings.TrimSpace(in.Keyword); kw != "" {
		db = db.Where("name LIKE ?", "%"+kw+"%")
	}
	var rows []model.ScheduledTask
	limit := consoleLimit(in.Limit, 10, 20)
	if err := db.Order("id DESC").Limit(limit).Find(&rows).Error; err != nil {
		return fmt.Sprintf("查询失败：%v", err)
	}
	if len(rows) == 0 {
		return "没有找到匹配的定时任务。"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "共 %d 个定时任务（最多显示 %d 个）：", len(rows), limit)
	for _, t := range rows {
		fmt.Fprintf(&b, "\n#%d %s（%s，%s，类型 %s，cron %s", t.ID, t.Name, enabledLabel(t.Enabled), t.Scope, t.Type, t.Cron)
		if t.LastRunAt != nil {
			fmt.Fprintf(&b, "，上次运行 %s", t.LastRunAt.Format("01-02 15:04"))
		}
		if strings.TrimSpace(t.LastError) != "" {
			b.WriteString("，上次错误：" + strings.TrimSpace(t.LastError))
		}
		b.WriteString("）")
	}
	return clipTool(b.String())
}

func (s *Service) runConsoleLogSearch(raw string) string {
	var in struct {
		Keyword   string `json:"keyword"`
		BotID     string `json:"bot_id"`
		GroupID   string `json:"group_id"`
		EventName string `json:"event_name"`
		Kind      string `json:"kind"`
		Limit     int    `json:"limit"`
	}
	if err := decodeArgs(raw, &in); err != nil {
		return "查询失败：参数不是合法 JSON。"
	}
	db := s.store.GORM().Model(&model.EventLog{})
	if kw := strings.TrimSpace(in.Keyword); kw != "" {
		db = db.Where("content LIKE ?", "%"+kw+"%")
	}
	if botID := strings.TrimSpace(in.BotID); botID != "" {
		db = db.Where("bot_id = ?", botID)
	}
	if gid := strings.TrimSpace(in.GroupID); gid != "" {
		db = db.Where("group_id = ?", gid)
	}
	if evt := strings.TrimSpace(in.EventName); evt != "" {
		db = db.Where("event_name = ?", evt)
	}
	if kind := strings.TrimSpace(in.Kind); kind != "" {
		db = db.Where("kind = ?", kind)
	}
	var rows []model.EventLog
	limit := consoleLimit(in.Limit, 10, 50)
	if err := db.Order("created_at DESC").Limit(limit).Find(&rows).Error; err != nil {
		return fmt.Sprintf("查询失败：%v", err)
	}
	if len(rows) == 0 {
		return "没有找到匹配的事件日志。"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "最近 %d 条事件（按时间倒序）：", len(rows))
	for _, e := range rows {
		when := e.CreatedAt.Format("01-02 15:04:05")
		var hit string
		switch {
		case e.Blocked:
			hit = "被门禁拦截"
		case e.RuleID > 0:
			hit = "命中规则 " + e.RuleName
		default:
			hit = "未命中规则"
		}
		fmt.Fprintf(&b, "\n%s [%s] bot=%s 群=%s 用户=%s：%s（%s）",
			when, e.EventName, e.BotID, e.GroupID, e.UserID, clip(eventContent(e.Content), 80), hit)
	}
	return clipTool(b.String())
}

func eventContent(s string) string {
	return strings.ReplaceAll(strings.TrimSpace(s), "\n", " ")
}

func (s *Service) runConsoleMediaSearch(raw string) string {
	var in struct {
		Keyword  string `json:"keyword"`
		Kind     string `json:"kind"`
		Category string `json:"category"`
		Limit    int    `json:"limit"`
	}
	if err := decodeArgs(raw, &in); err != nil {
		return "查询失败：参数不是合法 JSON。"
	}
	db := s.store.GORM().Model(&model.Media{})
	if kw := strings.TrimSpace(in.Keyword); kw != "" {
		db = db.Where("name LIKE ? OR tags LIKE ?", "%"+kw+"%", "%"+kw+"%")
	}
	if kind := strings.TrimSpace(in.Kind); kind != "" {
		db = db.Where("kind = ?", kind)
	}
	if cat := strings.TrimSpace(in.Category); cat != "" {
		db = db.Where("category = ?", cat)
	}
	var rows []model.Media
	limit := consoleLimit(in.Limit, 8, 12)
	if err := db.Order("id DESC").Limit(limit).Find(&rows).Error; err != nil {
		return fmt.Sprintf("查询失败：%v", err)
	}
	if len(rows) == 0 {
		return "没有找到匹配的素材。"
	}
	var b strings.Builder
	b.WriteString("素材列表（图片可直接用 ![名称](/admin/api/media/{id}/raw) 展示）：")
	for _, m := range rows {
		url := fmt.Sprintf("/admin/api/media/%d/raw", m.ID)
		if m.Kind != "image" {
			url = "（非图片，无预览）"
		}
		fmt.Fprintf(&b, "\n#%d %s | 类型 %s | 分类 %s | 大小 %s | 链接 %s",
			m.ID, m.Name, m.Kind, m.Category, humanBytes(m.Size), url)
	}
	return clipTool(b.String())
}

func humanBytes(n int64) string {
	switch {
	case n >= 1<<20:
		return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%.1f KB", float64(n)/(1<<10))
	default:
		return fmt.Sprintf("%d B", n)
	}
}

func clip(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max]) + "…"
}

func (s *Service) runConsoleAccountSearch(raw string) string {
	var in struct {
		Keyword string `json:"keyword"`
	}
	if err := decodeArgs(raw, &in); err != nil {
		return "查询失败：参数不是合法 JSON。"
	}
	db := s.store.GORM().Model(&model.BotAccount{})
	if kw := strings.TrimSpace(in.Keyword); kw != "" {
		db = db.Where("id LIKE ? OR name LIKE ?", "%"+kw+"%", "%"+kw+"%")
	}
	var rows []model.BotAccount
	if err := db.Order("id ASC").Limit(20).Find(&rows).Error; err != nil {
		return fmt.Sprintf("查询失败：%v", err)
	}
	if len(rows) == 0 {
		return "没有找到匹配的机器人账号。"
	}
	var b strings.Builder
	b.WriteString("机器人账号：")
	for _, a := range rows {
		fmt.Fprintf(&b, "\n%s | %s | AppID %s | %s", a.ID, a.Name, a.AppID, enabledLabel(a.Enabled))
	}
	return clipTool(b.String())
}

// runConsoleGroupList 汇总群档案：总数、封禁数、按账号分布与群列表（只读）。
func (s *Service) runConsoleGroupList(raw string) string {
	var in struct {
		Keyword string `json:"keyword"`
		BotID   string `json:"bot_id"`
		Limit   int    `json:"limit"`
	}
	if err := decodeArgs(raw, &in); err != nil {
		return "查询失败：参数不是合法 JSON。"
	}
	if s.store == nil {
		return "查询失败：存储未就绪。"
	}
	botID := strings.TrimSpace(in.BotID)
	keyword := strings.TrimSpace(in.Keyword)

	scope := func() *gorm.DB {
		db := s.store.GORM().Model(&model.GroupProfile{})
		if botID != "" {
			db = db.Where("bot_id = ?", botID)
		}
		return db
	}

	var total, banned, distinct int64
	if err := scope().Count(&total).Error; err != nil {
		return fmt.Sprintf("查询失败：%v", err)
	}
	if err := scope().Where("banned = ?", true).Count(&banned).Error; err != nil {
		return fmt.Sprintf("查询失败：%v", err)
	}
	if err := scope().Select("COUNT(DISTINCT group_id)").Scan(&distinct).Error; err != nil {
		return fmt.Sprintf("查询失败：%v", err)
	}
	if total == 0 {
		return "框架还没有记录任何群档案（群管理页同步后才有数据）。"
	}

	var b strings.Builder
	fmt.Fprintf(&b, "群档案 %d 条（去重群号 %d 个，已封禁 %d 个）", total, distinct, banned)

	type botCount struct {
		BotID string
		Cnt   int64
	}
	var perBot []botCount
	if err := s.store.GORM().Model(&model.GroupProfile{}).
		Select("bot_id, COUNT(*) AS cnt").Group("bot_id").Order("cnt DESC").Limit(10).
		Scan(&perBot).Error; err == nil && len(perBot) > 0 {
		b.WriteString("\n按账号：")
		parts := make([]string, 0, len(perBot))
		for _, it := range perBot {
			name := it.BotID
			if name == "" {
				name = "（共享）"
			}
			parts = append(parts, fmt.Sprintf("%s %d 个", name, it.Cnt))
		}
		b.WriteString(strings.Join(parts, "，"))
	}

	list := scope()
	if keyword != "" {
		list = list.Where("name LIKE ? OR group_id LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}
	limit := consoleLimit(in.Limit, 20, 50)
	var groups []model.GroupProfile
	if err := list.Order("member_num DESC, last_seen_at DESC").Limit(limit).Find(&groups).Error; err != nil {
		return fmt.Sprintf("查询失败：%v", err)
	}
	if len(groups) == 0 {
		b.WriteString("\n没有匹配关键字的群。")
		return clipTool(b.String())
	}
	fmt.Fprintf(&b, "\n群列表（按成员数倒序，最多显示 %d 个）：", limit)
	for _, g := range groups {
		state := "正常"
		if g.Banned {
			state = "已封禁"
		}
		fmt.Fprintf(&b, "\n%s | %s | 成员 %d | 账号 %s | %s",
			g.GroupID, orDash(g.Name), g.MemberNum, orDash(g.BotID), state)
	}
	return clipTool(b.String())
}

// orDash 空字符串统一显示为短横线。
func orDash(sv string) string {
	if strings.TrimSpace(sv) == "" {
		return "-"
	}
	return sv
}

// runConsoleGroupQuery 按显式 bot_id / group_id 执行只读群查询。
func (s *Service) runConsoleGroupQuery(ctx context.Context, raw string) string {
	var in struct {
		Action  string `json:"action"`
		BotID   string `json:"bot_id"`
		GroupID string `json:"group_id"`
		Target  string `json:"target"`
		Cursor  string `json:"cursor"`
	}
	if err := decodeArgs(raw, &in); err != nil {
		return "查询失败：参数不是合法 JSON。"
	}
	action := strings.ToLower(strings.TrimSpace(in.Action))
	switch action {
	case "state", "info", "member", "members", "avatar":
	default:
		return "查询失败：仅支持 state / info / member / members / avatar 只读查询。"
	}
	botID := strings.TrimSpace(in.BotID)
	groupID := strings.TrimSpace(in.GroupID)
	if botID == "" || groupID == "" {
		return "查询失败：需要同时提供 bot_id 与 group_id。"
	}
	env := &ToolEnv{Kind: "console", BotID: botID, Scene: "group", PeerID: groupID}
	payload, err := json.Marshal(map[string]string{
		"action": action, "target": strings.TrimSpace(in.Target), "cursor": strings.TrimSpace(in.Cursor),
	})
	if err != nil {
		return fmt.Sprintf("查询失败：%v", err)
	}
	return s.runGroupQuery(ctx, env, string(payload))
}
