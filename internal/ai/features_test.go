package ai

import (
	"strings"
	"testing"
	"time"
)

func TestSelfCheckConvertsCommandButton(t *testing.T) {
	reply := "已为你准备好：\n[btn:enter|发送指令|command|/签到|green|all]"
	got := selfCheckReply(reply, "给我一个回车指令签到")
	if strings.Contains(got, "[btn:") {
		t.Fatalf("回车指令请求不应保留按钮：%q", got)
	}
	if !strings.Contains(got, "[cmd:/签到]") {
		t.Fatalf("应转换为回车指令：%q", got)
	}
}

func TestSelfCheckKeepsButtonWhenAsked(t *testing.T) {
	reply := "[btn:enter|发送指令|command|/签到|green|all]"
	got := selfCheckReply(reply, "给我一个签到按钮")
	if !strings.Contains(got, "[btn:") {
		t.Fatalf("用户明确要按钮时应保留按钮：%q", got)
	}
}

func TestSelfCheckDedupAndCleanup(t *testing.T) {
	reply := "[cmd:/签到] [cmd:/签到] [cmd:] [btn:broken] 结尾"
	got := selfCheckReply(reply, "随便聊聊")
	if strings.Count(got, "[cmd:/签到]") != 1 {
		t.Fatalf("重复指令应去重：%q", got)
	}
	if strings.Contains(got, "[cmd:]") || strings.Contains(got, "[btn:broken]") {
		t.Fatalf("残缺标记应清理：%q", got)
	}
}

func TestFilterBlockedWords(t *testing.T) {
	got := filterBlockedWords("这是广告内容，广告", []string{"广告"})
	if strings.Contains(got, "广告") || !strings.Contains(got, "**") {
		t.Fatalf("敏感词应被替换：%q", got)
	}
}

func TestKnowledgeBlock(t *testing.T) {
	s := &Service{}
	st := Settings{Knowledge: true, KnowledgeBase: "群规=禁止刷屏\n签到=发送 /签到\n# 注释行"}
	got := s.knowledgeBlock(st, "这个群规是什么？")
	if !strings.Contains(got, "禁止刷屏") {
		t.Fatalf("命中的知识条目应注入：%q", got)
	}
	if strings.Contains(got, "发送 /签到") {
		t.Fatalf("未命中的条目不应注入：%q", got)
	}
}

func TestWithinHours(t *testing.T) {
	at := func(h int) time.Time { return time.Date(2026, 1, 1, h, 0, 0, 0, time.Local) }
	if !withinHours("9-23", at(10)) || withinHours("9-23", at(3)) {
		t.Fatal("普通时段判断错误")
	}
	if !withinHours("22-6", at(23)) || !withinHours("22-6", at(5)) || withinHours("22-6", at(12)) {
		t.Fatal("跨零点时段判断错误")
	}
}

func TestAutoKeywords(t *testing.T) {
	kw := autoKeywords("用户喜欢喝冰美式咖啡")
	if len(kw) == 0 {
		t.Fatal("应至少生成一个关键词")
	}
}
