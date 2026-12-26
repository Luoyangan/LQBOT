package ai

import (
	"strings"
	"testing"
)

// TestConsoleToolResultFailed 校验工具失败识别只认前缀，避免正文误判。
func TestConsoleToolResultFailed(t *testing.T) {
	if !consoleToolResultFailed("查询失败：参数不是合法 JSON。") {
		t.Fatal("查询失败应识别为失败")
	}
	if !consoleToolResultFailed("参数校验未通过：缺少必填字段 id") {
		t.Fatal("参数校验失败应识别为失败")
	}
	if consoleToolResultFailed("查询结果：0 条，日志中出现错误") {
		t.Fatal("正文包含错误字样不应误判")
	}
}

// TestConsoleTrimToolHistory 校验只保留最近工具结果原文，较早内容被截短。
func TestConsoleTrimToolHistory(t *testing.T) {
	msgs := make([]Message, 0, 12)
	for i := 0; i < 12; i++ {
		msgs = append(msgs, Message{Role: "tool", Content: strings.Repeat("规", 1200)})
	}
	consoleTrimToolHistory(msgs)

	old := []rune(msgs[0].Content.(string))
	if len(old) >= 1200 {
		t.Fatalf("较早工具结果应被截短，实际长度 %d", len(old))
	}
	recent := []rune(msgs[len(msgs)-1].Content.(string))
	if len(recent) != 1200 {
		t.Fatalf("最近工具结果不应被截短，实际长度 %d", len(recent))
	}
}
