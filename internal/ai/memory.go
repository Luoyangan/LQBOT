package ai

import (
	"fmt"
	"strings"
	"time"

	"lqbot/internal/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// MemorySession 一条聊天记忆（机器人 + 会话）的摘要。
type MemorySession struct {
	BotID    string    `json:"bot_id"`
	Scene    string    `json:"scene"`
	PeerID   string    `json:"peer_id"`
	Messages int64     `json:"messages"`
	LastAt   time.Time `json:"last_at"`
}

// MemorySessions 分页列出 AI 上下文中仍有消息的会话（按最近活跃倒序）。
// 已清空记忆的会话（消息 id 不超过重置水位）不再列出，但聊天记录本身保留。
// query 非空时按会话 ID（peer_id）或消息内容关键词模糊匹配，命中任一消息即视为命中该会话。
func (s *Service) MemorySessions(page, size int, botID, query string) ([]MemorySession, int64, error) {
	if page < 1 {
		page = 1
	}
	if size <= 0 {
		size = 20
	}
	if size > 200 {
		size = 200
	}
	db := s.store.GORM().Table("chat_messages AS m").
		Joins("LEFT JOIN ai_context_resets AS r ON r.bot_id = m.bot_id AND r.scene = m.scene AND r.peer_id = m.peer_id").
		Where("m.id > COALESCE(r.after_id, 0)")
	if botID = strings.TrimSpace(botID); botID != "" {
		db = db.Where("m.bot_id = ?", botID)
	}
	if q := strings.TrimSpace(query); q != "" {
		like := "%" + q + "%"
		db = db.Where("m.peer_id LIKE ? OR m.content LIKE ?", like, like)
	}
	grouped := db.Session(&gorm.Session{}).Select("m.bot_id, m.scene, m.peer_id").Group("m.bot_id, m.scene, m.peer_id")
	var total int64
	if err := s.store.GORM().Table("(?) AS t", grouped).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("ai: 统计记忆会话失败: %w", err)
	}
	rows := make([]memRow, 0, size)
	err := db.Select("m.bot_id AS bot_id, m.scene AS scene, m.peer_id AS peer_id, COUNT(*) AS messages, MAX(m.created_at) AS last_at").
		Group("m.bot_id, m.scene, m.peer_id").
		Order("last_at DESC").
		Limit(size).Offset((page - 1) * size).
		Scan(&rows).Error
	if err != nil {
		return nil, 0, fmt.Errorf("ai: 查询记忆会话失败: %w", err)
	}
	out := make([]MemorySession, 0, len(rows))
	for _, r := range rows {
		out = append(out, MemorySession{
			BotID: r.BotID, Scene: r.Scene, PeerID: r.PeerID,
			Messages: r.Messages, LastAt: asTime(r.LastAt),
		})
	}
	return out, total, nil
}

// memRow 聚合查询中间结构：MAX(created_at) 在不同驱动下返回字符串或时间，统一按字符串接收后转换。
type memRow struct {
	BotID    string
	Scene    string
	PeerID   string
	Messages int64
	LastAt   string
}

// asTime 把不同驱动返回的时间值统一转为 time.Time（失败返回零值）。
func asTime(v any) time.Time {
	switch t := v.(type) {
	case time.Time:
		return t
	case string:
		for _, layout := range []string{
			time.RFC3339Nano,
			"2006-01-02 15:04:05.999999999-07:00",
			"2006-01-02 15:04:05.999999999Z07:00",
			"2006-01-02 15:04:05",
		} {
			if parsed, err := time.Parse(layout, t); err == nil {
				return parsed
			}
		}
	case []byte:
		return asTime(string(t))
	}
	return time.Time{}
}

// MemoryMessages 查看某个会话当前参与 AI 上下文的消息（倒序，最多 200 条）。
func (s *Service) MemoryMessages(botID, scene, peerID string, limit int) ([]model.ChatMessage, error) {
	botID, scene, peerID = strings.TrimSpace(botID), strings.TrimSpace(scene), strings.TrimSpace(peerID)
	if botID == "" || scene == "" || peerID == "" {
		return nil, fmt.Errorf("ai: 缺少机器人 / 场景 / 会话标识")
	}
	if limit <= 0 {
		limit = 100
	}
	if limit > 200 {
		limit = 200
	}
	rows := make([]model.ChatMessage, 0, limit)
	db := s.store.GORM().Where("bot_id = ? AND scene = ? AND peer_id = ?", botID, scene, peerID)
	if afterID := s.contextAfterID(botID, scene, peerID); afterID > 0 {
		db = db.Where("id > ?", afterID)
	}
	if err := db.Order("id DESC").Limit(limit).Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("ai: 查询记忆消息失败: %w", err)
	}
	return rows, nil
}

// contextAfterID 返回该会话 AI 上下文的起始水位（0 表示从未清空）。
// 读取失败按未清空处理，避免因水位读取异常而完全丢失上下文。
func (s *Service) contextAfterID(botID, scene, peerID string) uint64 {
	var row model.AIContextReset
	err := s.store.GORM().Where("bot_id = ? AND scene = ? AND peer_id = ?", botID, scene, peerID).
		Limit(1).Find(&row).Error
	if err != nil {
		s.log.Warn("读取 AI 上下文水位失败", "bot", botID, "scene", scene, "peer", peerID, "err", err)
		return 0
	}
	return row.AfterID
}

// ClearMemory 清空某个会话的 AI 短期记忆：记录当前消息水位，之后的上下文从零开始。
// 聊天记录本身不删除，消息页、统计与导出不受影响；返回本次不再参与上下文的消息条数。
// 会话标识必填，避免误清全表。
func (s *Service) ClearMemory(botID, scene, peerID string) (int64, error) {
	botID, scene, peerID = strings.TrimSpace(botID), strings.TrimSpace(scene), strings.TrimSpace(peerID)
	if botID == "" || scene == "" || peerID == "" {
		return 0, fmt.Errorf("ai: 缺少机器人 / 场景 / 会话标识")
	}
	agg := struct{ MaxID int64 }{}
	if err := s.store.GORM().Model(&model.ChatMessage{}).
		Where("bot_id = ? AND scene = ? AND peer_id = ?", botID, scene, peerID).
		Select("COALESCE(MAX(id), 0) AS max_id").
		Scan(&agg).Error; err != nil {
		return 0, fmt.Errorf("ai: 读取会话消息失败: %w", err)
	}
	maxID := agg.MaxID
	prev := s.contextAfterID(botID, scene, peerID)
	var hidden int64
	if err := s.store.GORM().Model(&model.ChatMessage{}).
		Where("bot_id = ? AND scene = ? AND peer_id = ? AND id > ?", botID, scene, peerID, prev).
		Count(&hidden).Error; err != nil {
		return 0, fmt.Errorf("ai: 统计会话记忆失败: %w", err)
	}
	if maxID < 0 {
		maxID = 0
	}
	row := model.AIContextReset{BotID: botID, Scene: scene, PeerID: peerID, AfterID: uint64(maxID)}
	if err := s.store.GORM().Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "bot_id"}, {Name: "scene"}, {Name: "peer_id"}},
		DoUpdates: clause.Assignments(map[string]any{"after_id": uint64(maxID), "updated_at": time.Now()}),
	}).Create(&row).Error; err != nil {
		return 0, fmt.Errorf("ai: 清除记忆失败: %w", err)
	}
	// 清空后丢弃该会话的系统提示词快照，避免下次回复被当作「提示词变更」而重复处理。
	forgetPromptVersion(memoryKey(botID, scene, peerID))
	return hidden, nil
}
