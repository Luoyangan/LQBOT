package ai

import (
	"strings"
	"time"

	"lqbot/internal/model"
)

// consoleResumeMaxAge 待办快照的有效期：超过该时间视为上个任务已过期，
// 避免用户隔天开新话题时被旧计划干扰。
const consoleResumeMaxAge = 12 * time.Hour

// consoleResumableTodos 取可用于断点续跑的待办：最近一次快照、仍有未完成项且未过期。
func (s *Service) consoleResumableTodos(sessionID string) []ConsoleTodo {
	todos := s.agentLastTodos(sessionID)
	if len(todos) == 0 || !consoleHasPendingTodos(todos) {
		return nil
	}
	id := strings.TrimSpace(sessionID)
	if id == "" || s.store == nil {
		return nil
	}
	var row model.AgentEvent
	if err := s.store.GORM().Where("session_id = ? AND kind = ?", id, agentEventTodo).
		Order("id DESC").First(&row).Error; err != nil {
		return nil
	}
	if time.Since(row.CreatedAt) > consoleResumeMaxAge {
		return nil
	}
	return todos
}

// consoleResumePlan 生成续跑提示：把未完成待办回填给模型，要求接着推进而不是重来。
func consoleResumePlan(todos []ConsoleTodo) string {
	if len(todos) == 0 || !consoleHasPendingTodos(todos) {
		return ""
	}
	var b strings.Builder
	b.WriteString("【续跑计划】上次任务尚未完成，待办如下。请接着推进，不要重复已完成步骤：")
	for _, it := range todos {
		title := strings.TrimSpace(it.Title)
		status := strings.TrimSpace(it.Status)
		if title == "" || status == "done" {
			continue
		}
		b.WriteString("\n- [" + status + "] " + title)
	}
	return b.String()
}
