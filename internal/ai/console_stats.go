package ai

import (
	"time"

	"lqbot/internal/model"
)

// ConsoleUsage 后台助手的独立用量统计（与机器人 AI 用量分离，来源固定为 console）。
type ConsoleUsage struct {
	Requests         int64  `json:"requests"`
	OK               int64  `json:"ok"`
	Failed           int64  `json:"failed"`
	PromptTokens     int64  `json:"prompt_tokens"`
	CompletionTokens int64  `json:"completion_tokens"`
	TotalTokens      int64  `json:"total_tokens"`
	TodayRequests    int64  `json:"today_requests"`
	TodayTokens      int64  `json:"today_tokens"`
	WeekRequests     int64  `json:"week_requests"`
	WeekTokens       int64  `json:"week_tokens"`
	AvgLatencyMS     int64  `json:"avg_latency_ms"`
	LastAt           string `json:"last_at"` // 最近一次调用时间（本地格式化），无记录为空
}

const consoleUsageAggSelect = "COUNT(*) AS requests, " +
	"COALESCE(SUM(ok), 0) AS ok, " +
	"COALESCE(SUM(prompt_tokens), 0) AS prompt_tokens, " +
	"COALESCE(SUM(completion_tokens), 0) AS completion_tokens, " +
	"COALESCE(SUM(total_tokens), 0) AS total_tokens, " +
	"COALESCE(AVG(latency_ms), 0) AS avg_latency_ms"

type consoleUsageAgg struct {
	Requests         int64
	OK               int64
	PromptTokens     int64
	CompletionTokens int64
	TotalTokens      int64
	AvgLatencyMS     float64
}

// consoleAggregate 按时间范围聚合用量；since 为零值表示全部。
func (s *Service) consoleAggregate(since time.Time) (consoleUsageAgg, error) {
	var agg consoleUsageAgg
	if s.store == nil {
		return agg, nil
	}
	db := s.store.GORM().Model(&model.AIUsage{}).Where("source = ?", SourceConsole)
	if !since.IsZero() {
		db = db.Where("created_at >= ?", since)
	}
	err := db.Select(consoleUsageAggSelect).Scan(&agg).Error
	return agg, err
}

// ConsoleUsage 统计后台助手自身的 Token 用量，供悬浮窗「统计」面板展示。
func (s *Service) ConsoleUsage() (ConsoleUsage, error) {
	var out ConsoleUsage
	total, err := s.consoleAggregate(time.Time{})
	if err != nil {
		return out, err
	}
	now := time.Now()
	day := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	today, err := s.consoleAggregate(day)
	if err != nil {
		return out, err
	}
	week, err := s.consoleAggregate(now.AddDate(0, 0, -7))
	if err != nil {
		return out, err
	}
	out.Requests = total.Requests
	out.OK = total.OK
	out.Failed = total.Requests - total.OK
	out.PromptTokens = total.PromptTokens
	out.CompletionTokens = total.CompletionTokens
	out.TotalTokens = total.TotalTokens
	out.AvgLatencyMS = int64(total.AvgLatencyMS)
	out.TodayRequests = today.Requests
	out.TodayTokens = today.TotalTokens
	out.WeekRequests = week.Requests
	out.WeekTokens = week.TotalTokens
	if s.store != nil {
		var last model.AIUsage
		if err := s.store.GORM().Where("source = ?", SourceConsole).Order("id DESC").First(&last).Error; err == nil {
			out.LastAt = last.CreatedAt.Format("2006-01-02 15:04")
		}
	}
	return out, nil
}
