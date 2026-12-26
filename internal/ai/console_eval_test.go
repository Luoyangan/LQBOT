package ai

import "testing"

// TestConsoleRunStats 校验任务评估的落库与汇总计算。
func TestConsoleRunStats(t *testing.T) {
	svc := newTestService(t)
	svc.recordAgentRun("c1", "创建一个签到规则", "ok", true, 2, 3, 0, 100, 1200, true)
	svc.recordAgentRun("c2", "删除不存在的规则", "error", false, 1, 1, 1, 50, 300, false)

	stats, rows, err := svc.ConsoleRunStats(10)
	if err != nil {
		t.Fatalf("汇总失败: %v", err)
	}
	if len(rows) != 2 || stats.Total != 2 {
		t.Fatalf("记录数量异常: rows=%d total=%d", len(rows), stats.Total)
	}
	if stats.Success != 1 || stats.Errors != 1 || stats.SuccessRate != 0.5 {
		t.Fatalf("成功率统计异常: %+v", stats)
	}
	if stats.AvgRounds != 1.5 || stats.AvgTokens != 75 || stats.AvgDurationMS != 750 {
		t.Fatalf("均值统计异常: %+v", stats)
	}
	// 按时间倒序，最新的 c2 在前。
	if rows[0].Conversation != "c2" {
		t.Fatalf("明细顺序异常: %+v", rows)
	}
}
