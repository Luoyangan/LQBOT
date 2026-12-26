package ai

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"lqbot/internal/chatlog"
	"lqbot/internal/model"
)

// 记忆会话聚合、消息查询与清空。
func TestMemorySessionsAndClear(t *testing.T) {
	svc := newTestService(t)
	db := svc.store.GORM()
	if err := db.AutoMigrate(&model.ChatMessage{}); err != nil {
		t.Fatalf("建表失败: %v", err)
	}
	now := time.Now()
	msgs := []model.ChatMessage{
		{BotID: "b1", Scene: "group", PeerID: "g1", Direction: "in", Content: "hi", CreatedAt: now},
		{BotID: "b1", Scene: "group", PeerID: "g1", Direction: "out", Content: "hello", CreatedAt: now},
		{BotID: "b1", Scene: "c2c", PeerID: "u1", Direction: "in", Content: "x", CreatedAt: now},
	}
	if err := db.Create(&msgs).Error; err != nil {
		t.Fatalf("写入消息失败: %v", err)
	}

	sessions, total, err := svc.MemorySessions(1, 10, "", "")
	if err != nil {
		t.Fatalf("查询记忆会话失败: %v", err)
	}
	if total != 2 || len(sessions) != 2 {
		t.Fatalf("会话总数 = %d, 返回 %d", total, len(sessions))
	}
	if _, n, _ := svc.MemorySessions(1, 10, "b1", ""); n != 2 {
		t.Errorf("按机器人过滤 = %d", n)
	}
	if _, n, _ := svc.MemorySessions(1, 10, "nope", ""); n != 0 {
		t.Errorf("未知机器人应为 0，实际 %d", n)
	}
	// 后台搜索：按会话 ID / 消息内容关键词模糊匹配
	if _, n, _ := svc.MemorySessions(1, 10, "", "u1"); n != 1 {
		t.Errorf("按会话 ID 搜索应命中 1 个会话，实际 %d", n)
	}
	if _, n, _ := svc.MemorySessions(1, 10, "", "hello"); n != 1 {
		t.Errorf("按内容关键词搜索应命中 g1 会话，实际 %d", n)
	}

	items, err := svc.MemoryMessages("b1", "group", "g1", 10)
	if err != nil || len(items) != 2 {
		t.Fatalf("会话消息 = %d, err = %v", len(items), err)
	}
	if _, err := svc.MemoryMessages("", "group", "g1", 10); err == nil {
		t.Error("缺少机器人标识应报错")
	}

	deleted, err := svc.ClearMemory("b1", "group", "g1")
	if err != nil || deleted != 2 {
		t.Fatalf("清空记忆 deleted = %d, err = %v", deleted, err)
	}
	// 清空短期记忆只记录上下文水位，聊天记录必须保留。
	var remain int64
	if err := db.Model(&model.ChatMessage{}).Count(&remain).Error; err != nil {
		t.Fatalf("统计聊天记录失败: %v", err)
	}
	if remain != 3 {
		t.Errorf("清空记忆后聊天记录应保留 3 条，实际 %d", remain)
	}
	if _, n, _ := svc.MemorySessions(1, 10, "", ""); n != 1 {
		t.Errorf("清空后剩余记忆会话 = %d", n)
	}
	if items, err := svc.MemoryMessages("b1", "group", "g1", 10); err != nil || len(items) != 0 {
		t.Errorf("清空后该会话上下文消息 = %d, err = %v", len(items), err)
	}
	// 清空后新产生的消息会重新进入上下文。
	if err := db.Create(&model.ChatMessage{BotID: "b1", Scene: "group", PeerID: "g1", Direction: "in", Content: "again", CreatedAt: now}).Error; err != nil {
		t.Fatalf("写入新消息失败: %v", err)
	}
	if items, err := svc.MemoryMessages("b1", "group", "g1", 10); err != nil || len(items) != 1 {
		t.Errorf("清空后新消息应进入上下文，实际 %d, err = %v", len(items), err)
	}
	if again, err := svc.ClearMemory("b1", "group", "g1"); err != nil || again != 1 {
		t.Errorf("再次清空应只隐藏新消息，deleted = %d, err = %v", again, err)
	}
	if _, err := svc.ClearMemory("", "", ""); err == nil {
		t.Error("缺少会话标识应拒绝清空")
	}
}

// 清空短期记忆后，AI 上下文不再读取旧消息，但聊天记录仍保留。
func TestHistoryRespectsClearMemory(t *testing.T) {
	svc := newTestService(t)
	db := svc.store.GORM()
	h, err := chatlog.New(svc.store, nil)
	if err != nil {
		t.Fatalf("初始化聊天历史失败: %v", err)
	}
	defer h.Close()
	svc.SetHistory(h)

	now := time.Now()
	msgs := []model.ChatMessage{
		{BotID: "b1", Scene: "group", PeerID: "g1", UserID: "u1", Direction: "in", Content: "第一句", CreatedAt: now.Add(-2 * time.Minute)},
		{BotID: "b1", Scene: "group", PeerID: "g1", Direction: "out", Content: "第一句回复", CreatedAt: now.Add(-time.Minute)},
	}
	if err := db.Create(&msgs).Error; err != nil {
		t.Fatalf("写入消息失败: %v", err)
	}
	snap := snapshot{BotID: "b1", Scene: "group", PeerID: "g1", UserID: "u1"}
	st := Settings{MemoryGroup: true, HistoryTurns: 8}
	if got := svc.historyMessages(snap, st, 8); len(got) != 2 {
		t.Fatalf("清空前上下文消息 = %d", len(got))
	}
	if _, err := svc.ClearMemory("b1", "group", "g1"); err != nil {
		t.Fatalf("清空记忆失败: %v", err)
	}
	if got := svc.historyMessages(snap, st, 8); len(got) != 0 {
		t.Errorf("清空后不应再带旧上下文，实际 %d 条", len(got))
	}
	if err := db.Create(&model.ChatMessage{BotID: "b1", Scene: "group", PeerID: "g1", UserID: "u1", Direction: "in", Content: "第二句", CreatedAt: time.Now()}).Error; err != nil {
		t.Fatalf("写入新消息失败: %v", err)
	}
	got := svc.historyMessages(snap, st, 8)
	if len(got) != 1 || !strings.Contains(fmt.Sprint(got[0].Content), "第二句") {
		t.Errorf("清空后新消息应重新进入上下文，实际 %+v", got)
	}
	var remain int64
	if err := db.Model(&model.ChatMessage{}).Count(&remain).Error; err != nil {
		t.Fatalf("统计聊天记录失败: %v", err)
	}
	if remain != 3 {
		t.Errorf("聊天记录应保留 3 条，实际 %d", remain)
	}
}

// 调用记录分页。
func TestUsageRecordsPaging(t *testing.T) {
	svc := newTestService(t)
	db := svc.store.GORM()
	for i := 0; i < 25; i++ {
		row := model.AIUsage{Source: SourceAuto, Scene: "group", BotID: "b1", Model: "m", OK: true}
		if err := db.Create(&row).Error; err != nil {
			t.Fatalf("写入用量失败: %v", err)
		}
	}
	items, total, err := svc.UsageRecords(2, 10)
	if err != nil {
		t.Fatalf("分页查询失败: %v", err)
	}
	if total != 25 || len(items) != 10 {
		t.Fatalf("total = %d, 第 2 页 %d 条", total, len(items))
	}
	if _, total, _ := svc.UsageRecords(3, 10); total != 25 {
		t.Errorf("遇到末页 total = %d", total)
	}
}
