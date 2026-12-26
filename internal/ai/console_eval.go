package ai

import (
	"time"

	"lqbot/internal/model"
)

// ConsoleRunStats 任务评估汇总：成功率、平均轮次、平均 token 与耗时。
type ConsoleRunStats struct {
	Total         int     `json:"total"`
	Success       int     `json:"success"`
	SuccessRate   float64 `json:"success_rate"`
	AvgRounds     float64 `json:"avg_rounds"`
	AvgTokens     float64 `json:"avg_tokens"`
	AvgDurationMS float64 `json:"avg_duration_ms"`
	Errors        int     `json:"errors"`
}

// recordAgentRun 记录一次任务执行结果；失败只记日志，不影响主流程。
func (s *Service) recordAgentRun(conversation, goal, status string, success bool, rounds, toolCalls, failedTools, tokens int, durationMS int64, verified bool) {
	row := model.AgentRun{
		Conversation: conversation,
		Goal:         clip(goal, 160),
		Status:       status,
		Success:      success,
		Rounds:       rounds,
		ToolCalls:    toolCalls,
		FailedTools:  failedTools,
		Tokens:       tokens,
		DurationMS:   durationMS,
		Verified:     verified,
		CreatedAt:    time.Now(),
	}
	if err := s.store.GORM().Create(&row).Error; err != nil && s.log != nil {
		s.log.Warn("记录任务评估失败", "err", err)
	}
}

// ConsoleRunStats 最近任务评估汇总与明细。
func (s *Service) ConsoleRunStats(limit int) (ConsoleRunStats, []model.AgentRun, error) {
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	var rows []model.AgentRun
	if err := s.store.GORM().Order("id DESC").Limit(limit).Find(&rows).Error; err != nil {
		return ConsoleRunStats{}, nil, err
	}
	stats := ConsoleRunStats{Total: len(rows)}
	if len(rows) == 0 {
		return stats, rows, nil
	}
	var sumRounds, sumTokens, sumDuration int64
	for _, r := range rows {
		if r.Success {
			stats.Success++
		}
		if r.Status == "error" {
			stats.Errors++
		}
		sumRounds += int64(r.Rounds)
		sumTokens += int64(r.Tokens)
		sumDuration += r.DurationMS
	}
	n := float64(len(rows))
	stats.SuccessRate = float64(stats.Success) / n
	stats.AvgRounds = float64(sumRounds) / n
	stats.AvgTokens = float64(sumTokens) / n
	stats.AvgDurationMS = float64(sumDuration) / n
	return stats, rows, nil
}
