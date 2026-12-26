package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"lqbot/internal/accounts"
	"lqbot/internal/chatlog"
	"lqbot/internal/config"
	"lqbot/internal/event"
	"lqbot/internal/model"
	"lqbot/internal/storage"
)

func newTestService(t *testing.T) *Service {
	t.Helper()
	raw, err := storage.New(storage.DriverSQLite, "file:"+filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("打开测试数据库失败: %v", err)
	}
	t.Cleanup(func() { _ = raw.Close() })
	db, ok := raw.(storage.SQLStore)
	if !ok {
		t.Fatalf("测试存储不是 SQLStore")
	}
	cfg, err := config.New(db)
	if err != nil {
		t.Fatalf("初始化配置失败: %v", err)
	}
	box, err := accounts.NewSecretBox("0123456789abcdef0123456789abcdef")
	if err != nil {
		t.Fatalf("初始化密钥失败: %v", err)
	}
	svc, err := New(db, cfg, box, nil)
	if err != nil {
		t.Fatalf("初始化 AI 服务失败: %v", err)
	}
	svc.SetAllowLoopback(true)
	return svc
}

func TestChatOpenAICompatible(t *testing.T) {
	var gotAuth string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		if r.URL.Path != "/chat/completions" {
			t.Errorf("请求路径 = %s", r.URL.Path)
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("解析请求失败: %v", err)
		}
		if body["model"] != "test-model" {
			t.Errorf("model = %v", body["model"])
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"model":   "test-model",
			"choices": []any{map[string]any{"message": map[string]any{"role": "assistant", "content": "你好，我是测试助手"}}},
			"usage":   map[string]any{"prompt_tokens": 8, "completion_tokens": 5, "total_tokens": 13},
		})
	}))
	defer server.Close()

	svc := newTestService(t)
	cfg := svc.cfg
	if err := cfg.Set(config.GroupAI, config.KeyAIBaseURL, server.URL, "test"); err != nil {
		t.Fatal(err)
	}
	if err := cfg.Set(config.GroupAI, config.KeyAIModel, "test-model", "test"); err != nil {
		t.Fatal(err)
	}
	if err := cfg.Set(config.GroupAI, config.KeyAITemperature, "0.5", "test"); err != nil {
		t.Fatal(err)
	}
	if err := cfg.Set(config.GroupAI, config.KeyAIMaxTokens, "100", "test"); err != nil {
		t.Fatal(err)
	}
	if err := cfg.Set(config.GroupAI, config.KeyAITimeoutMS, "30000", "test"); err != nil {
		t.Fatal(err)
	}
	enc, err := svc.box.Encrypt("sk-test-secret")
	if err != nil {
		t.Fatal(err)
	}
	if err := cfg.Set(config.GroupAI, config.KeyAIAPIKey, enc, "test"); err != nil {
		t.Fatal(err)
	}

	res, err := svc.Chat(context.Background(), ChatRequest{
		Messages: []Message{{Role: "user", Content: "你好"}},
	})
	if err != nil {
		t.Fatalf("调用失败: %v", err)
	}
	if gotAuth != "Bearer sk-test-secret" {
		t.Errorf("Authorization = %q", gotAuth)
	}
	if res.Content != "你好，我是测试助手" {
		t.Errorf("回复 = %q", res.Content)
	}
	if res.TotalTokens != 13 || res.PromptTokens != 8 || res.CompletionTokens != 5 {
		t.Errorf("token 统计 = %+v", res)
	}
}

func TestSaveAndAdminView(t *testing.T) {
	svc := newTestService(t)
	in := Settings{
		Enabled: true, BaseURL: "https://api.deepseek.com/v1", APIKey: "sk-abcdefghijk",
		Model: "deepseek-chat", SystemPrompt: "你是助手", Temperature: 0.7,
		MaxTokens: 1024, HistoryTurns: 8, TriggerMode: TriggerAt, TriggerPrefix: "ai",
		RateLimitPerMin: 5, ReplyMaxChars: 2000, TimeoutMS: 60000, StreamC2C: true,
		Vision: true, VisionMax: 4, ReplyMarkdown: true, RichReply: true,
		ReplyAtSender: true, CommandPrefix: "/",
		Commands:       map[string]string{"翻译": "把下面的内容翻译成中文：{args}"},
		GroupWhitelist: []string{"g1", "g2"}, UserBlacklist: []string{"u1"},
		BotWhitelist: []string{"bot_1"}, BotBlacklist: []string{"bot_2"},
		MemoryC2C: true, MemoryGroup: true, MemoryGroupUser: true,
	}
	if err := svc.Save(in); err != nil {
		t.Fatalf("保存失败: %v", err)
	}
	view, err := svc.AdminView()
	if err != nil {
		t.Fatalf("读取视图失败: %v", err)
	}
	if !view.Enabled || !view.APIKeySet {
		t.Errorf("视图状态 = %+v", view)
	}
	if view.APIKeyMask != "sk-a****hijk" {
		t.Errorf("掩码 = %q", view.APIKeyMask)
	}
	if len(view.GroupWhitelist) != 2 || view.GroupWhitelist[0] != "g1" {
		t.Errorf("白名单 = %v", view.GroupWhitelist)
	}
	got, err := svc.Settings()
	if err != nil {
		t.Fatalf("读取配置失败: %v", err)
	}
	if got.APIKey != "sk-abcdefghijk" {
		t.Errorf("解密后 API Key = %q", got.APIKey)
	}
	if got.Commands["翻译"] == "" || !got.Vision || got.VisionMax != 4 || !got.RichReply {
		t.Errorf("新增配置未生效: %+v", got)
	}
	if len(got.BotWhitelist) != 1 || got.BotWhitelist[0] != "bot_1" || len(got.BotBlacklist) != 1 {
		t.Errorf("机器人接入名单 = %v / %v", got.BotWhitelist, got.BotBlacklist)
	}
	if !got.MemoryC2C || !got.MemoryGroup || !got.MemoryGroupUser {
		t.Errorf("记忆配置未生效: %+v", got)
	}
	if err := svc.Save(Settings{BaseURL: "ftp://bad", TriggerMode: TriggerAt, Temperature: 0.7,
		MaxTokens: 1024, VisionMax: 4, ReplyMaxChars: 2000, TimeoutMS: 60000}); err == nil {
		t.Error("非法协议应当被拒绝")
	}
	if err := svc.Save(Settings{BaseURL: "https://api.deepseek.com/v1", TriggerMode: TriggerAt,
		Temperature: 0.7, MaxTokens: 1024, VisionMax: 4, ReplyMaxChars: 2000,
		TimeoutMS: 60000, CommandPrefix: "/",
		Commands: map[string]string{"翻译": "把下面的内容翻译成中文：{args}"}}); err != nil {
		t.Errorf("合法配置应当保存成功: %v", err)
	}
	if err := svc.Save(Settings{BaseURL: "https://api.deepseek.com/v1", TriggerMode: TriggerAt,
		Temperature: 0.7, MaxTokens: 1024, VisionMax: 12, ReplyMaxChars: 2000,
		TimeoutMS: 60000, CommandPrefix: "/"}); err == nil {
		t.Error("图片数超限应当被拒绝")
	}
}

func TestMatchCommand(t *testing.T) {
	st := Settings{
		CommandPrefix: "/",
		Commands:      map[string]string{"翻译": "把下面的内容翻译成中文：{args}", "帮助": "介绍你的能力"},
	}
	if got, ok := matchCommand(st, "/翻译 你好世界"); !ok || got != "把下面的内容翻译成中文：你好世界" {
		t.Errorf("翻译指令 = %q, %v", got, ok)
	}
	if got, ok := matchCommand(st, "/帮助"); !ok || got != "介绍你的能力" {
		t.Errorf("帮助指令 = %q, %v", got, ok)
	}
	if _, ok := matchCommand(st, "/未知 abc"); ok {
		t.Error("未配置的指令不应命中")
	}
	if _, ok := matchCommand(st, "翻译 你好"); ok {
		t.Error("缺少前缀不应命中")
	}
	if st2 := (Settings{CommandPrefix: "/"}); len(st2.Commands) != 0 {
		t.Error("空指令表不应命中")
	}
}

func TestVisionContentAndReply(t *testing.T) {
	imgs := []ContentPart{
		{Type: "image_url", ImageURL: &ImageURL{URL: "https://cdn.example.com/a.png"}},
		{Type: "image_url", ImageURL: &ImageURL{URL: "https://cdn.example.com/b.png"}},
	}
	content := userContent("看图说话", imgs, nil)
	parts, ok := content.([]ContentPart)
	if !ok || len(parts) != 3 {
		t.Fatalf("多模态内容 = %#v", content)
	}
	if parts[0].Type != "text" || parts[1].ImageURL == nil || parts[1].ImageURL.URL != imgs[0].ImageURL.URL {
		t.Errorf("分片内容 = %+v", parts)
	}
	if got, ok := userContent("纯文本", nil, nil).(string); !ok || got != "纯文本" {
		t.Errorf("纯文本内容 = %#v", userContent("纯文本", nil, nil))
	}

	snap := snapshot{BotID: "bot1", Scene: "group", PeerID: "g1", UserID: "u1", MsgID: "m1"}
	r := buildReply(snap, "你好 [img:https://cdn.example.com/x.png] [at:u2]", outboundOptions{Markdown: true, Rich: true, AtSender: true})
	if r == nil || r.Markdown == "" || len(r.Segments) == 0 {
		t.Fatalf("Markdown 回复未构造: %+v", r)
	}
	first := r.Segments[0]
	if first.Type != "at" || first.ID != "u1" {
		t.Errorf("应首先 @ 发送者，实际 %+v", first)
	}
	foundImg := false
	for _, seg := range r.Segments {
		if seg.Type == "image" && seg.URL == "https://cdn.example.com/x.png" {
			foundImg = true
		}
	}
	if !foundImg {
		t.Errorf("图片组件未解析: %+v", r.Segments)
	}

	plain := buildReply(snap, "纯文本回复", outboundOptions{})
	if plain == nil || plain.Text != "纯文本回复" || plain.Markdown != "" {
		t.Errorf("纯文本回复 = %+v", plain)
	}
}

// 平台图片（qqbot-media://）必须解析成 image 段，且正文里的「[图片]」占位要被剔除。
func TestBuildReplyPlatformImage(t *testing.T) {
	snap := snapshot{BotID: "bot1", Scene: "group", PeerID: "g1", UserID: "u1"}
	url := "qqbot-media://image/v1/abcDEF_123"
	r := buildReply(snap, "给你 [图片] [img:"+url+"]", outboundOptions{Rich: true})
	if r == nil {
		t.Fatal("回复未构造")
	}
	found := false
	for _, s := range r.Segments {
		if s.Type == "image" && s.URL == url {
			found = true
		}
		if s.Type == "text" && strings.Contains(s.Text, "[图片]") {
			t.Errorf("占位文字未剔除: %q", s.Text)
		}
	}
	if !found {
		t.Errorf("平台图片未解析: %+v", r.Segments)
	}
	if strings.TrimSpace(r.Text) != "给你" {
		t.Errorf("正文 = %q，期望「给你」", r.Text)
	}
}

func TestNormalizeReplyComponents(t *testing.T) {
	snap := snapshot{BotID: "bot1", Scene: "group", PeerID: "g1", UserID: "u1"}
	text := "[at:u1] 你好 [at:u1] [at:u2] [at:u2] [atall] [atall] " +
		"[btn:b1|确认|callback|x|gray|all] [btn:b1|重复|callback] [btn:坏按钮] [face:]"
	r := buildReply(snap, text, outboundOptions{Markdown: true, Rich: true, AtSender: true})
	if r == nil {
		t.Fatal("回复未构造")
	}
	ats, btns := map[string]int{}, map[string]int{}
	for _, s := range r.Segments {
		switch s.Type {
		case "at":
			ats[s.ID]++
		case "button":
			btns[s.ID]++
		}
	}
	if ats["u1"] != 1 || ats["u2"] != 1 || ats["everyone"] != 1 {
		t.Errorf("@ 去重失败: %v", ats)
	}
	if len(btns) != 1 || btns["b1"] != 1 {
		t.Errorf("按钮去重失败: %v", btns)
	}
	if strings.Contains(r.Markdown, "[btn:") || strings.Contains(r.Markdown, "[at:") {
		t.Errorf("Markdown 正文不应包含原始组件标记: %q", r.Markdown)
	}

	// 已 @ 发送者时不再重复插入 @；纯按钮回复正文为空、按钮走 keyboard
	r = buildReply(snapshot{BotID: "bot1", Scene: "group", PeerID: "g1", UserID: "u9"},
		"[at:u9] 收到 [btn:ok|好的|command|/ok|blue|all]", outboundOptions{Rich: true, AtSender: true})
	atCount := 0
	for _, s := range r.Segments {
		if s.Type == "at" {
			atCount++
		}
	}
	if atCount != 1 {
		t.Errorf("重复插入 @ 发送者: %d", atCount)
	}
}

// 群聊只支持参数指令（cmd-input），回车指令需降级为指令按钮；频道两类都降级。
func TestCmdInputDegrade(t *testing.T) {
	text := "点这里 [cmdinput:/查询 天气|查询天气] [cmd:/签到]"
	group := buildReply(snapshot{BotID: "bot1", Scene: "group", PeerID: "g1", UserID: "u1"},
		text, outboundOptions{Markdown: true, Rich: true})
	if group == nil {
		t.Fatal("群聊回复未构造")
	}
	var cmds []string
	keptInput := 0
	for _, s := range group.Segments {
		if s.Type == "cmd" {
			t.Errorf("群聊不应保留回车指令: %+v", s)
		}
		if s.Type == "cmdinput" {
			keptInput++
		}
		if s.Type == "button" {
			if s.Action != event.ButtonActCommand || s.URL == "" {
				t.Errorf("降级按钮参数错误: %+v", s)
			}
			cmds = append(cmds, s.URL)
		}
	}
	if keptInput != 1 {
		t.Errorf("群聊应保留参数指令，实际 %d", keptInput)
	}
	if len(cmds) != 1 || cmds[0] != "/签到" {
		t.Errorf("降级按钮 = %v, want [/签到]", cmds)
	}

	c2c := buildReply(snapshot{BotID: "bot1", Scene: "c2c", PeerID: "u1", UserID: "u1"},
		text, outboundOptions{Markdown: true, Rich: true})
	kept := 0
	for _, s := range c2c.Segments {
		if s.Type == "cmd" || s.Type == "cmdinput" {
			kept++
		}
	}
	if kept != 2 {
		t.Errorf("单聊应保留文本链指令，实际 %d", kept)
	}

	channel := buildReply(snapshot{BotID: "bot1", Scene: "channel", PeerID: "c1", UserID: "u1"},
		text, outboundOptions{Markdown: true, Rich: true})
	btns := 0
	for _, s := range channel.Segments {
		if s.Type == "cmd" || s.Type == "cmdinput" {
			t.Errorf("频道不应保留文本链指令: %+v", s)
		}
		if s.Type == "button" {
			btns++
		}
	}
	if btns != 2 {
		t.Errorf("频道应降级 2 个指令按钮，实际 %d", btns)
	}
}

func TestCardAndMarkdownImage(t *testing.T) {
	snap := snapshot{BotID: "bot1", Scene: "c2c", PeerID: "u1", UserID: "u1"}
	r := buildReply(snap, "[card:今日天气|晴 26℃|https://cdn.example.com/a.png|https://example.com/weather] 详情见卡片",
		outboundOptions{Markdown: true, Rich: true})
	if r == nil || r.Card == nil {
		t.Fatal("图文卡片未解析")
	}
	if r.Card.Title != "今日天气" || r.Card.PicURL != "https://cdn.example.com/a.png" || r.Card.URL != "https://example.com/weather" {
		t.Errorf("卡片字段 = %+v", r.Card)
	}
	if strings.Contains(r.Markdown, "[card:") {
		t.Errorf("正文残留卡片标记: %q", r.Markdown)
	}

	// Markdown 图片语法应转成图片段；无文字的纯卡片回复也能投递
	r = buildReply(snap, "看图 ![示例](https://cdn.example.com/b.png)", outboundOptions{Rich: true})
	hasImage := false
	for _, s := range r.Segments {
		if s.Type == "image" && s.URL == "https://cdn.example.com/b.png" {
			hasImage = true
		}
	}
	if !hasImage {
		t.Errorf("Markdown 图片未转换: %+v", r.Segments)
	}
	r = buildReply(snap, "[card:标题|描述|https://example.com/x]", outboundOptions{Markdown: true, Rich: true})
	if r == nil || r.Card == nil || r.Markdown != "" {
		t.Errorf("纯卡片回复 = %+v", r)
	}
	// 非法卡片链接直接丢弃标记，不发原始标记
	r = buildReply(snap, "[card:标题|描述|ftp://bad]", outboundOptions{Rich: true})
	if r != nil && r.Card != nil {
		t.Errorf("非法卡片不应解析: %+v", r.Card)
	}
}

func TestVoiceSource(t *testing.T) {
	ev := &event.Event{Segments: []event.Segment{{Type: "voice", URL: "https://cdn.example.com/v.silk",
		WavURL: "https://cdn.example.com/v.wav", ASR: ""}}}
	u, f := voiceSource(ev)
	if u != "https://cdn.example.com/v.wav" || f != "wav" {
		t.Fatalf("语音地址 = %s / %s", u, f)
	}
	ev = &event.Event{Segments: []event.Segment{{Type: "voice", URL: "https://cdn.example.com/v.mp3"}}}
	if u, f = voiceSource(ev); u == "" || f != "mp3" {
		t.Fatalf("mp3 语音 = %s / %s", u, f)
	}
	ev = &event.Event{Segments: []event.Segment{{Type: "voice", URL: "https://cdn.example.com/v.silk"}}}
	if u, f = voiceSource(ev); u != "" || f != "" {
		t.Fatalf("不支持的格式应忽略: %s / %s", u, f)
	}
}

func TestValidImageURL(t *testing.T) {
	cases := map[string]bool{
		"https://cdn.example.com/a.png": true,
		"http://gchat.qpic.cn/x.jpg":    true,
		"http://127.0.0.1/a.png":        false,
		"http://localhost:8080/a.png":   false,
		"ftp://cdn.example.com/a.png":   false,
		"":                              false,
	}
	for raw, want := range cases {
		if got := validImageURL(raw); got != want {
			t.Errorf("validImageURL(%q) = %v, want %v", raw, got, want)
		}
	}
}

func TestSplitText(t *testing.T) {
	text := strings.Repeat("字", 250) + "\n" + strings.Repeat("句", 250)
	chunks := splitText(text, 300)
	if len(chunks) < 2 {
		t.Fatalf("应分段，实际 %d", len(chunks))
	}
	for _, c := range chunks {
		if n := len([]rune(c)); n > 300 {
			t.Errorf("分段超长 %d", n)
		}
	}
	if strings.Join(chunks, "") == "" {
		t.Error("分段后内容丢失")
	}
}

func TestLimiter(t *testing.T) {
	l := newLimiter()
	now := time.Now()
	for i := 0; i < 3; i++ {
		if !l.allow("k", 3, now) {
			t.Fatalf("第 %d 次应放行", i+1)
		}
	}
	if l.allow("k", 3, now) {
		t.Fatal("超限后应拒绝")
	}
	if !l.allow("k", 3, now.Add(2*time.Minute)) {
		t.Fatal("窗口过后应放行")
	}
	if !l.allow("other", 0, now) {
		t.Fatal("limit=0 应不限制")
	}
}

func TestBotAllowed(t *testing.T) {
	st := Settings{}
	if !botAllowed(st, "bot_1") {
		t.Fatal("未配置名单时应全部接入")
	}
	st.BotWhitelist = []string{"bot_1"}
	if !botAllowed(st, "bot_1") || botAllowed(st, "bot_2") {
		t.Fatal("白名单应只放行列出的账号")
	}
	st.BotBlacklist = []string{"bot_1"}
	if botAllowed(st, "bot_1") {
		t.Fatal("黑名单应优先于白名单")
	}
	if !botAllowed(st, "") {
		t.Fatal("空账号（如后台测试）应放行")
	}
}

func TestMemoryMode(t *testing.T) {
	st := Settings{MemoryC2C: true, MemoryGroup: true}
	if mode := memoryMode(st, "c2c"); mode != memoryShared {
		t.Fatalf("私聊记忆 = %s", mode)
	}
	if mode := memoryMode(st, "group"); mode != memoryShared {
		t.Fatalf("群聊共享记忆 = %s", mode)
	}
	st.MemoryGroupUser = true
	if mode := memoryMode(st, "group"); mode != memoryMember {
		t.Fatalf("群成员独立记忆应优先 = %s", mode)
	}
	// 频道私信属于私聊：只看「私聊记忆」，不受群聊开关影响。
	if mode := memoryMode(st, "guild"); mode != memoryShared {
		t.Fatalf("频道私信记忆 = %s", mode)
	}
	st.MemoryC2C = false
	if mode := memoryMode(st, "guild"); mode != memoryOff {
		t.Fatalf("关闭私聊记忆后频道私信 = %s", mode)
	}
	st.MemoryC2C = true
	st.MemoryGroup = false
	st.MemoryGroupUser = false
	if mode := memoryMode(st, "guild"); mode != memoryShared {
		t.Fatalf("关闭群聊记忆不应影响频道私信，实际 %s", mode)
	}
	st.MemoryC2C = false
	if mode := memoryMode(st, "c2c"); mode != memoryOff {
		t.Fatalf("关闭私聊记忆 = %s", mode)
	}
	if mode := memoryMode(st, "group"); mode != memoryOff {
		t.Fatalf("关闭群聊记忆 = %s", mode)
	}
}

func TestFetchDeepSeekPage(t *testing.T) {
	var gotPath, gotURL string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		var body map[string]string
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("解析请求失败: %v", err)
		}
		gotURL = body["url"]
		_, _ = w.Write([]byte(`{"title":"示例页面","content":"# 标题\n\n正文内容"}`))
	}))
	defer server.Close()
	svc := newTestService(t)
	if err := svc.cfg.Set(config.GroupAI, config.KeyAIBaseURL, server.URL, "test"); err != nil {
		t.Fatalf("设置服务地址失败: %v", err)
	}
	page, err := svc.Fetch(context.Background(), "https://example.com/doc?x=1")
	if err != nil {
		t.Fatalf("抓取失败: %v", err)
	}
	if gotPath != "/v1/tools/fetch" || gotURL != "https://example.com/doc?x=1" {
		t.Errorf("请求 path=%s url=%s", gotPath, gotURL)
	}
	if page.Title != "示例页面" || !strings.Contains(page.Content, "正文内容") {
		t.Errorf("抓取结果 = %+v", page)
	}
	// 工具调用路径：格式化结果应包含标题与正文。
	out, _, _ := svc.runTool(context.Background(), ToolCall{Function: ToolFunction{
		Name: "fetch_url", Arguments: `{"url":"https://example.com/doc?x=1"}`,
	}}, 5, nil, nil, nil, nil)
	if !strings.Contains(out, "标题：示例页面") || !strings.Contains(out, "正文内容") {
		t.Errorf("工具结果 = %q", out)
	}
}

func TestNormalizeFetchURL(t *testing.T) {
	if _, err := normalizeFetchURL("file:///etc/passwd"); err == nil {
		t.Error("非 http(s) 地址应被拒绝")
	}
	if _, err := normalizeFetchURL("https://user:pass@example.com/a"); err == nil {
		t.Error("携带账号密码的地址应被拒绝")
	}
	if _, err := normalizeFetchURL("https://example.com/" + strings.Repeat("a", 8192)); err == nil {
		t.Error("超长地址应被拒绝")
	}
	if got, err := normalizeFetchURL(" https://example.com/a "); err != nil || got != "https://example.com/a" {
		t.Errorf("正常地址校验失败: %q, %v", got, err)
	}
}

func TestCollectQuotedImageURLs(t *testing.T) {
	ev := &event.Event{QuotedSegments: []event.Segment{
		{Type: "image", URL: "https://example.com/a.jpg"},
		{Type: "voice", URL: "https://example.com/a.amr"},
		{Type: "image", URL: "http://127.0.0.1/a.jpg"},
	}}
	got := collectQuotedImageURLs(ev, 5)
	if len(got) != 1 || got[0] != "https://example.com/a.jpg" {
		t.Fatalf("引用图片 = %#v", got)
	}
	if got := collectQuotedImageURLs(ev, 0); len(got) != 0 {
		t.Errorf("上限为 0 时不应返回图片: %#v", got)
	}
	if got := collectQuotedImageURLs(nil, 3); len(got) != 0 {
		t.Errorf("空事件不应返回图片: %#v", got)
	}
}

func TestQuotedVoice(t *testing.T) {
	ev := &event.Event{QuotedSegments: []event.Segment{
		{Type: "voice", URL: "https://example.com/a.silk", WavURL: "https://example.com/a.wav", ASR: "今天天气不错"},
	}}
	if u, format := quotedVoiceSource(ev); u != "https://example.com/a.wav" || format != "wav" {
		t.Fatalf("引用语音源 = %q, %q", u, format)
	}
	if got := quotedVoiceText(ev); got != "今天天气不错" {
		t.Fatalf("引用语音转写 = %q", got)
	}
	if got := quotedVoiceText(nil); got != "" {
		t.Errorf("空事件不应返回转写: %q", got)
	}
}

func TestNormalizeQuoteMode(t *testing.T) {
	for _, raw := range []string{"off", "always", "auto", " AUTO "} {
		if got := normalizeQuoteMode(raw); got == "" {
			t.Errorf("合法模式 %q 应通过", raw)
		}
	}
	for _, raw := range []string{"", "on", "true", "always2"} {
		if got := normalizeQuoteMode(raw); got != "" {
			t.Errorf("非法模式 %q 不应通过: %q", raw, got)
		}
	}
}

func TestLoadQuoteModeMigratesLegacy(t *testing.T) {
	svc := newTestService(t)
	if err := svc.cfg.Set(config.GroupAI, config.KeyAIReplyQuote, "true", "test"); err != nil {
		t.Fatal(err)
	}
	if got := loadQuoteMode(svc.cfg); got != QuoteModeAlways {
		t.Errorf("旧开关开启应迁移为 always: %q", got)
	}
	if err := svc.cfg.Set(config.GroupAI, config.KeyAIQuoteMode, "auto", "test"); err != nil {
		t.Fatal(err)
	}
	if got := loadQuoteMode(svc.cfg); got != QuoteModeAuto {
		t.Errorf("显式模式应优先: %q", got)
	}
}

func TestCompleteAutoQuote(t *testing.T) {
	round := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Tools []Tool `json:"tools"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("解析请求失败: %v", err)
		}
		found := false
		for _, tool := range body.Tools {
			if tool.Function.Name == toolQuoteMessage {
				found = true
			}
		}
		if !found {
			t.Errorf("auto 模式应下发 %s 工具: %+v", toolQuoteMessage, body.Tools)
		}
		if round == 0 {
			round++
			_ = json.NewEncoder(w).Encode(map[string]any{
				"model": "test-model",
				"choices": []any{map[string]any{"message": map[string]any{
					"role":    "assistant",
					"content": "",
					"tool_calls": []any{map[string]any{
						"id": "call_1", "type": "function",
						"function": map[string]any{"name": toolQuoteMessage, "arguments": "{}"},
					}},
				}}},
			})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"model":   "test-model",
			"choices": []any{map[string]any{"message": map[string]any{"role": "assistant", "content": "这是回答"}}},
		})
	}))
	defer server.Close()

	svc := newTestService(t)
	if err := svc.cfg.Set(config.GroupAI, config.KeyAIBaseURL, server.URL, "test"); err != nil {
		t.Fatal(err)
	}
	if err := svc.cfg.Set(config.GroupAI, config.KeyAIModel, "test-model", "test"); err != nil {
		t.Fatal(err)
	}
	if err := svc.cfg.Set(config.GroupAI, config.KeyAIQuoteMode, QuoteModeAuto, "test"); err != nil {
		t.Fatal(err)
	}
	res, err := svc.Complete(context.Background(), ChatRequest{
		Messages: []Message{{Role: "user", Content: "这条怎么样"}},
	})
	if err != nil {
		t.Fatalf("调用失败: %v", err)
	}
	if !res.QuoteRequested {
		t.Error("模型调用 quote_message 后应标记引用")
	}
	if res.Content != "这是回答" {
		t.Errorf("回复 = %q", res.Content)
	}
}

func TestQuoteHistoryMessage(t *testing.T) {
	svc := newTestService(t)
	ids := collectHistoryMsgIDs([]Message{{Role: "user", Content: "[消息ID:msg-old] 之前说的话"}})
	if !ids["msg-old"] {
		t.Fatalf("应收集到历史消息 id: %#v", ids)
	}
	out, id, isQuote := svc.runTool(context.Background(), ToolCall{Function: ToolFunction{
		Name: toolQuoteMessage, Arguments: `{"message_id":"msg-old"}`,
	}}, 5, ids, nil, nil, nil)
	if !isQuote || id != "msg-old" || !strings.Contains(out, "msg-old") {
		t.Fatalf("引用历史消息失败: out=%q id=%q quote=%v", out, id, isQuote)
	}
	// 不存在的 id 回退为引用触发消息
	out, id, isQuote = svc.runTool(context.Background(), ToolCall{Function: ToolFunction{
		Name: toolQuoteMessage, Arguments: `{"message_id":"msg-fake"}`,
	}}, 5, ids, nil, nil, nil)
	if !isQuote || id != "" || !strings.Contains(out, "未找到") {
		t.Fatalf("非法历史 id 应回退触发消息: out=%q id=%q quote=%v", out, id, isQuote)
	}
}

func TestBuildReplyQuotesSelectedMessage(t *testing.T) {
	snap := snapshot{Kind: event.KindMessage, MsgID: "m-now"}
	r := buildReply(snap, "回复内容", outboundOptions{Quote: true, QuoteMsgID: "m-old"})
	if r == nil || r.ReferenceMsgID != "m-old" {
		t.Fatalf("应引用指定历史消息: %#v", r)
	}
	r = buildReply(snap, "回复内容", outboundOptions{Quote: true})
	if r == nil || r.ReferenceMsgID != "m-now" {
		t.Fatalf("未指定时应引用触发消息: %#v", r)
	}
}

// TestBuildReplyQuotesByRefIdx 群聊 / 单聊引用必须填 REFIDX 引用索引，填消息 id 不会生效。
func TestBuildReplyQuotesByRefIdx(t *testing.T) {
	snap := snapshot{Kind: event.KindMessage, Scene: event.SceneGroup, MsgID: "m-now", MsgIdx: "REFIDX_now=="}
	r := buildReply(snap, "回复内容", outboundOptions{Quote: true})
	if r == nil || r.ReferenceMsgID != "REFIDX_now==" {
		t.Fatalf("应引用消息的 REFIDX 索引: %#v", r)
	}
	// 频道消息没有引用索引，仍回退消息 id
	snap = snapshot{Kind: event.KindMessage, Scene: event.SceneChannel, MsgID: "m-now"}
	if r := buildReply(snap, "回复内容", outboundOptions{Quote: true}); r == nil || r.ReferenceMsgID != "m-now" {
		t.Fatalf("频道应回退消息 id: %#v", r)
	}
}

func TestBuildReplyStripsHistoryIDTag(t *testing.T) {
	snap := snapshot{Kind: event.KindMessage, MsgID: "m-now"}
	for _, opt := range []outboundOptions{{Markdown: true}, {}} {
		r := buildReply(snap, "[消息ID:ROBOT1.0_abc!!] 这是回答", opt)
		if r == nil {
			t.Fatal("回复不应为空")
		}
		if strings.Contains(r.Text, "消息ID") || strings.Contains(r.Markdown, "消息ID") {
			t.Fatalf("回复正文不应包含消息 id 标注: text=%q markdown=%q", r.Text, r.Markdown)
		}
		if !strings.Contains(r.Text+r.Markdown, "这是回答") {
			t.Fatalf("正文内容丢失: text=%q markdown=%q", r.Text, r.Markdown)
		}
	}
}

func TestNormalizeAtTarget(t *testing.T) {
	cases := map[string]string{
		" u1 ":       "u1",
		"ID:u1":      "u1",
		"id:ROBOT_1": "ROBOT_1",
		"everyone":   "everyone",
	}
	for raw, want := range cases {
		got := normalizeAtTarget(raw)
		if got != want {
			t.Errorf("normalizeAtTarget(%q) = %q, want %q", raw, got, want)
		}
		if !validAtTarget(got) {
			t.Errorf("normalizeAtTarget(%q) 应为合法 @ 目标", raw)
		}
	}
	for _, raw := range []string{"张三", "@张三", "ID:张三"} {
		if validAtTarget(normalizeAtTarget(raw)) {
			t.Errorf("昵称 %q 不应被当作合法 @ 目标", raw)
		}
	}
}

func TestBuildReplyDropsNicknameAt(t *testing.T) {
	snap := snapshot{Kind: event.KindMessage, MsgID: "m-now"}
	r := buildReply(snap, "你好 [at:张三] [at:ID:u1]", outboundOptions{Rich: true})
	if r == nil {
		t.Fatal("回复不应为空")
	}
	var ids []string
	for _, seg := range r.Segments {
		if seg.Type == "at" {
			ids = append(ids, seg.ID)
		}
	}
	if len(ids) != 1 || ids[0] != "u1" {
		t.Fatalf("@ 目标应只保留合法 id，实际 %#v", ids)
	}
}

// TestHistoryStableWindowPrefix 缓存友好滑窗回归测试：历史总量未超窗口时只追加不丢弃
// （前缀天然稳定，KV 缓存可命中）；超限后最旧消息按块成批丢弃，两次裁剪之间窗口开头
// 保持不变——若每轮只丢 1 条，整段历史前缀每轮都变，DeepSeek 等按前缀匹配的缓存会全 miss。
func TestHistoryStableWindowPrefix(t *testing.T) {
	svc := newTestService(t)
	h, err := chatlog.New(svc.store, nil)
	if err != nil {
		t.Fatalf("初始化聊天历史失败: %v", err)
	}
	defer h.Close()
	svc.SetHistory(h)
	db := svc.store.GORM()

	seed := func(from, to int) {
		t.Helper()
		now := time.Now()
		rows := make([]model.ChatMessage, 0, to-from+1)
		for i := from; i <= to; i++ {
			rows = append(rows, model.ChatMessage{
				BotID: "b1", Scene: event.SceneGroup, PeerID: "G1",
				UserID: fmt.Sprintf("u%03d", i), UserName: fmt.Sprintf("成员%03d", i),
				Direction: chatlog.DirectionIn, Content: fmt.Sprintf("第%03d条", i),
				CreatedAt: now.Add(time.Duration(i) * time.Second),
			})
		}
		if err := db.Create(&rows).Error; err != nil {
			t.Fatalf("写入消息失败: %v", err)
		}
	}
	snap := snapshot{BotID: "b1", Kind: event.KindMessage, Scene: event.SceneGroup, PeerID: "G1", UserID: "u999", UserName: "提问者"}
	st := Settings{MemoryGroup: true, HistoryTurns: 3} // 共享模式，窗口 cap = 6 条

	// R=5 未超窗口：全部保留。
	seed(0, 4)
	if got := svc.historyMessages(snap, st, 3); len(got) != 5 {
		t.Fatalf("未超窗口应保留全部 5 条，实际 %d", len(got))
	}

	// R=30 超限：按块对齐丢弃最旧 16 条，保留最近 14 条（第016条..第029条）。
	seed(5, 29)
	got := svc.historyMessages(snap, st, 3)
	if len(got) != 14 {
		t.Fatalf("超限后应保留 14 条，实际 %d", len(got))
	}
	if c := fmt.Sprint(got[0].Content); !strings.Contains(c, "第016条") {
		t.Errorf("窗口开头应为第016条，实际 %q", c)
	}
	if c := fmt.Sprint(got[13].Content); !strings.Contains(c, "第029条") {
		t.Errorf("窗口结尾应为第029条，实际 %q", c)
	}

	// R=31 跨过块边界：整块丢弃最旧 8 条（共丢 24 条），保留 7 条（第024条..第030条）。
	seed(30, 30)
	got = svc.historyMessages(snap, st, 3)
	if len(got) != 7 {
		t.Fatalf("跨块后应保留 7 条，实际 %d", len(got))
	}
	if c := fmt.Sprint(got[0].Content); !strings.Contains(c, "第024条") {
		t.Errorf("跨块后窗口开头应为第024条，实际 %q", c)
	}
}

// TestSpeakerTagStableAcrossAskers 说话人标注与「当前提问者」无关：同一条历史消息
// 必须生成完全相同的标注——否则同一段历史在不同成员的请求里内容不同，每轮请求的
// KV 缓存前缀都会失配，命中率会崩掉。
func TestSpeakerTagStableAcrossAskers(t *testing.T) {
	a := speakerTag("u1", "张三")
	if b := speakerTag("u1", "张三"); a != b {
		t.Errorf("同一消息的标注应保持一致: %q != %q", a, b)
	}
	if !strings.Contains(a, "张三") || !strings.Contains(a, "u1") || !strings.Contains(a, "【成员｜") {
		t.Errorf("标注应包含【成员｜昵称｜ID】三要素: %q", a)
	}
	if b := speakerTag("u2", "李四"); b == a {
		t.Error("不同成员的标注不应相同")
	}
	if b := speakerTag("", ""); b != "【成员】" {
		t.Errorf("无昵称无 ID 时应回退【成员】: %q", b)
	}
}

func TestParseInlineToolCalls(t *testing.T) {
	content := "我来修复。\n" +
		"<｜｜DSML｜｜ calls>\n" +
		"<｜｜DSML｜｜ invoke name=\"rule_save\">\n" +
		"<｜｜DSML｜｜ parameter name=\"id\" string=\"false\">23</｜｜DSML｜｜ parameter>\n" +
		"<｜｜DSML｜｜ parameter name=\"name\" string=\"true\">签到</｜｜DSML｜｜ parameter>\n" +
		"</｜｜DSML｜｜ invoke>\n" +
		"</｜｜DSML｜｜ calls>"
	calls, cleaned := parseInlineToolCalls(content)
	if len(calls) != 1 || calls[0].Function.Name != "rule_save" {
		t.Fatalf("解析调用失败: %+v", calls)
	}
	if strings.Contains(cleaned, "DSML") || cleaned != "我来修复。" {
		t.Fatalf("正文未清理干净: %q", cleaned)
	}
	var args map[string]any
	if err := json.Unmarshal([]byte(calls[0].Function.Arguments), &args); err != nil {
		t.Fatalf("参数不是合法 JSON: %s", calls[0].Function.Arguments)
	}
	if args["id"] != float64(23) || args["name"] != "签到" {
		t.Fatalf("参数解析错误: %+v", args)
	}
}

func TestBuildReplyColorAutoMarkdown(t *testing.T) {
	snap := snapshot{BotID: "bot1", Scene: "group", PeerID: "g1", UserID: "u1", MsgID: "m1"}
	r := buildReply(snap, "[gradient:#A98146,#288F69]竹篮[/gradient] 到货了", outboundOptions{Rich: true})
	if r == nil || r.Markdown == "" {
		t.Fatalf("含彩色文字时应自动按 Markdown 投递: %+v", r)
	}
	if !strings.Contains(r.Markdown, "[gradient:") {
		t.Fatalf("Markdown 正文应保留颜色标记交给出站通道展开: %q", r.Markdown)
	}
	if strings.Contains(r.Text, "[gradient:") {
		t.Fatalf("纯文本回退不应包含颜色标记: %q", r.Text)
	}
}
