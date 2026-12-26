package ai

import (
	"errors"
	"fmt"
	"strings"

	"lqbot/internal/model"
)

// 后台助手长期记忆：与机器人 AI 的记忆共用 ai_memories 表，用固定 bot_id 隔离。
// 记忆按管理员（登录会话）维度存放，跨该管理员的多个对话共享；只存结论，不存原文。
const (
	consoleMemoryBotID      = "console"
	toolConsoleMemorySearch = "memory_search"
	toolConsoleMemorySave   = "memory_write"

	consoleMemoryRecallLimit = 8
)

// consoleMemoryOwner 取管理员维度标识（登录会话 hash，去掉前台会话后缀）。
func consoleMemoryOwner(sessionID string) string {
	base := strings.TrimSpace(sessionID)
	if i := strings.IndexByte(base, ':'); i > 0 {
		base = base[:i]
	}
	if base == "" {
		return "anonymous"
	}
	return base
}

// consoleMemoryTool 只读检索工具声明。
func consoleMemorySearchTool() Tool {
	return Tool{Type: "function", Function: ToolSchema{
		Name: toolConsoleMemorySearch,
		Description: "检索你在以往对话中记住的关于该管理员的长期信息（偏好、约定、环境特征）。" +
			"在需要沿用既有约定或用户询问「你记得什么」时调用。",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"query": map[string]any{"type": "string", "description": "检索关键词，可空表示列出全部"},
				"limit": map[string]any{"type": "integer", "description": "最多返回条数，默认 8，最大 20"},
			},
		},
	}}
}

// consoleMemoryWriteTool 显式写入记忆（写操作，需管理员确认）。
func consoleMemoryWriteTool() Tool {
	return Tool{Type: "function", Function: ToolSchema{
		Name: toolConsoleMemorySave,
		Description: "记住一条关于管理员的长期信息（称呼、偏好、环境约定、长期要求）。调用后不会立即生效，" +
			"会向管理员展示确认卡片。只在管理员明确要求记住，或信息明显长期有效时调用，不要记录一次性内容与敏感信息。",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"content": map[string]any{"type": "string", "description": "一句话结论，不超过 60 字"},
				"kind": map[string]any{
					"type":        "string",
					"enum":        []string{"profile", "preference", "habit", "requirement", "goal", "knowledge"},
					"description": "记忆类型，默认 preference",
				},
			},
			"required": []string{"content"},
		},
	}}
}

// consoleMemoryPrompt 召回与提问相关的记忆，拼成注入块。
func (s *Service) consoleMemoryPrompt(sessionID, query string) string {
	rows := s.RecallMemories(consoleMemoryBotID, consoleMemoryOwner(sessionID), query, consoleMemoryRecallLimit)
	if len(rows) == 0 {
		return ""
	}
	return memoryPromptBlock(rows)
}

// consoleMemoryText 把记忆列表转成工具结果文本。
func (s *Service) consoleMemoryText(sessionID, query string, limit int) string {
	owner := consoleMemoryOwner(sessionID)
	q := strings.TrimSpace(query)
	db := s.store.GORM().Where("bot_id = ? AND user_id = ?", consoleMemoryBotID, owner)
	if q != "" {
		like := "%" + q + "%"
		db = db.Where("content LIKE ? OR keywords LIKE ?", like, like)
	}
	if limit <= 0 || limit > 20 {
		limit = 8
	}
	var rows []model.AIMemory
	if err := db.Order("updated_at DESC").Limit(limit).Find(&rows).Error; err != nil {
		return fmt.Sprintf("查询失败：%v", err)
	}
	if len(rows) == 0 {
		return "没有相关的长期记忆。"
	}
	var b strings.Builder
	b.WriteString("长期记忆（按更新时间倒序）：")
	for _, m := range rows {
		fmt.Fprintf(&b, "\n#%d [%s] %s", m.ID, m.Kind, m.Content)
	}
	return clipTool(b.String())
}

// execConsoleMemoryWrite 写入一条长期记忆。
func (s *Service) execConsoleMemoryWrite(sessionID, content, kind string) (string, error) {
	content = strings.TrimSpace(content)
	if content == "" {
		return "", errors.New("记忆内容不能为空")
	}
	if sensitiveContent(content) {
		return "", errors.New("内容可能包含敏感信息，已拒绝写入")
	}
	drafts := []memoryDraft{{Kind: kind, Content: content}}
	if err := s.storeMemories(consoleMemoryBotID, consoleMemoryOwner(sessionID), drafts, 100); err != nil {
		return "", err
	}
	return "已记住：" + content, nil
}

// ConsoleMemories 管理页：分页列出后台助手长期记忆。
func (s *Service) ConsoleMemories(query string, page, size int) ([]model.AIMemory, int64, error) {
	return s.ListLongMemories(consoleMemoryBotID, "", query, page, size)
}

// ConsoleDeleteMemory 管理页：删除一条后台助手记忆。
func (s *Service) ConsoleDeleteMemory(id uint64) error {
	if id == 0 {
		return errors.New("ai: 记忆 ID 不能为空")
	}
	return s.store.GORM().Where("id = ? AND bot_id = ?", id, consoleMemoryBotID).
		Delete(&model.AIMemory{}).Error
}
