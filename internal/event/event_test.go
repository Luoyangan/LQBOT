package event

import (
	"log/slog"
	"strings"
	"testing"
)

func TestValidateSuggestPrompts(t *testing.T) {
	// 正常：去首尾空白并按原顺序保留
	got, err := ValidateSuggestPrompts([]SuggestPrompt{{Text: " 继续聊聊 "}, {Text: "看看天气"}})
	if err != nil {
		t.Fatalf("合法自动建议不应报错: %v", err)
	}
	if len(got) != 2 || got[0].Text != "继续聊聊" || got[1].Text != "看看天气" {
		t.Fatalf("规范化结果 = %+v", got)
	}
	// 空输入合法
	if out, err := ValidateSuggestPrompts(nil); err != nil || out != nil {
		t.Fatalf("空自动建议应返回 nil, nil；得到 %v, %v", out, err)
	}
	// 边界：3 条且每条 20 个汉字合法
	max := strings.Repeat("字", MaxSuggestPromptRunes)
	okList := []SuggestPrompt{{Text: max}, {Text: max}, {Text: max}}
	if out, err := ValidateSuggestPrompts(okList); err != nil || len(out) != 3 {
		t.Fatalf("边界值应合法: out=%v err=%v", out, err)
	}
	// 非法：超过 3 条、空内容、超过 20 字
	bad := []struct {
		name string
		in   []SuggestPrompt
	}{
		{"超过 3 条", []SuggestPrompt{{Text: "a"}, {Text: "b"}, {Text: "c"}, {Text: "d"}}},
		{"空内容", []SuggestPrompt{{Text: "  "}}},
		{"超过 20 字", []SuggestPrompt{{Text: strings.Repeat("字", MaxSuggestPromptRunes+1)}}},
	}
	for _, c := range bad {
		if _, err := ValidateSuggestPrompts(c.in); err == nil {
			t.Fatalf("%s: 应返回校验错误", c.name)
		}
	}
}

func TestDispatchFanOut(t *testing.T) {
	d := NewDispatcher(slog.Default())
	var order []string
	d.AddHandler(func(ev *Event) { order = append(order, "a:"+ev.EventName) })
	d.AddHandler(func(ev *Event) { order = append(order, "b:"+ev.EventName) })

	d.Dispatch(&Event{EventName: "GROUP_AT_MESSAGE_CREATE", BotID: "bot_1"})
	if len(order) != 2 || order[0] != "a:GROUP_AT_MESSAGE_CREATE" || order[1] != "b:GROUP_AT_MESSAGE_CREATE" {
		t.Fatalf("分发顺序 = %v", order)
	}
}

func TestDispatchPanicIsolated(t *testing.T) {
	d := NewDispatcher(slog.Default())
	called := false
	d.AddHandler(func(*Event) { panic("boom") })
	d.AddHandler(func(*Event) { called = true })

	d.Dispatch(&Event{EventName: "T"})
	if !called {
		t.Fatal("panic 后续处理器应继续执行")
	}
}

func TestDispatchSetsReceivedAt(t *testing.T) {
	d := NewDispatcher(slog.Default())
	var got *Event
	d.AddHandler(func(ev *Event) { got = ev })
	d.Dispatch(&Event{})
	if got == nil || got.ReceivedAt.IsZero() {
		t.Fatalf("ReceivedAt 未填充: %+v", got)
	}
}

func TestNormalizeContent(t *testing.T) {
	cases := []struct {
		name     string
		prefixes string
		content  string
		want     string
	}{
		{"平台指令面板默认带斜杠", "/", "/帮助", "帮助"},
		{"斜杠后再带空白", "/", "/  帮助  ", "帮助"},
		{"@ 后的 U+2005 分隔符", "/", "\u2005帮助", "帮助"},
		{"全角空格与不换行空格", "/", "\u3000\u00a0帮助\u200b", "帮助"},
		{"多个前缀", "/,!,.,#", "#帮助", "帮助"},
		{"多字符前缀", "!!", "!!帮助", "帮助"},
		{"未命中前缀只去空白", "/", "@机器人 帮助", "@机器人 帮助"},
		{"前缀为空不剥离", "", "/帮助", "/帮助"},
		{"本身就是斜杠", "/", "/", ""},
		{"全角逗号分隔前缀", "/，！", "！帮助", "帮助"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ev := &Event{Kind: KindMessage, Content: c.content}
			NormalizeContent(ev, c.prefixes)
			if ev.Content != c.want {
				t.Fatalf("Content = %q, want %q", ev.Content, c.want)
			}
			// 重复调用必须幂等（不得二次剥离）
			NormalizeContent(ev, c.prefixes)
			if ev.Content != c.want {
				t.Fatalf("重复归一后 Content = %q, want %q", ev.Content, c.want)
			}
		})
	}
}

func TestNormalizeContentKeepsRawAndSkipsNonMessage(t *testing.T) {
	ev := &Event{Kind: KindMessage, Content: " /帮助 "}
	NormalizeContent(ev, "/")
	if ev.ContentRaw != "/帮助" {
		t.Fatalf("ContentRaw = %q, want %q", ev.ContentRaw, "/帮助")
	}

	// 非消息类事件不参与前缀剥离
	btn := &Event{Kind: KindButton, Content: "/帮助"}
	NormalizeContent(btn, "/")
	if btn.Content != "/帮助" || btn.ContentRaw != "" {
		t.Fatalf("按钮事件不应被归一: content=%q raw=%q", btn.Content, btn.ContentRaw)
	}
}

func TestNormalizeContentWithPresetRaw(t *testing.T) {
	// openapi 适配器解析时预设 ContentRaw（含 @ 标签原文），归一化不得因此跳过
	// 前缀剥离，也不得覆盖适配器写入的原文。
	ev := &Event{Kind: KindMessage, Content: "/帮助", ContentRaw: "<@!123>/帮助"}
	NormalizeContent(ev, "/")
	if ev.Content != "帮助" {
		t.Fatalf("Content = %q, want %q（预设 ContentRaw 不应跳过前缀剥离）", ev.Content, "帮助")
	}
	if ev.ContentRaw != "<@!123>/帮助" {
		t.Fatalf("ContentRaw = %q, want 保留适配器原文", ev.ContentRaw)
	}
	// 重复调用幂等
	NormalizeContent(ev, "/")
	if ev.Content != "帮助" {
		t.Fatalf("重复归一后 Content = %q, want %q", ev.Content, "帮助")
	}
}
