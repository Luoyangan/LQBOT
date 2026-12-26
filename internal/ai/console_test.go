package ai

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"lqbot/internal/config"
	"lqbot/internal/model"
)

// TestChatStreamParsesDeltas 校验流式增量、用量与工具调用分片拼接。
func TestChatStreamParsesDeltas(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("解析请求失败: %v", err)
		}
		if body["stream"] != true {
			t.Errorf("stream = %v", body["stream"])
		}
		w.Header().Set("Content-Type", "text/event-stream")
		lines := []string{
			`data: {"model":"test-model","choices":[{"delta":{"content":"你好"}}]}`,
			`data: {"choices":[{"delta":{"content":"，世界"}}]}`,
			`data: {"choices":[{"delta":{"tool_calls":[{"index":0,"id":"call_1","type":"function","function":{"name":"query_database","arguments":"{\"table\":"}}]}}]}`,
			`data: {"choices":[{"delta":{"tool_calls":[{"index":0,"function":{"arguments":"\"demo\"}"}}]}}]}`,
			`data: {"choices":[],"usage":{"prompt_tokens":12,"completion_tokens":6,"total_tokens":18}}`,
			`data: [DONE]`,
		}
		for _, line := range lines {
			_, _ = w.Write([]byte(line + "\n\n"))
		}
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
	if err := cfg.Set(config.GroupAI, config.KeyAITimeoutMS, "30000", "test"); err != nil {
		t.Fatal(err)
	}
	enc, err := svc.box.Encrypt("sk-test")
	if err != nil {
		t.Fatal(err)
	}
	if err := cfg.Set(config.GroupAI, config.KeyAIAPIKey, enc, "test"); err != nil {
		t.Fatal(err)
	}

	var deltas strings.Builder
	res, err := svc.ChatStream(context.Background(), ChatRequest{
		Messages: []Message{{Role: "user", Content: "你好"}},
	}, func(d string) { deltas.WriteString(d) })
	if err != nil {
		t.Fatalf("流式调用失败: %v", err)
	}
	if deltas.String() != "你好，世界" || res.Content != "你好，世界" {
		t.Errorf("增量 = %q，内容 = %q", deltas.String(), res.Content)
	}
	if res.TotalTokens != 18 || res.PromptTokens != 12 || res.CompletionTokens != 6 {
		t.Errorf("token 统计 = %+v", res)
	}
	if len(res.ToolCalls) != 1 || res.ToolCalls[0].Function.Name != "query_database" {
		t.Fatalf("工具调用 = %+v", res.ToolCalls)
	}
	if want := `{"table":"demo"}`; res.ToolCalls[0].Function.Arguments != want {
		t.Errorf("工具参数 = %q，期望 %q", res.ToolCalls[0].Function.Arguments, want)
	}
}

// TestConsoleSettingsRoundTrip 校验后台助手独立配置的保存与读取。
func TestConsoleSettingsRoundTrip(t *testing.T) {
	svc := newTestService(t)
	baseVals := map[string]string{
		config.KeyAIBaseURL:      "https://api.example.com/v1",
		config.KeyAIModel:        "base-model",
		config.KeyAITemperature:  "0.7",
		config.KeyAIMaxTokens:    "512",
		config.KeyAIHistoryTurns: "4",
		config.KeyAIRateLimit:    "10",
		config.KeyAITimeoutMS:    "30000",
	}
	for key, value := range baseVals {
		if err := svc.cfg.Set(config.GroupAI, key, value, "test"); err != nil {
			t.Fatal(err)
		}
	}
	in := ConsoleSettings{
		Enabled: true, Model: "", SystemPrompt: "", Temperature: 0.3,
		MaxTokens: 1024, HistoryTurns: 8, Tools: true, RateLimitPerMin: 20,
	}
	if err := svc.SaveConsole(in); err != nil {
		t.Fatalf("保存后台助手配置失败: %v", err)
	}
	got, err := svc.ConsoleSettings()
	if err != nil {
		t.Fatalf("读取后台助手配置失败: %v", err)
	}
	if !got.Enabled || got.MaxTokens != 1024 || got.Model != "base-model" {
		t.Errorf("配置 = %+v", got)
	}
	// 内置框架提示词固定且不可见：配置里的附加提示词默认为空。
	if got.SystemPrompt != "" {
		t.Errorf("附加提示词默认应为空，实际 %q", got.SystemPrompt)
	}
	// 附加提示词保存后应原样读回，且允许清空。
	if err := svc.SaveConsole(ConsoleSettings{
		Enabled: true, MaxTokens: 1024, HistoryTurns: 8, Tools: true,
		RateLimitPerMin: 20, ContextWindow: 32768, SystemPrompt: "只用简体中文",
	}); err != nil {
		t.Fatalf("保存附加提示词失败: %v", err)
	}
	if got, err = svc.ConsoleSettings(); err != nil || got.SystemPrompt != "只用简体中文" {
		t.Fatalf("附加提示词读取 = %q, err = %v", got.SystemPrompt, err)
	}
	if err := svc.SaveConsole(ConsoleSettings{
		Enabled: true, MaxTokens: 1024, HistoryTurns: 8, Tools: true,
		RateLimitPerMin: 20, ContextWindow: 32768,
	}); err != nil {
		t.Fatalf("清空附加提示词失败: %v", err)
	}
	if got, err = svc.ConsoleSettings(); err != nil || got.SystemPrompt != "" {
		t.Fatalf("清空后附加提示词 = %q, err = %v", got.SystemPrompt, err)
	}
	view, err := svc.ConsoleView()
	if err != nil {
		t.Fatalf("读取视图失败: %v", err)
	}
	if view.Configured {
		t.Error("未配置 API Key 时不应显示可用")
	}
	svc.ConsoleReset("session")
}

// TestConsoleRuleSave 校验规则写入工具：新建、更新、非法正则。
func TestConsoleRuleSave(t *testing.T) {
	svc := newTestService(t)
	if err := svc.store.GORM().AutoMigrate(&model.Rule{}, &model.RuleCollection{}); err != nil {
		t.Fatalf("建表失败: %v", err)
	}

	createArgs := `{"name":"欢迎","match_type":"exact","pattern":"你好","actions":[{"type":"reply_text","params":{"text":"你好呀"}}]}`
	if _, err := svc.prepareConsoleAction("s1", ToolCall{Function: ToolFunction{Name: toolConsoleRuleSave, Arguments: createArgs}}); err != nil {
		t.Fatalf("准备创建规则失败: %v", err)
	}
	if _, err := svc.execConsoleWrite(context.Background(), &consoleAction{Tool: toolConsoleRuleSave, Args: createArgs}); err != nil {
		t.Fatalf("创建规则失败: %v", err)
	}

	var rule model.Rule
	if err := svc.store.GORM().Where("name = ?", "欢迎").First(&rule).Error; err != nil {
		t.Fatalf("规则未落库: %v", err)
	}
	if !rule.Enabled || rule.Scope != "shared" || !strings.Contains(rule.ActionsJSON, "reply_text") {
		t.Errorf("新建规则字段异常: %+v", rule)
	}

	updateArgs := `{"id":` + strconv.FormatUint(rule.ID, 10) + `,"actions":[{"type":"reply_text","params":{"text":"改过了"}},{"type":"delay","params":{"ms":500}}]}`
	if _, err := svc.prepareConsoleAction("s1", ToolCall{Function: ToolFunction{Name: toolConsoleRuleSave, Arguments: updateArgs}}); err != nil {
		t.Fatalf("准备更新规则失败: %v", err)
	}
	if _, err := svc.execConsoleWrite(context.Background(), &consoleAction{Tool: toolConsoleRuleSave, Args: updateArgs}); err != nil {
		t.Fatalf("更新规则失败: %v", err)
	}
	var updated model.Rule
	if err := svc.store.GORM().First(&updated, "id = ?", rule.ID).Error; err != nil {
		t.Fatalf("读取更新后规则失败: %v", err)
	}
	if updated.Name != "欢迎" || !strings.Contains(updated.ActionsJSON, "delay") {
		t.Errorf("更新规则异常: %+v", updated)
	}

	badArgs := `{"name":"坏正则","match_type":"regex","pattern":"([","actions":[{"type":"reply_text"}]}`
	if _, err := svc.prepareConsoleAction("s1", ToolCall{Function: ToolFunction{Name: toolConsoleRuleSave, Arguments: badArgs}}); err == nil {
		t.Error("非法正则应当被拒绝")
	}
}

// TestConsoleLoopBeyondThreeRounds 校验 Agent 循环不再受 3 轮限制：
// 连续 6 轮工具调用后仍能收尾，并且待办、轨迹与会话事件均被记录。
func TestConsoleLoopBeyondThreeRounds(t *testing.T) {
	round := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		round++
		w.Header().Set("Content-Type", "text/event-stream")
		var lines []string
		if round <= 6 {
			args := `{\"items\":[{\"title\":\"步骤` + strconv.Itoa(round) + `\",\"status\":\"in_progress\"}]}`
			lines = []string{
				`data: {"model":"test-model","choices":[{"delta":{"tool_calls":[{"index":0,"id":"call_` +
					strconv.Itoa(round) + `","type":"function","function":{"name":"todo_write","arguments":"` + args + `"}}]}}]}`,
				`data: {"choices":[],"usage":{"prompt_tokens":10,"completion_tokens":2,"total_tokens":12}}`,
				`data: [DONE]`,
			}
		} else {
			lines = []string{
				`data: {"model":"test-model","choices":[{"delta":{"content":"处理完成"}}]}`,
				`data: {"choices":[],"usage":{"prompt_tokens":10,"completion_tokens":2,"total_tokens":12}}`,
				`data: [DONE]`,
			}
		}
		for _, line := range lines {
			_, _ = w.Write([]byte(line + "\n\n"))
		}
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
	if err := cfg.Set(config.GroupAI, config.KeyAITimeoutMS, "30000", "test"); err != nil {
		t.Fatal(err)
	}
	enc, err := svc.box.Encrypt("sk-test")
	if err != nil {
		t.Fatal(err)
	}
	if err := cfg.Set(config.GroupAI, config.KeyAIAPIKey, enc, "test"); err != nil {
		t.Fatal(err)
	}
	if err := svc.SaveConsole(ConsoleSettings{
		Enabled: true, MaxTokens: 1024, HistoryTurns: 8, Tools: true,
		RateLimitPerMin: 20, ContextWindow: 32768,
	}); err != nil {
		t.Fatal(err)
	}

	var todoUpdates int
	res, err := svc.ConsoleStreamAgent(context.Background(), ConsoleRequest{
		SessionID: "s-loop", Message: "帮我排查一下规则为什么没生效",
	}, ConsoleHooks{
		OnDelta: func(string) {},
		OnTodo: func(items []ConsoleTodo) {
			todoUpdates++
		},
	})
	if err != nil {
		t.Fatalf("Agent 循环失败: %v", err)
	}
	if res.Content != "处理完成" {
		t.Errorf("最终内容 = %q", res.Content)
	}
	if len(res.ConsoleTrace) != 6 {
		t.Errorf("工具轨迹条数 = %d，期望 6（应突破 3 轮限制）", len(res.ConsoleTrace))
	}
	if todoUpdates == 0 || len(res.Todos) != 1 || res.Todos[0].Title != "步骤6" {
		t.Errorf("待办未正确更新: updates=%d todos=%+v", todoUpdates, res.Todos)
	}
	// 最后一步仍是 in_progress，Agent 会自动续跑最多 consoleMaxAutoContinue 次后才接受收尾。
	wantTokens := 7*12 + consoleMaxAutoContinue*12
	if res.TotalTokens != wantTokens {
		t.Errorf("token 统计 = %d，期望 %d", res.TotalTokens, wantTokens)
	}

	var events int64
	if err := svc.store.GORM().Model(&model.AgentEvent{}).
		Where("session_id = ?", "s-loop").Count(&events).Error; err != nil {
		t.Fatal(err)
	}
	if events < 14 {
		t.Errorf("会话事件条数 = %d，工具调用与结果应完整落库", events)
	}
	// 新一轮对话应能重建含工具调用的完整历史。
	if history := svc.agentHistory("s-loop", 8); len(history) < 14 {
		t.Errorf("重建历史条数 = %d，期望 >= 14", len(history))
	}
}

// TestConsoleProgressAnchor 校验每轮注入的进度锚点包含目标、待办进度与剩余次数。
func TestConsoleProgressAnchor(t *testing.T) {
	todos := []ConsoleTodo{
		{Step: 1, Title: "查询规则", Status: "done"},
		{Step: 2, Title: "修改动作", Status: "in_progress"},
	}
	got := consoleProgressAnchor("帮我修复欢迎语规则", todos, 3, 37, false)
	for _, want := range []string{"进度锚点", "目标：帮我修复欢迎语规则", "待办 1/2 完成", "2.修改动作[in_progress]", "剩余 37 次"} {
		if !strings.Contains(got, want) {
			t.Errorf("进度锚点缺少 %q，实际 %q", want, got)
		}
	}
	if strings.Contains(got, "预算即将用尽") {
		t.Error("非低预算时不应提示收尾")
	}
	if low := consoleProgressAnchor("目标", nil, 39, 1, true); !strings.Contains(low, "预算即将用尽") {
		t.Error("低预算时应提示优先收尾")
	}
}

// TestConsoleSlimOldToolMsgs 校验上下文瘦身只截断较早结果，并保留更长的错误信息。
func TestConsoleSlimOldToolMsgs(t *testing.T) {
	msgs := []Message{
		{Role: "tool", Content: strings.Repeat("旧", 900)},
		{Role: "tool", Content: "查询失败：超时，" + strings.Repeat("错", 900)},
		{Role: "tool", Content: "最近结果"},
	}
	consoleSlimOldToolMsgs(msgs, 1, 400)
	if got := len([]rune(msgs[0].Content.(string))); got > 460 {
		t.Errorf("较早成功结果应被截断，长度 = %d", got)
	}
	errText := msgs[1].Content.(string)
	if !strings.Contains(errText, "较早的工具结果已省略") || len([]rune(errText)) <= 460 {
		t.Errorf("错误结果应保留更长内容，长度 = %d", len([]rune(errText)))
	}
	if msgs[2].Content != "最近结果" {
		t.Errorf("最近一条工具结果不应被改动: %v", msgs[2].Content)
	}
}

// TestConsoleArgSignature 校验重复调用指纹对空白不敏感、对不同参数可区分。
func TestConsoleArgSignature(t *testing.T) {
	a := consoleArgSignature("rule_search", `{"keyword": "欢迎"}`)
	b := consoleArgSignature("rule_search", `{"keyword":"欢迎"}`)
	if a != b {
		t.Errorf("仅空白差异应视为同一指纹: %q vs %q", a, b)
	}
	if a == consoleArgSignature("rule_search", `{"keyword":"告警"}`) {
		t.Error("不同参数应生成不同指纹")
	}
}

// TestConsoleStripAnchors 校验进度锚点每轮替换，不在历史里累积。
func TestConsoleStripAnchors(t *testing.T) {
	msgs := []Message{
		{Role: "tool", Content: "查询结果" + consoleProgressAnchor("目标A", nil, 1, 39, false)},
		{Role: "assistant", Content: "说明" + consoleProgressAnchor("目标B", nil, 2, 38, false)},
	}
	consoleStripAnchors(msgs)
	if msgs[0].Content != "查询结果" {
		t.Errorf("工具结果锚点未清除: %v", msgs[0].Content)
	}
	if msgs[1].Content == "说明" {
		t.Error("不应改动非工具消息")
	}
}

// TestConsoleToolResultRetryable 校验只读工具瞬时错误识别，普通参数错误不重试。
func TestConsoleToolResultRetryable(t *testing.T) {
	if !consoleToolResultRetryable("查询失败：请求超时，请稍后重试") {
		t.Error("超时错误应可重试")
	}
	if !consoleToolResultRetryable("Error: connection reset by peer") {
		t.Error("连接中断应可重试")
	}
	if consoleToolResultRetryable("查询失败：参数不是合法 JSON") {
		t.Error("参数错误不应重试")
	}
	if consoleToolResultRetryable("共找到 3 条规则") {
		t.Error("正常结果不应重试")
	}
}
