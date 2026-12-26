package ai

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"lqbot/internal/model"

	"gorm.io/gorm"
)

// 后台助手会话持久化：把对话内容以事件流 append-only 写入数据库。
// 相比此前仅存内存 + 纯文本，这里保留完整工具调用与工具结果，
// 因此服务重启、TTL 过期后仍能续接上下文，也能用于回放与排查。
const (
	agentScopeConsole = "console"

	agentEventUser      = "user"      // 用户提问（完整 Message，含图片附件）
	agentEventAssistant = "assistant" // 模型回复（可能带 tool_calls）
	agentEventTool      = "tool"      // 工具结果
	agentEventTodo      = "todo"      // 待办清单快照
	agentEventSummary   = "summary"   // 自动压缩后的历史摘要（替代更早的事件）
	agentEventArtifact  = "artifact"  // 产物（报告 / 表格 / 图片）

	// agentEventPayloadMax 单条事件落库上限（字符），避免超长工具结果撑爆数据库。
	agentEventPayloadMax = 12000
	// agentHistoryEventMax 单次重建上下文最多读取的事件条数。
	agentHistoryEventMax = 240
)

// ConsoleTodo 后台助手的待办项，随任务推进实时更新。
type ConsoleTodo struct {
	Step   int    `json:"step"`
	Title  string `json:"title"`
	Status string `json:"status"` // pending / in_progress / done / failed
}

// agentEnsureSession 确保会话记录存在，返回本次是否新建会话；首次对话先用提问前 40 字兜底标题。
func (s *Service) agentEnsureSession(sessionID, page, question string) bool {
	id := strings.TrimSpace(sessionID)
	if id == "" || s.store == nil {
		return false
	}
	db := s.store.GORM()
	now := time.Now()
	var sess model.AgentSession
	if err := db.Where("id = ?", id).First(&sess).Error; err == nil {
		updates := map[string]any{"updated_at": now}
		if p := strings.TrimSpace(page); p != "" && p != sess.Page {
			updates["page"] = p
		}
		if sess.Status != "active" {
			updates["status"] = "active"
		}
		db.Model(&model.AgentSession{}).Where("id = ?", id).Updates(updates)
		return false
	}
	title := strings.TrimSpace(question)
	if r := []rune(title); len(r) > 40 {
		title = string(r[:40]) + "…"
	}
	_ = db.Create(&model.AgentSession{
		ID: id, Scope: agentScopeConsole, Title: title,
		Page: strings.TrimSpace(page), Status: "active",
		CreatedAt: now, UpdatedAt: now,
	}).Error
	return true
}

// agentAppendEvent 追加一条会话事件（payload 可为 string 或可 JSON 序列化结构）。
func (s *Service) agentAppendEvent(sessionID, kind string, payload any, tokens int) {
	id := strings.TrimSpace(sessionID)
	if id == "" || s.store == nil {
		return
	}
	raw, ok := payload.(string)
	if !ok {
		b, err := json.Marshal(payload)
		if err != nil {
			return
		}
		raw = string(b)
	}
	if r := []rune(raw); len(r) > agentEventPayloadMax {
		raw = string(r[:agentEventPayloadMax])
		if !json.Valid([]byte(raw)) {
			// 裁剪破坏 JSON 时退化为可解析的占位文本，避免整条历史无法重建。
			fallback, _ := json.Marshal("（内容过长，已省略）")
			raw = string(fallback)
		}
	}
	db := s.store.GORM()
	var seq int
	db.Model(&model.AgentEvent{}).Where("session_id = ?", id).
		Select("COALESCE(MAX(seq), 0)").Scan(&seq)
	_ = db.Create(&model.AgentEvent{
		SessionID: id, Seq: seq + 1, Kind: kind, Payload: raw, Tokens: tokens, CreatedAt: time.Now(),
	}).Error
	db.Model(&model.AgentSession{}).Where("id = ?", id).Update("updated_at", time.Now())
}

// agentHistory 从事件流重建最近若干轮对话（含工具调用与结果）。
// 只保留从 user 事件开始的一段，避免截断在工具对中间导致请求不合法。
func (s *Service) agentHistory(sessionID string, turns int) []Message {
	id := strings.TrimSpace(sessionID)
	if id == "" || turns <= 0 || s.store == nil {
		return nil
	}
	var rows []model.AgentEvent
	limit := turns * 8
	if limit > agentHistoryEventMax {
		limit = agentHistoryEventMax
	}
	q := s.store.GORM().Where("session_id = ? AND kind IN ?", id,
		[]string{agentEventUser, agentEventAssistant, agentEventTool})
	// 有摘要时只重建摘要之后的原始事件，摘要本身作为系统消息置于最前。
	summary, summaryID := s.agentSummaryOf(id)
	if summary != "" {
		q = q.Where("id > ?", summaryID)
	}
	if err := q.Order("id DESC").Limit(limit).Find(&rows).Error; err != nil {
		return nil
	}
	// 查询按倒序，翻转为时间正序。
	for i, j := 0, len(rows)-1; i < j; i, j = i+1, j-1 {
		rows[i], rows[j] = rows[j], rows[i]
	}
	start := -1
	for i, row := range rows {
		if row.Kind == agentEventUser {
			start = i
			break
		}
	}
	if start < 0 {
		if summary == "" {
			return nil
		}
		start = 0
	}
	out := make([]Message, 0, len(rows)-start+1)
	if summary != "" {
		out = append(out, Message{Role: "system", Content: "【历史对话摘要】\n" + summary})
	}
	for _, row := range rows[start:] {
		var msg Message
		if err := json.Unmarshal([]byte(row.Payload), &msg); err != nil || msg.Role == "" {
			continue
		}
		out = append(out, msg)
	}
	return out
}

// agentSummaryOf 返回会话最新的压缩摘要及其事件 ID。
func (s *Service) agentSummaryOf(sessionID string) (string, uint64) {
	id := strings.TrimSpace(sessionID)
	if id == "" || s.store == nil {
		return "", 0
	}
	var row model.AgentEvent
	if err := s.store.GORM().Where("session_id = ? AND kind = ?", id, agentEventSummary).
		Order("id DESC").First(&row).Error; err != nil {
		return "", 0
	}
	var payload struct {
		Summary string `json:"summary"`
	}
	if err := json.Unmarshal([]byte(row.Payload), &payload); err != nil {
		return "", row.ID
	}
	return strings.TrimSpace(payload.Summary), row.ID
}

// agentMaybeCompress 上下文压缩：摘要化较早对话，保留最近若干轮原文。
// 节流策略：摘要之后不足 2 倍保留轮数（默认 12 轮）时不压缩。
func (s *Service) agentMaybeCompress(ctx context.Context, sessionID string, st ConsoleSettings) {
	id := strings.TrimSpace(sessionID)
	if id == "" || s.store == nil {
		return
	}
	prevSummary, summaryID := s.agentSummaryOf(id)
	var rows []model.AgentEvent
	if err := s.store.GORM().
		Where("session_id = ? AND kind IN ? AND id > ?", id,
			[]string{agentEventUser, agentEventAssistant, agentEventTool}, summaryID).
		Order("id ASC").Limit(600).Find(&rows).Error; err != nil {
		return
	}
	var userIdx []int
	for i, row := range rows {
		if row.Kind == agentEventUser {
			userIdx = append(userIdx, i)
		}
	}
	keep := consoleCompressKeepTurns
	// 触发条件：上下文估算超过窗口比例，或摘要后累积轮数过多；两种情况下都至少保留 keep 轮原文。
	est := consoleEstimateText(consoleCompressTranscript(rows))
	threshold := int(float64(st.ContextWindow) * st.CompressRatio)
	if len(userIdx) < keep*2 && (threshold <= 0 || est < threshold) {
		return
	}
	if len(userIdx) <= keep {
		return
	}
	cut := userIdx[len(userIdx)-keep]
	older := rows[:cut]
	if len(older) == 0 {
		return
	}
	transcript := consoleCompressTranscript(older)
	if transcript == "" {
		return
	}
	prompt := "请把下面的历史对话压缩成摘要，供后续对话继续使用。要求：\n" +
		"1. 保留用户的目标、已确认的结论、关键数据、未完成事项与重要约束；\n" +
		"2. 省略寒暄、重复内容和已失效的中间过程；\n" +
		"3. 用中文分条输出，不超过 600 字；\n" +
		"4. 只输出摘要正文。"
	if prevSummary != "" {
		prompt += "\n\n【此前的摘要】\n" + prevSummary
	}
	prompt += "\n\n【待压缩对话】\n" + transcript

	res, err := s.Chat(ctx, ChatRequest{
		Model: st.Model, Temperature: 0.2, MaxTokens: 900, DisableThinking: true,
		Messages: []Message{
			{Role: "system", Content: "你是对话摘要器，只输出摘要正文。"},
			{Role: "user", Content: prompt},
		},
	})
	s.recordUsage(modelUsage(snapshot{BotID: "console", Scene: SourceConsole}, SourceConsole, st.Model, res, err))
	if err != nil || res == nil {
		return
	}
	summary := strings.TrimSpace(res.Content)
	if summary == "" {
		return
	}
	if r := []rune(summary); len(r) > 2000 {
		summary = string(r[:2000])
	}
	// 先写入摘要，再删除被摘要覆盖的旧事件；即使删除失败，摘要也能生效。
	s.agentAppendEvent(id, agentEventSummary, map[string]any{
		"summary": summary, "covers": len(older),
	}, res.TotalTokens)
	lastID := older[len(older)-1].ID
	s.store.GORM().Where("session_id = ? AND id <= ?", id, lastID).Delete(&model.AgentEvent{})
}

// consoleCompressTranscript 把事件流拼成用于摘要的纯文本对话。
func consoleCompressTranscript(rows []model.AgentEvent) string {
	var b strings.Builder
	for _, row := range rows {
		var msg Message
		if err := json.Unmarshal([]byte(row.Payload), &msg); err != nil {
			continue
		}
		text := consoleTextOf(msg)
		if text == "" {
			continue
		}
		switch row.Kind {
		case agentEventUser:
			b.WriteString("用户：" + clip(text, 800) + "\n")
		case agentEventAssistant:
			b.WriteString("助手：" + clip(text, 800) + "\n")
		case agentEventTool:
			b.WriteString("工具结果：" + clip(strings.ReplaceAll(text, "\n", " "), 300) + "\n")
		}
	}
	return strings.TrimSpace(b.String())
}

// agentSessionTokens 返回会话累计 Token。
func (s *Service) agentSessionTokens(sessionID string) int {
	id := strings.TrimSpace(sessionID)
	if id == "" || s.store == nil {
		return 0
	}
	var sess model.AgentSession
	if err := s.store.GORM().Select("total_tokens").Where("id = ?", id).First(&sess).Error; err != nil {
		return 0
	}
	return sess.TotalTokens
}

// agentSummary 读取会话摘要文本。
func (s *Service) agentSummary(sessionID string) string {
	text, _ := s.agentSummaryOf(sessionID)
	return text
}

// agentLastTodos 取会话最近一次的待办快照，用于刷新页面后恢复面板。
func (s *Service) agentLastTodos(sessionID string) []ConsoleTodo {
	id := strings.TrimSpace(sessionID)
	if id == "" || s.store == nil {
		return nil
	}
	var row model.AgentEvent
	if err := s.store.GORM().Where("session_id = ? AND kind = ?", id, agentEventTodo).
		Order("id DESC").First(&row).Error; err != nil {
		return nil
	}
	var todos []ConsoleTodo
	_ = json.Unmarshal([]byte(row.Payload), &todos)
	return todos
}

// agentResetSession 清空某个会话的对话内容（保留会话记录并标记归档）。
func (s *Service) agentResetSession(sessionID string) {
	id := strings.TrimSpace(sessionID)
	if id == "" || s.store == nil {
		return
	}
	db := s.store.GORM()
	db.Where("session_id = ?", id).Delete(&model.AgentEvent{})
	db.Model(&model.AgentSession{}).Where("id = ?", id).Updates(map[string]any{
		"status": "archived", "updated_at": time.Now(),
	})
}

// agentSessionBrief 会话列表项。
type agentSessionBrief struct {
	ID           string    `json:"id"`
	Title        string    `json:"title"`
	Page         string    `json:"page"`
	Status       string    `json:"status"`
	Tokens       int       `json:"total_tokens"`
	MessageCount int       `json:"message_count"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// agentListSessions 列出会话，可按状态、页面与关键字筛选（侧栏使用）。
func (s *Service) agentListSessions(status, page, keyword string, limit int) []agentSessionBrief {
	if s.store == nil {
		return nil
	}
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	db := s.store.GORM().Model(&model.AgentSession{}).Where("scope = ?", agentScopeConsole)
	switch strings.TrimSpace(status) {
	case "active", "archived":
		db = db.Where("status = ?", strings.TrimSpace(status))
	case "all":
	default:
		db = db.Where("status = ?", "active")
	}
	if p := strings.TrimSpace(page); p != "" {
		db = db.Where("page = ?", p)
	}
	if kw := strings.TrimSpace(keyword); kw != "" {
		db = db.Where("title LIKE ?", "%"+kw+"%")
	}
	var rows []model.AgentSession
	if err := db.Order("updated_at DESC").Limit(limit).Find(&rows).Error; err != nil {
		return nil
	}
	out := make([]agentSessionBrief, 0, len(rows))
	for _, r := range rows {
		out = append(out, agentSessionBrief{
			ID: r.ID, Title: r.Title, Page: r.Page, Status: r.Status,
			Tokens: r.TotalTokens, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt,
		})
	}
	return out
}

// agentRenameSession 修改会话标题。
func (s *Service) agentRenameSession(sessionID, title string) error {
	id, title := strings.TrimSpace(sessionID), strings.TrimSpace(title)
	if id == "" {
		return errors.New("ai: 缺少会话 id")
	}
	if title == "" {
		return errors.New("ai: 标题不能为空")
	}
	if r := []rune(title); len(r) > 60 {
		title = string(r[:60])
	}
	if s.store == nil {
		return errors.New("ai: 存储未就绪")
	}
	return s.store.GORM().Model(&model.AgentSession{}).Where("id = ?", id).
		Updates(map[string]any{"title": title, "updated_at": time.Now()}).Error
}

// agentSetSessionStatus 归档 / 恢复会话。
func (s *Service) agentSetSessionStatus(sessionID, status string) error {
	id := strings.TrimSpace(sessionID)
	status = strings.TrimSpace(status)
	if id == "" {
		return errors.New("ai: 缺少会话 id")
	}
	if status != "active" && status != "archived" {
		return errors.New("ai: 状态只能是 active 或 archived")
	}
	if s.store == nil {
		return errors.New("ai: 存储未就绪")
	}
	return s.store.GORM().Model(&model.AgentSession{}).Where("id = ?", id).
		Updates(map[string]any{"status": status, "updated_at": time.Now()}).Error
}

// agentDeleteSession 彻底删除会话及其事件、检查点与产物。
func (s *Service) agentDeleteSession(sessionID string) error {
	id := strings.TrimSpace(sessionID)
	if id == "" {
		return errors.New("ai: 缺少会话 id")
	}
	if s.store == nil {
		return errors.New("ai: 存储未就绪")
	}
	db := s.store.GORM()
	db.Where("session_id = ?", id).Delete(&model.AgentEvent{})
	db.Where("session_id = ?", id).Delete(&model.AgentCheckpoint{})
	db.Where("session_id = ?", id).Delete(&model.AgentArtifact{})
	return db.Where("id = ?", id).Delete(&model.AgentSession{}).Error
}

// agentAddSessionTokens 累加会话级 token 用量。
func (s *Service) agentAddSessionTokens(sessionID string, prompt, completion, total int) {
	id := strings.TrimSpace(sessionID)
	if id == "" || s.store == nil {
		return
	}
	db := s.store.GORM()
	db.Model(&model.AgentSession{}).Where("id = ?", id).Updates(map[string]any{
		"prompt_tokens":     gorm.Expr("prompt_tokens + ?", prompt),
		"completion_tokens": gorm.Expr("completion_tokens + ?", completion),
		"total_tokens":      gorm.Expr("total_tokens + ?", total),
	})
}

// registerConsoleCancel 登记当前回合的取消函数，供「停止」接口中断。
func (s *Service) registerConsoleCancel(sessionID string, cancel context.CancelFunc) {
	s.consoleMu.Lock()
	defer s.consoleMu.Unlock()
	if s.consoleCancels == nil {
		s.consoleCancels = make(map[string]context.CancelFunc)
	}
	if old, ok := s.consoleCancels[sessionID]; ok {
		old()
	}
	s.consoleCancels[sessionID] = cancel
}

// unregisterConsoleCancel 回合结束后清理取消函数。
func (s *Service) unregisterConsoleCancel(sessionID string) {
	s.consoleMu.Lock()
	delete(s.consoleCancels, sessionID)
	s.consoleMu.Unlock()
}

// ConsoleStop 中断指定会话正在执行的回合；返回是否确有进行中的回合。
func (s *Service) ConsoleStop(sessionID string) bool {
	s.consoleMu.Lock()
	defer s.consoleMu.Unlock()
	cancel, ok := s.consoleCancels[strings.TrimSpace(sessionID)]
	if !ok {
		return false
	}
	cancel()
	delete(s.consoleCancels, strings.TrimSpace(sessionID))
	return true
}

// ConsoleSessions 返回后台助手会话列表（供侧栏，可按状态 / 页面 / 关键字筛选）。
func (s *Service) ConsoleSessions(status, page, keyword string, limit int) []agentSessionBrief {
	return s.agentListSessions(status, page, keyword, limit)
}

// ConsoleRenameSession 修改会话标题。
func (s *Service) ConsoleRenameSession(sessionID, title string) error {
	return s.agentRenameSession(sessionID, title)
}

// ConsoleArchiveSession 归档或恢复会话。
func (s *Service) ConsoleArchiveSession(sessionID, status string) error {
	return s.agentSetSessionStatus(sessionID, status)
}

// ConsoleDeleteSession 删除会话及其数据。
func (s *Service) ConsoleDeleteSession(sessionID string) error {
	return s.agentDeleteSession(sessionID)
}

// ConsoleTodos 返回会话最近一次待办快照。
func (s *Service) ConsoleTodos(sessionID string) []ConsoleTodo {
	return s.agentLastTodos(sessionID)
}
