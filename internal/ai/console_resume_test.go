package ai

import (
	"strings"
	"testing"
	"time"

	"lqbot/internal/model"
)

// TestConsoleResumePlan 校验续跑提示只包含未完成且有标题的待办。
func TestConsoleResumePlan(t *testing.T) {
	todos := []ConsoleTodo{
		{Step: 1, Title: "建表", Status: "done"},
		{Step: 2, Title: "写签到规则", Status: "in_progress"},
		{Step: 3, Title: " ", Status: "pending"},
	}
	plan := consoleResumePlan(todos)
	if !strings.Contains(plan, "续跑计划") || !strings.Contains(plan, "写签到规则") {
		t.Fatalf("续跑提示异常: %q", plan)
	}
	if strings.Contains(plan, "建表") {
		t.Fatalf("续跑提示不应包含已完成待办: %q", plan)
	}
	if consoleResumePlan([]ConsoleTodo{{Title: "已完成", Status: "done"}}) != "" {
		t.Fatal("全部完成时不应生成续跑提示")
	}
}

// TestConsoleResumableTodos 校验待办快照的恢复与过期。
func TestConsoleResumableTodos(t *testing.T) {
	svc := newTestService(t)
	sessionID := "resume-session"
	todos := []ConsoleTodo{{Step: 1, Title: "写签到规则", Status: "pending"}}
	svc.agentAppendEvent(sessionID, agentEventTodo, todos, 0)

	got := svc.consoleResumableTodos(sessionID)
	if len(got) != 1 || got[0].Title != "写签到规则" {
		t.Fatalf("未恢复待办: %+v", got)
	}

	// 超过有效期后不再恢复，避免旧计划干扰新话题。
	if err := svc.store.GORM().Model(&model.AgentEvent{}).
		Where("session_id = ? AND kind = ?", sessionID, agentEventTodo).
		Update("created_at", time.Now().Add(-13*time.Hour)).Error; err != nil {
		t.Fatalf("更新事件时间失败: %v", err)
	}
	if got := svc.consoleResumableTodos(sessionID); len(got) != 0 {
		t.Fatalf("过期计划不应恢复: %+v", got)
	}
}
