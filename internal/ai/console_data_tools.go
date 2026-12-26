package ai

import (
	"fmt"
	"strings"

	"gorm.io/gorm"

	"lqbot/internal/model"
)

// 后台助手只读数据查询工具：覆盖用户、群成员、频道、聊天历史与通知中心。
const (
	toolConsoleUsers    = "user_search"
	toolConsoleMembers  = "group_member_list"
	toolConsoleChannels = "channel_search"
	toolConsoleChat     = "chat_history"
	toolConsoleNotices  = "notice_search"
)

// consoleDataTools 数据查询类工具声明。
func consoleDataTools() []Tool {
	return []Tool{
		consoleUserSearchTool(),
		consoleMemberListTool(),
		consoleChannelSearchTool(),
		consoleChatHistoryTool(),
		consoleNoticeSearchTool(),
	}
}

func consoleUserSearchTool() Tool {
	return Tool{Type: "function", Function: ToolSchema{
		Name: toolConsoleUsers,
		Description: "查询用户档案：可按昵称/openid 关键字、机器人账号、场景（c2c/group/channel）、封禁状态过滤，" +
			"返回用户总数与最近活跃用户（openid、昵称、场景、消息数、角色、封禁与备注）。" +
			"用户询问“有多少用户/某个用户/谁最活跃”时调用。",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"keyword": map[string]any{"type": "string", "description": "昵称或 openid 关键字，可空"},
				"bot_id":  map[string]any{"type": "string", "description": "机器人账号 id，可空"},
				"scene":   map[string]any{"type": "string", "enum": []string{"c2c", "group", "channel"}, "description": "场景，可空"},
				"banned":  map[string]any{"type": "boolean", "description": "true 只看封禁用户，false 只看正常用户，省略为全部"},
				"limit":   map[string]any{"type": "integer", "description": "最多返回条数，默认 15，最大 50"},
			},
		},
	}}
}

func consoleMemberListTool() Tool {
	return Tool{Type: "function", Function: ToolSchema{
		Name: toolConsoleMembers,
		Description: "查询某个群的成员档案（群名片、角色、发言数、最近活跃）。需要群号 group_id；" +
			"有多个机器人账号在同一群时用 bot_id 缩小范围。",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"group_id": map[string]any{"type": "string", "description": "群号"},
				"bot_id":   map[string]any{"type": "string", "description": "机器人账号 id，可空"},
				"keyword":  map[string]any{"type": "string", "description": "群名片或 openid 关键字，可空"},
				"limit":    map[string]any{"type": "integer", "description": "最多返回条数，默认 20，最大 100"},
			},
			"required": []string{"group_id"},
		},
	}}
}

func consoleChannelSearchTool() Tool {
	return Tool{Type: "function", Function: ToolSchema{
		Name: toolConsoleChannels,
		Description: "查询频道/子频道档案：可按名称关键字、机器人账号、频道（公会）id 过滤，" +
			"返回频道总数与列表（子频道 id、名称、所属频道、类型、消息数、状态）。",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"keyword":  map[string]any{"type": "string", "description": "频道名称或 id 关键字，可空"},
				"bot_id":   map[string]any{"type": "string", "description": "机器人账号 id，可空"},
				"guild_id": map[string]any{"type": "string", "description": "频道（公会）id，可空"},
				"limit":    map[string]any{"type": "integer", "description": "最多返回条数，默认 15，最大 50"},
			},
		},
	}}
}

func consoleChatHistoryTool() Tool {
	return Tool{Type: "function", Function: ToolSchema{
		Name: toolConsoleChat,
		Description: "查询聊天历史（收发双向，按时间倒序）。会话键为机器人账号 + 场景 + 会话 id：" +
			"单聊 peer_id 为用户 openid，群聊为群号，频道为子频道 id。可按用户 openid、内容关键字过滤。" +
			"用户询问“最近聊了什么/某人的历史消息/之前的对话”时调用。",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"peer_id":   map[string]any{"type": "string", "description": "会话 id（用户 openid / 群号 / 子频道 id），可空"},
				"bot_id":    map[string]any{"type": "string", "description": "机器人账号 id，可空"},
				"scene":     map[string]any{"type": "string", "enum": []string{"c2c", "group", "channel"}, "description": "场景，可空"},
				"user_id":   map[string]any{"type": "string", "description": "发送者 openid，可空"},
				"keyword":   map[string]any{"type": "string", "description": "消息内容关键字，可空"},
				"direction": map[string]any{"type": "string", "enum": []string{"in", "out"}, "description": "in=收到，out=发出，可空"},
				"limit":     map[string]any{"type": "integer", "description": "最多返回条数，默认 20，最大 50"},
			},
		},
	}}
}

func consoleNoticeSearchTool() Tool {
	return Tool{Type: "function", Function: ToolSchema{
		Name: toolConsoleNotices,
		Description: "查询通知中心消息（账号掉线、异常、系统提醒等）。可按关键字、类型、级别、账号、未读过滤，" +
			"返回最近通知与未读数量。用户询问“有什么通知/告警/未读消息”时调用。",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"keyword":     map[string]any{"type": "string", "description": "标题或内容关键字，可空"},
				"kind":        map[string]any{"type": "string", "description": "通知类型，可空"},
				"level":       map[string]any{"type": "string", "enum": []string{"info", "warn", "error"}, "description": "级别，可空"},
				"bot_id":      map[string]any{"type": "string", "description": "机器人账号 id，可空"},
				"unread_only": map[string]any{"type": "boolean", "description": "只看未读"},
				"limit":       map[string]any{"type": "integer", "description": "最多返回条数，默认 10，最大 30"},
			},
		},
	}}
}

// runConsoleUserSearch 用户档案查询。
func (s *Service) runConsoleUserSearch(raw string) string {
	var in struct {
		Keyword string `json:"keyword"`
		BotID   string `json:"bot_id"`
		Scene   string `json:"scene"`
		Banned  *bool  `json:"banned"`
		Limit   int    `json:"limit"`
	}
	if err := decodeArgs(raw, &in); err != nil {
		return "查询失败：参数不是合法 JSON。"
	}
	if s.store == nil {
		return "查询失败：存储未就绪。"
	}
	keyword := strings.TrimSpace(in.Keyword)
	filter := func() *gorm.DB {
		db := s.store.GORM().Model(&model.User{})
		if botID := strings.TrimSpace(in.BotID); botID != "" {
			db = db.Where("bot_id = ?", botID)
		}
		if scene := strings.TrimSpace(in.Scene); scene != "" {
			db = db.Where("scene = ?", scene)
		}
		if in.Banned != nil {
			db = db.Where("banned = ?", *in.Banned)
		}
		if keyword != "" {
			db = db.Where("name LIKE ? OR user_id LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
		}
		return db
	}
	var total int64
	if err := filter().Count(&total).Error; err != nil {
		return fmt.Sprintf("查询失败：%v", err)
	}
	if total == 0 {
		return "没有匹配的用户档案。"
	}
	limit := consoleLimit(in.Limit, 15, 50)
	var rows []model.User
	if err := filter().Order("last_seen_at DESC").Limit(limit).Find(&rows).Error; err != nil {
		return fmt.Sprintf("查询失败：%v", err)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "用户档案共 %d 条（按最近活跃倒序，显示 %d 条）：", total, len(rows))
	for _, u := range rows {
		fmt.Fprintf(&b, "\n%s | %s | 场景 %s | 消息 %d | 角色 %s | %s | 最近 %s",
			orDash(u.Name), u.UserID, orDash(u.Scene), u.MsgCount, orDash(u.Role), banLabel(u.Banned),
			u.LastSeenAt.Format("01-02 15:04"))
		if tags := strings.TrimSpace(u.Tags); tags != "" {
			b.WriteString(" | 标签 " + tags)
		}
		if remark := strings.TrimSpace(u.Remark); remark != "" {
			b.WriteString(" | 备注 " + clip(remark, 60))
		}
	}
	return clipTool(b.String())
}

// runConsoleMemberList 群成员档案查询。
func (s *Service) runConsoleMemberList(raw string) string {
	var in struct {
		GroupID string `json:"group_id"`
		BotID   string `json:"bot_id"`
		Keyword string `json:"keyword"`
		Limit   int    `json:"limit"`
	}
	if err := decodeArgs(raw, &in); err != nil {
		return "查询失败：参数不是合法 JSON。"
	}
	groupID := strings.TrimSpace(in.GroupID)
	if groupID == "" {
		return "需要提供 group_id。"
	}
	if s.store == nil {
		return "查询失败：存储未就绪。"
	}
	filter := func() *gorm.DB {
		db := s.store.GORM().Model(&model.GroupMember{}).Where("group_id = ?", groupID)
		if botID := strings.TrimSpace(in.BotID); botID != "" {
			db = db.Where("bot_id = ?", botID)
		}
		if kw := strings.TrimSpace(in.Keyword); kw != "" {
			db = db.Where("name LIKE ? OR user_id LIKE ?", "%"+kw+"%", "%"+kw+"%")
		}
		return db
	}
	var total int64
	if err := filter().Count(&total).Error; err != nil {
		return fmt.Sprintf("查询失败：%v", err)
	}
	if total == 0 {
		return "该群还没有成员档案（可在群管理页同步群成员）。"
	}
	limit := consoleLimit(in.Limit, 20, 100)
	var rows []model.GroupMember
	if err := filter().Order("msg_count DESC, last_seen_at DESC").Limit(limit).Find(&rows).Error; err != nil {
		return fmt.Sprintf("查询失败：%v", err)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "群 %s 成员档案 %d 条（按发言数倒序，显示 %d 条）：", groupID, total, len(rows))
	for _, m := range rows {
		fmt.Fprintf(&b, "\n%s | %s | 角色 %s | 消息 %d | 最近 %s",
			orDash(m.Name), m.UserID, orDash(m.Role), m.MsgCount, m.LastSeenAt.Format("01-02 15:04"))
	}
	return clipTool(b.String())
}

// runConsoleChannelSearch 频道档案查询。
func (s *Service) runConsoleChannelSearch(raw string) string {
	var in struct {
		Keyword string `json:"keyword"`
		BotID   string `json:"bot_id"`
		GuildID string `json:"guild_id"`
		Limit   int    `json:"limit"`
	}
	if err := decodeArgs(raw, &in); err != nil {
		return "查询失败：参数不是合法 JSON。"
	}
	if s.store == nil {
		return "查询失败：存储未就绪。"
	}
	filter := func() *gorm.DB {
		db := s.store.GORM().Model(&model.Channel{})
		if botID := strings.TrimSpace(in.BotID); botID != "" {
			db = db.Where("bot_id = ?", botID)
		}
		if gid := strings.TrimSpace(in.GuildID); gid != "" {
			db = db.Where("guild_id = ?", gid)
		}
		if kw := strings.TrimSpace(in.Keyword); kw != "" {
			db = db.Where("name LIKE ? OR channel_id LIKE ?", "%"+kw+"%", "%"+kw+"%")
		}
		return db
	}
	var total int64
	if err := filter().Count(&total).Error; err != nil {
		return fmt.Sprintf("查询失败：%v", err)
	}
	if total == 0 {
		return "没有匹配的频道档案。"
	}
	limit := consoleLimit(in.Limit, 15, 50)
	var rows []model.Channel
	if err := filter().Order("msg_count DESC, last_seen_at DESC").Limit(limit).Find(&rows).Error; err != nil {
		return fmt.Sprintf("查询失败：%v", err)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "频道档案共 %d 条（显示 %d 条）：", total, len(rows))
	for _, c := range rows {
		name := orDash(c.Name)
		if strings.TrimSpace(c.GuildName) != "" {
			name += "@" + c.GuildName
		}
		state := "正常"
		if c.Removed {
			state = "已删除"
		} else if c.Banned {
			state = "已封禁"
		}
		fmt.Fprintf(&b, "\n%s | %s | 类型 %d | 消息 %d | %s | 最近 %s",
			c.ChannelID, name, c.Type, c.MsgCount, state, c.LastSeenAt.Format("01-02 15:04"))
	}
	return clipTool(b.String())
}

// runConsoleChatHistory 聊天历史查询。
func (s *Service) runConsoleChatHistory(raw string) string {
	var in struct {
		PeerID    string `json:"peer_id"`
		BotID     string `json:"bot_id"`
		Scene     string `json:"scene"`
		UserID    string `json:"user_id"`
		Keyword   string `json:"keyword"`
		Direction string `json:"direction"`
		Limit     int    `json:"limit"`
	}
	if err := decodeArgs(raw, &in); err != nil {
		return "查询失败：参数不是合法 JSON。"
	}
	if s.store == nil {
		return "查询失败：存储未就绪。"
	}
	db := s.store.GORM().Model(&model.ChatMessage{})
	if v := strings.TrimSpace(in.PeerID); v != "" {
		db = db.Where("peer_id = ?", v)
	}
	if v := strings.TrimSpace(in.BotID); v != "" {
		db = db.Where("bot_id = ?", v)
	}
	if v := strings.TrimSpace(in.Scene); v != "" {
		db = db.Where("scene = ?", v)
	}
	if v := strings.TrimSpace(in.UserID); v != "" {
		db = db.Where("user_id = ?", v)
	}
	if v := strings.TrimSpace(in.Direction); v != "" {
		db = db.Where("direction = ?", v)
	}
	if kw := strings.TrimSpace(in.Keyword); kw != "" {
		db = db.Where("content LIKE ?", "%"+kw+"%")
	}
	limit := consoleLimit(in.Limit, 20, 50)
	var rows []model.ChatMessage
	if err := db.Order("id DESC").Limit(limit).Find(&rows).Error; err != nil {
		return fmt.Sprintf("查询失败：%v", err)
	}
	if len(rows) == 0 {
		return "没有找到匹配的聊天记录。"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "最近 %d 条聊天记录（按时间倒序）：", len(rows))
	for _, m := range rows {
		dir := "收到"
		if m.Direction == "out" {
			dir = "发出"
		}
		sender := strings.TrimSpace(m.UserName)
		if sender == "" {
			sender = orDash(m.UserID)
		}
		fmt.Fprintf(&b, "\n%s [%s] %s(%s) 会话=%s 场景=%s：%s",
			m.CreatedAt.Format("01-02 15:04:05"), dir, sender, orDash(m.UserID),
			orDash(m.PeerID), orDash(m.Scene), clip(eventContent(m.Content), 120))
	}
	return clipTool(b.String())
}

// runConsoleNoticeSearch 通知中心查询。
func (s *Service) runConsoleNoticeSearch(raw string) string {
	var in struct {
		Keyword    string `json:"keyword"`
		Kind       string `json:"kind"`
		Level      string `json:"level"`
		BotID      string `json:"bot_id"`
		UnreadOnly bool   `json:"unread_only"`
		Limit      int    `json:"limit"`
	}
	if err := decodeArgs(raw, &in); err != nil {
		return "查询失败：参数不是合法 JSON。"
	}
	if s.store == nil {
		return "查询失败：存储未就绪。"
	}
	base := func() *gorm.DB {
		db := s.store.GORM().Model(&model.Notice{})
		if v := strings.TrimSpace(in.Kind); v != "" {
			db = db.Where("kind = ?", v)
		}
		if v := strings.TrimSpace(in.Level); v != "" {
			db = db.Where("level = ?", v)
		}
		if v := strings.TrimSpace(in.BotID); v != "" {
			db = db.Where("bot_id = ?", v)
		}
		if kw := strings.TrimSpace(in.Keyword); kw != "" {
			db = db.Where("title LIKE ? OR detail LIKE ?", "%"+kw+"%", "%"+kw+"%")
		}
		if in.UnreadOnly {
			db = db.Where("read_at IS NULL")
		}
		return db
	}
	var total, unread int64
	if err := base().Count(&total).Error; err != nil {
		return fmt.Sprintf("查询失败：%v", err)
	}
	if err := base().Where("read_at IS NULL").Count(&unread).Error; err != nil {
		return fmt.Sprintf("查询失败：%v", err)
	}
	limit := consoleLimit(in.Limit, 10, 30)
	var rows []model.Notice
	if err := base().Order("created_at DESC").Limit(limit).Find(&rows).Error; err != nil {
		return fmt.Sprintf("查询失败：%v", err)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "通知共 %d 条，其中未读 %d 条：", total, unread)
	if len(rows) == 0 {
		b.WriteString("\n没有匹配的通知。")
		return clipTool(b.String())
	}
	for _, n := range rows {
		read := "已读"
		if n.ReadAt == nil {
			read = "未读"
		}
		fmt.Fprintf(&b, "\n%s [%s/%s/%s] %s", n.CreatedAt.Format("01-02 15:04"), orDash(n.Level),
			orDash(n.Kind), read, clip(eventContent(n.Title), 80))
		if d := strings.TrimSpace(n.Detail); d != "" {
			b.WriteString("：" + clip(eventContent(d), 100))
		}
	}
	return clipTool(b.String())
}
