package ai

import (
	"fmt"
	"strconv"
	"strings"

	"lqbot/internal/model"
)

// 记忆自助管理：用户可以让 AI「记住 / 忘掉 / 你记得我什么」，
// 由工具直接读写该用户的长期记忆，而不是只靠异步提取。
// 是否下发该工具由后台开关（memory_tools_enabled）控制。

const (
	toolMemoryManage = "memory_manage"
	memoryListMax    = 10
)

// memoryTool 记忆管理工具声明。
func memoryTool() Tool {
	return Tool{Type: "function", Function: ToolSchema{
		Name: toolMemoryManage,
		Description: "管理当前用户（仅提问者本人）的长期记忆：add=记住一条信息，list=查看已记得的内容，delete=忘掉指定记忆。" +
			"用户说「记住…」「以后叫我…」「忘掉…」「你记得我什么」时必须调用本工具，不要只在正文里答应。" +
			"content 要写成一句可复用的结论（不超过 120 字），不要照抄原话；不要记录密码、证件号、手机号、住址等敏感信息。",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"action":   map[string]any{"type": "string", "enum": []string{"add", "list", "delete"}, "description": "操作类型"},
				"content":  map[string]any{"type": "string", "description": "action=add 时要记住的结论，不超过 120 字"},
				"kind":     map[string]any{"type": "string", "description": "action=add 的记忆类型：profile / preference / habit / requirement / relationship / goal / knowledge，默认 preference"},
				"keywords": map[string]any{"type": "string", "description": "可选：2-4 个检索关键词，用空格或逗号分隔；留空时从内容自动提取"},
				"query":    map[string]any{"type": "string", "description": "action=list 的筛选关键词；action=delete 的删除关键词（与 id 二选一）"},
				"id":       map[string]any{"type": "integer", "description": "action=delete 时按记忆 id 删除（来自 list 结果）"},
			},
			"required": []string{"action"},
		},
	}}
}

// runMemoryManage 执行记忆管理操作。
func (s *Service) runMemoryManage(env *ToolEnv, args string) string {
	if env == nil || env.UserID == "" {
		return "当前场景无法识别用户身份，未执行记忆操作。"
	}
	var in struct {
		Action   string `json:"action"`
		Content  string `json:"content"`
		Kind     string `json:"kind"`
		Keywords string `json:"keywords"`
		Query    string `json:"query"`
		ID       uint64 `json:"id"`
	}
	if err := decodeArgs(args, &in); err != nil {
		return "操作失败：参数不是合法 JSON。"
	}
	action := strings.ToLower(strings.TrimSpace(in.Action))
	db := s.store.GORM()
	switch action {
	case "add":
		content := strings.TrimSpace(in.Content)
		if content == "" {
			return "操作未执行：需要提供要记住的内容。"
		}
		if sensitiveContent(content) {
			return "操作未执行：内容包含证件号、手机号、住址等敏感信息，出于隐私保护不写入记忆。"
		}
		keywords := splitList(in.Keywords)
		if len(keywords) == 0 {
			keywords = autoKeywords(content)
		}
		st, err := s.Settings()
		if err != nil {
			return "操作失败：读取配置失败。"
		}
		draft := memoryDraft{Kind: normalizeKind(in.Kind), Content: content, Keywords: keywords}
		if err := s.storeMemories(env.BotID, env.UserID, []memoryDraft{draft}, st.LongMemoryMax); err != nil {
			s.log.Warn("AI 写入长期记忆失败", "bot", env.BotID, "user", env.UserID, "err", err)
			return "操作失败：写入记忆时出错。"
		}
		return "已记住：" + clipRunes(content, 120)
	case "list":
		var rows []model.AIMemory
		q := db.Where("bot_id = ? AND user_id = ?", env.BotID, env.UserID)
		if kw := strings.TrimSpace(in.Query); kw != "" {
			like := "%" + kw + "%"
			q = q.Where("content LIKE ? OR keywords LIKE ?", like, like)
		}
		if err := q.Order("updated_at DESC").Limit(memoryListMax).Find(&rows).Error; err != nil {
			return "查询失败：读取记忆时出错。"
		}
		if len(rows) == 0 {
			return "目前没有记住关于你的内容。"
		}
		var b strings.Builder
		b.WriteString("已记住的内容（最多 " + strconv.Itoa(memoryListMax) + " 条）：\n")
		for _, m := range rows {
			fmt.Fprintf(&b, "- [id:%d] %s\n", m.ID, clipRunes(m.Content, 120))
		}
		return strings.TrimSpace(b.String())
	case "delete":
		if in.ID > 0 {
			res := db.Where("id = ? AND bot_id = ? AND user_id = ?", in.ID, env.BotID, env.UserID).
				Delete(&model.AIMemory{})
			if res.Error != nil {
				return "操作失败：删除记忆时出错。"
			}
			if res.RowsAffected == 0 {
				return "操作未执行：没有找到该 id 的记忆。"
			}
			return fmt.Sprintf("已忘掉 1 条记忆（id=%d）。", in.ID)
		}
		kw := strings.TrimSpace(in.Query)
		if kw == "" {
			return "操作未执行：需要提供要忘掉的关键词或记忆 id。"
		}
		like := "%" + kw + "%"
		var rows []model.AIMemory
		if err := db.Where("bot_id = ? AND user_id = ? AND (content LIKE ? OR keywords LIKE ?)",
			env.BotID, env.UserID, like, like).Find(&rows).Error; err != nil {
			return "操作失败：查询记忆时出错。"
		}
		if len(rows) == 0 {
			return "没有找到包含「" + kw + "」的记忆。"
		}
		ids := make([]uint64, 0, len(rows))
		for _, m := range rows {
			ids = append(ids, m.ID)
		}
		if err := db.Where("id IN ?", ids).Delete(&model.AIMemory{}).Error; err != nil {
			return "操作失败：删除记忆时出错。"
		}
		return fmt.Sprintf("已忘掉 %d 条与「%s」相关的记忆。", len(ids), kw)
	default:
		return "操作未执行：未知操作 " + in.Action + "。"
	}
}

// autoKeywords 从记忆内容里提取简单关键词：按标点切分，取前 4 段短词。
func autoKeywords(content string) []string {
	fields := strings.FieldsFunc(content, func(r rune) bool {
		switch r {
		case ' ', '\t', '，', '。', '、', '；', '：', ',', '.', ';', ':', '！', '？', '!', '?', '的', '了':
			return true
		}
		return false
	})
	out := make([]string, 0, 4)
	for _, f := range fields {
		f = strings.TrimSpace(f)
		if len([]rune(f)) < 2 || len([]rune(f)) > 12 {
			continue
		}
		out = append(out, f)
		if len(out) >= 4 {
			break
		}
	}
	if len(out) == 0 {
		return []string{clipRunes(content, 12)}
	}
	return out
}
