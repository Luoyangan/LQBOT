package ai

import (
	"fmt"
	"testing"
)

// 长期记忆：称呼等身份修正应覆盖旧结论，且身份记忆不依赖关键词也必须被召回。
func TestLongMemoryIdentityUpdate(t *testing.T) {
	svc := newTestService(t)
	if err := svc.storeMemories("b1", "u1", []memoryDraft{
		{Kind: memoryKindProfile, Content: "用户希望被称为小明", Keywords: []string{"称呼", "小明"}},
	}, 50); err != nil {
		t.Fatalf("写入身份记忆失败: %v", err)
	}
	if err := svc.storeMemories("b1", "u1", []memoryDraft{
		{Kind: memoryKindProfile, Content: "用户希望被称为阿强", Keywords: []string{"称呼", "阿强"}},
	}, 50); err != nil {
		t.Fatalf("修正身份记忆失败: %v", err)
	}
	rows, total, err := svc.ListLongMemories("b1", "u1", "", 1, 20)
	if err != nil {
		t.Fatalf("查询失败: %v", err)
	}
	if total != 1 || rows[0].Content != "用户希望被称为阿强" {
		t.Fatalf("身份修正应覆盖旧结论，实际 total=%d content=%q", total, rows[0].Content)
	}
	// 无关提问也要带入身份记忆，否则模型不知道该怎么称呼用户
	if got := svc.RecallMemories("b1", "u1", "今天天气怎么样", 5); len(got) != 1 {
		t.Errorf("身份记忆应始终召回，实际召回 %d 条", len(got))
	}
}

// 长期记忆：敏感信息过滤、去重、召回匹配、容量淘汰与清空。
func TestLongMemoryStoreRecall(t *testing.T) {
	svc := newTestService(t)
	drafts := []memoryDraft{
		{Kind: memoryKindPreference, Content: "用户喜欢喝无糖可乐", Keywords: []string{"可乐", "无糖"}},
		{Kind: memoryKindProfile, Content: "用户的身份证号 110101199001011234", Keywords: []string{"身份证"}},
		{Kind: memoryKindHabit, Content: "用户通常晚上十一点后在线", Keywords: []string{"晚上", "在线"}},
	}
	if err := svc.storeMemories("b1", "u1", drafts, 50); err != nil {
		t.Fatalf("写入长期记忆失败: %v", err)
	}
	rows, total, err := svc.ListLongMemories("b1", "u1", "", 1, 20)
	if err != nil {
		t.Fatalf("查询失败: %v", err)
	}
	if total != 2 || len(rows) != 2 {
		t.Fatalf("敏感信息应被过滤，实际 total = %d", total)
	}
	// 后台搜索：按内容关键词 / 用户 ID 模糊匹配
	if _, n, _ := svc.ListLongMemories("b1", "u1", "无糖", 1, 20); n != 1 {
		t.Errorf("按内容关键词搜索应命中 1 条，实际 %d", n)
	}
	if _, n, _ := svc.ListLongMemories("b1", "", "u1", 1, 20); n != 2 {
		t.Errorf("按用户 ID 搜索应命中该用户全部记忆，实际 %d", n)
	}

	if got := svc.RecallMemories("b1", "u1", "帮我买瓶无糖可乐", 5); len(got) != 1 {
		t.Errorf("相关提问应召回 1 条，实际 %d", len(got))
	}
	if got := svc.RecallMemories("b1", "u1", "今天天气怎么样", 5); len(got) != 0 {
		t.Errorf("无关提问不应召回，实际 %d", len(got))
	}
	if got := svc.RecallMemories("b1", "u2", "无糖可乐", 5); len(got) != 0 {
		t.Errorf("不同用户记忆应隔离，实际 %d", len(got))
	}

	// 关键词重合视为同一记忆，只增强不重复新增
	if err := svc.storeMemories("b1", "u1", []memoryDraft{
		{Kind: memoryKindPreference, Content: "用户偏爱无糖饮品", Keywords: []string{"无糖"}},
	}, 50); err != nil {
		t.Fatalf("再次写入失败: %v", err)
	}
	if _, total, _ := svc.ListLongMemories("b1", "u1", "", 1, 20); total != 2 {
		t.Errorf("相同记忆不应重复，实际 total = %d", total)
	}

	// 容量上限：最多保留 5 条
	var many []memoryDraft
	for i := 0; i < 9; i++ {
		many = append(many, memoryDraft{
			Kind: memoryKindPreference, Content: fmt.Sprintf("偏好项目 %d", i),
			Keywords: []string{fmt.Sprintf("项目%d", i)},
		})
	}
	if err := svc.storeMemories("b1", "u1", many, 5); err != nil {
		t.Fatalf("批量写入失败: %v", err)
	}
	if _, total, _ := svc.ListLongMemories("b1", "u1", "", 1, 20); total > 5 {
		t.Errorf("超出上限未淘汰，实际 %d", total)
	}

	// 清空
	if n, err := svc.ClearLongMemories("b1", "u1"); err != nil || n == 0 {
		t.Fatalf("清空失败 deleted = %d, err = %v", n, err)
	}
	if _, total, _ := svc.ListLongMemories("b1", "u1", "", 1, 20); total != 0 {
		t.Errorf("清空后仍有 %d 条", total)
	}
	if _, err := svc.ClearLongMemories("", ""); err == nil {
		t.Error("缺少标识应拒绝清空")
	}
}

// 解析模型输出：容忍代码块包裹，忽略非法 JSON。
func TestParseMemoryDrafts(t *testing.T) {
	text := "```json\n[{\"kind\":\"preference\",\"content\":\"喜欢安静\",\"keywords\":[\"安静\"]}]\n```"
	if got := parseMemoryDrafts(text); len(got) != 1 || got[0].Content != "喜欢安静" {
		t.Errorf("解析失败: %+v", got)
	}
	if got := parseMemoryDrafts("没有可提取内容"); len(got) != 0 {
		t.Errorf("非法 JSON 应返回空: %+v", got)
	}
	// 模型只返回单个对象、且类型为中文时也应兼容
	got := parseMemoryDrafts("{\"kind\":\"身份\",\"content\":\"用户是一名老师\",\"keywords\":[\"老师\"]}")
	if len(got) != 1 || normalizeKind(got[0].Kind) != memoryKindProfile {
		t.Errorf("单对象/中文类型解析失败: %+v", got)
	}
}
