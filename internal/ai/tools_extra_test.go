package ai

import (
	"context"
	"strings"
	"testing"

	"lqbot/internal/accounts"
	"lqbot/internal/event"
)

func TestMediaMarker(t *testing.T) {
	cases := []struct {
		kind, source, want string
		wantErr            bool
	}{
		{"image", "12", "[img:media://12]", false},
		{"voice", "media://8", "[voice:media://8]", false},
		{"file", "https://example.com/a.pdf", "[file:https://example.com/a.pdf]", false},
		{"video", "ftp://example.com/a.mp4", "", true},
		{"image", "javascript:alert(1)", "", true},
		{"sticker", "1", "", true},
		// 清单整行照抄：链接后面带文件名说明，必须只取干净的 token
		{"image", "猫.png → qqbot-media://image/v1/abcDEF_123", "[img:qqbot-media://image/v1/abcDEF_123]", false},
		{"image", "qqbot-media://image/v1/abcDEF_123:猫.png（已发过）", "[img:qqbot-media://image/v1/abcDEF_123]", false},
		{"image", "qqbot-media://", "", true},
	}
	for _, c := range cases {
		got, err := mediaMarker(c.kind, c.source)
		if c.wantErr {
			if err == nil {
				t.Fatalf("mediaMarker(%q,%q) 期望失败，实际得到 %q", c.kind, c.source, got)
			}
			continue
		}
		if err != nil {
			t.Fatalf("mediaMarker(%q,%q) 失败：%v", c.kind, c.source, err)
		}
		if got != c.want {
			t.Fatalf("mediaMarker(%q,%q)=%q，期望 %q", c.kind, c.source, got, c.want)
		}
	}
}

func TestSendMediaSeparateRouting(t *testing.T) {
	svc := &Service{}
	env := &ToolEnv{BotID: "bot", Scene: event.SceneGroup, PeerID: "g1", UserID: "u1"}
	attachments := make([]string, 0, toolAttachMax)
	separate := make([]string, 0, toolSeparateMax)
	call := ToolCall{Function: ToolFunction{
		Name: toolSendMedia, Arguments: `{"kind":"image","source":"https://example.com/a.png","separate":true}`,
	}}
	if out, ok := svc.runCapabilityTool(context.Background(), call, env, &attachments, &separate); !ok ||
		!strings.Contains(out, "单独消息") {
		t.Fatalf("单独发送结果异常：ok=%v out=%q", ok, out)
	}
	if len(separate) != 1 || len(attachments) != 0 || separate[0] != "[img:https://example.com/a.png]" {
		t.Fatalf("应进入独立媒体队列：separate=%v attachments=%v", separate, attachments)
	}
	// 默认仍合并进本次回复
	call.Function.Arguments = `{"kind":"image","source":"https://example.com/b.png"}`
	if _, ok := svc.runCapabilityTool(context.Background(), call, env, &attachments, &separate); !ok {
		t.Fatal("合并发送失败")
	}
	if len(attachments) != 1 || len(separate) != 1 {
		t.Fatalf("默认应合并进回复：separate=%v attachments=%v", separate, attachments)
	}
}

func TestMergeAttachments(t *testing.T) {
	content, ok := mergeAttachments("给你图", []string{"[img:media://1]", "[voice:media://2]"})
	if !ok {
		t.Fatal("有附件时应返回 true")
	}
	if !strings.Contains(content, "给你图") || !strings.Contains(content, "[img:media://1]") {
		t.Fatalf("合并结果异常：%q", content)
	}
	if _, ok := mergeAttachments("纯文本", nil); ok {
		t.Fatal("无附件时应返回 false")
	}
}

func TestIsAIButton(t *testing.T) {
	cases := []struct {
		ev   *event.Event
		want bool
	}{
		{&event.Event{Kind: event.KindButton, ButtonID: "ai:more"}, true},
		{&event.Event{Kind: event.KindButton, ButtonID: "AI:More"}, true},
		{&event.Event{Kind: event.KindButton, ButtonID: "rule:1"}, false},
		{&event.Event{Kind: event.KindInteraction, InteractionType: 11, ButtonID: "ai:x"}, true},
		{&event.Event{Kind: event.KindInteraction, InteractionType: 12, ButtonID: "ai:x"}, false},
		{&event.Event{Kind: event.KindMessage, ButtonID: "ai:x"}, false},
	}
	for i, c := range cases {
		if got := isAIButton(c.ev); got != c.want {
			t.Fatalf("case %d: isAIButton=%v，期望 %v", i, got, c.want)
		}
	}
}

func TestCallbackDedup(t *testing.T) {
	key := "bot|event-dedup"
	if !firstCallback(key) {
		t.Fatal("首次回调应放行")
	}
	if firstCallback(key) {
		t.Fatal("重复回调应被拦截")
	}
	if !firstCallback("bot|other") {
		t.Fatal("不同回调应放行")
	}
}

func TestHasMediaKeyword(t *testing.T) {
	if !hasMediaKeyword("发张猫猫图") {
		t.Fatal("应命中媒体关键词")
	}
	if hasMediaKeyword("今天天气怎么样") {
		t.Fatal("不应命中媒体关键词")
	}
}

func TestRunAvatarQuery(t *testing.T) {
	svc := &Service{}
	svc.SetTools(ToolDeps{BotInfo: func(string) *event.BotBrief {
		return &event.BotBrief{AppID: "10001"}
	}})
	got := svc.runAvatarQuery(&ToolEnv{BotID: "bot", Scene: event.SceneGroup, UserID: "U9"}, "")
	if !strings.Contains(got, "https://q.qlogo.cn/qqapp/10001/U9/640") {
		t.Fatalf("头像链接错误：%q", got)
	}
	got = svc.runAvatarQuery(&ToolEnv{BotID: "bot", Scene: event.SceneC2C, UserID: "U1"}, "U2")
	if !strings.Contains(got, "/10001/U2/640") {
		t.Fatalf("指定成员头像链接错误：%q", got)
	}
	if got := svc.runAvatarQuery(&ToolEnv{BotID: "bot", Scene: event.SceneChannel, UserID: "U1"}, ""); !strings.Contains(got, "暂不支持") {
		t.Fatalf("频道应不支持头像链接：%q", got)
	}
}

func TestRunProfileRefreshGuards(t *testing.T) {
	svc := &Service{}
	if got := svc.runProfileRefresh(context.Background(), &ToolEnv{Scene: event.SceneC2C}, ""); !strings.Contains(got, "仅群聊") {
		t.Fatalf("单聊应拒绝刷新群资料：%q", got)
	}
	if got := svc.runProfileRefresh(context.Background(),
		&ToolEnv{BotID: "bot", Scene: event.SceneGroup, PeerID: "g1"}, ""); !strings.Contains(got, "不支持") {
		t.Fatalf("未注入群信息通道时应返回原因：%q", got)
	}
}

func TestCapabilityToolOrder(t *testing.T) {
	st := Settings{Tools: true}
	first := toolNames((&Service{}).capabilityTools(st))
	second := toolNames((&Service{}).capabilityTools(st))
	if strings.Join(first, ",") != strings.Join(second, ",") {
		t.Fatalf("工具顺序不稳定：%v vs %v", first, second)
	}
	if len(first) == 0 || first[0] != toolSendMedia {
		t.Fatalf("工具顺序异常：%v", first)
	}
	withDeps := &Service{deps: ToolDeps{
		GroupAdmin:   func(string) (accounts.GroupAdmin, error) { return nil, nil },
		GroupManager: func(string) (accounts.GroupManager, error) { return nil, nil },
	}}
	full := toolNames(withDeps.capabilityTools(st))
	if !containsName(full, toolGroupManage) || !containsName(full, toolGroupQuery) {
		t.Fatalf("注入群管理依赖后应下发对应工具：%v", full)
	}
}

func TestRunHTTPRejectsScheme(t *testing.T) {
	s := &Service{}
	out := s.runHTTP(context.Background(), `{"url":"ftp://example.com/x"}`)
	if !strings.Contains(out, "http") {
		t.Fatalf("应拒绝非 http(s) 协议，实际：%q", out)
	}
}

func TestQueryDatabaseWithoutDep(t *testing.T) {
	s := &Service{}
	out := s.runQueryDatabase(&ToolEnv{BotID: "b1"}, `{"table":"t"}`)
	if !strings.Contains(out, "未接入") {
		t.Fatalf("未注入数据表时应提示未接入，实际：%q", out)
	}
}

func containsName(names []string, target string) bool {
	for _, n := range names {
		if n == target {
			return true
		}
	}
	return false
}

func toolNames(tools []Tool) []string {
	out := make([]string, 0, len(tools))
	for _, t := range tools {
		out = append(out, t.Function.Name)
	}
	return out
}
