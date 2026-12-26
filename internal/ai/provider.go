package ai

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"

	"lqbot/internal/egress"
)

// Message 对话消息（OpenAI Chat Completions 格式）。
// Content 为 string（纯文本）或 []any（多模态内容分片）。
type Message struct {
	Role             string     `json:"role"` // system / user / assistant / tool
	Content          any        `json:"content"`
	ReasoningContent string     `json:"reasoning_content,omitempty"` // 思考模式下的思维链（工具调用轮次需回传）
	ToolCalls        []ToolCall `json:"tool_calls,omitempty"`        // assistant 发起工具调用
	ToolCallID       string     `json:"tool_call_id,omitempty"`      // tool 结果对应的调用 ID
}

// ToolCall 模型返回的工具调用。
type ToolCall struct {
	ID       string       `json:"id"`
	Type     string       `json:"type"`
	Function ToolFunction `json:"function"`
}

// ToolFunction 工具名与调用参数（JSON 字符串）。
type ToolFunction struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

// Tool 可调用的工具声明。
type Tool struct {
	Type     string     `json:"type"`
	Function ToolSchema `json:"function"`
}

// ToolSchema 工具描述。
type ToolSchema struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Parameters  any    `json:"parameters"`
}

// ContentPart 多模态内容分片。
type ContentPart struct {
	Type       string      `json:"type"` // text / image_url / input_audio / file
	Text       string      `json:"text,omitempty"`
	ImageURL   *ImageURL   `json:"image_url,omitempty"`
	InputAudio *InputAudio `json:"input_audio,omitempty"`
	FileID     string      `json:"file_id,omitempty"` // Files API 上传后的文件 ID
	Filename   string      `json:"filename,omitempty"`
}

// InputAudio 音频分片（base64 数据 + 格式），格式仅支持 wav / mp3。
type InputAudio struct {
	Data   string `json:"data"`
	Format string `json:"format"`
}

// ImageURL 图片地址分片。
type ImageURL struct {
	URL string `json:"url"`
}

// ToolEnv 工具执行环境：标识本轮对话来自哪个机器人、场景与会话，
// 供能力工具（发素材 / 群管理 / 定时消息）定位目标与校验权限。
// 为 nil 表示后台 Playground 等无会话场景，不注入能力工具。
type ToolEnv struct {
	BotID  string
	Scene  string
	PeerID string
	UserID string
	MsgID  string
	Kind   string
	// Role 触发者在群内的角色（owner/admin/member），平台事件带上时直接用于权限校验。
	Role string
	// QuoteID 本条消息引用的目标消息 id（REFIDX 或消息 id），供「撤回引用消息」使用。
	QuoteID string
	// Query 触发本次工具调用的用户原始消息，用于在模型没给出准确 target 时判断撤回意图。
	Query string
	// Images 本轮用户上传/引用的图片地址，供改图工具直接复用。
	Images []string
}

// ChatRequest 调用参数（Model / Temperature / MaxTokens 为空或 <=0 时使用全局配置）。
type ChatRequest struct {
	Model       string
	Messages    []Message
	Temperature float64
	MaxTokens   int
	Tools       []Tool   // 非空时随请求下发，供模型自主决定调用
	Env         *ToolEnv // 能力工具的会话上下文；nil 时不下发能力工具
	// DisableThinking 内部短任务（如记忆提取）即使全局开启思考也强制关闭，避免额外开销。
	DisableThinking bool
	// ThinkingOn 覆盖全局思考开关（nil 表示沿用全局设置），供后台助手独立控制。
	ThinkingOn *bool
	// ThinkingEffort 覆盖全局思考强度（low / medium / high / xhigh / max），空表示沿用全局。
	ThinkingEffort string
	// WantTitle 首次请求时让模型顺带生成会话标题（仅 DeepSeek 服务端支持）。
	WantTitle bool
	// ApprovalMode 后台助手写入审批模式（manual/auto/full），仅 console 链路使用。
	ApprovalMode string
	// ReadOnly 只读模式：不下发任何写入工具，仅允许查询与分析。
	ReadOnly bool
}

// ChatResult 调用结果。
type ChatResult struct {
	Content          string
	ReasoningContent string
	Model            string
	ToolCalls        []ToolCall
	// FinishReason 模型结束原因（stop / length / tool_calls 等），length 表示输出被长度上限截断。
	FinishReason string
	// Title 模型顺带生成的会话标题（仅首轮请求 title.enabled 时返回）。
	Title            string
	PromptTokens     int
	CompletionTokens int
	TotalTokens      int
	CacheHitTokens   int
	CacheMissTokens  int
	// Pending 后台助手的待确认写操作（仅 console 链路使用）。
	Pending []ConsoleAction
	// Question 后台助手向用户发起的提问（仅 console 链路使用）。
	Question *ConsoleQuestion
	Latency  time.Duration
	// 后台助手上下文信息（仅 console 链路使用）：历史轮数上限与实际纳入的历史消息数。
	ContextTurns    int
	HistoryMessages int
	// ConsoleTrace 后台助手的工具执行轨迹（仅 console 链路使用）。
	ConsoleTrace []ConsoleTrace
	// Todos 后台助手维护的待办清单（仅 console 链路使用）。
	Todos []ConsoleTodo
	// Artifacts 本轮生成的产物（报告 / 表格 / 图片，仅 console 链路使用）。
	Artifacts []ConsoleArtifact
	// Stopped 表示本轮被「停止」中断，Content 为已生成的部分内容，可继续对话。
	Stopped bool
	// QuoteRequested 模型在工具调用中主动要求引用消息（引用模式为 auto 时生效）。
	QuoteRequested bool // QuoteMessageID 模型指定要引用的历史消息 id；为空表示引用本次触发消息。
	QuoteMessageID string
	// Attachments 发送类工具产生的富文本标记（[img:] / [voice:] / [file:]），
	// 由发送路径合并进同一条回复，避免额外占用被动回复配额。
	Attachments []string
	// SeparateAttachments 需要单独成条发送的媒体标记（send_media 的 separate=true），
	// 图片 / 文件各自作为独立消息投递，不并入主回复。
	SeparateAttachments []string
}

// defaultClient 默认出站客户端（域名白名单 / 内网拦截 / 重定向校验）。
func defaultClient(timeout time.Duration) *http.Client {
	return egress.NewClient(timeout, false)
}

func (s *Service) client(timeout time.Duration) *http.Client {
	if s.newClient != nil {
		return s.newClient(timeout)
	}
	return egress.NewClient(timeout, s.allowLoopback)
}

// Playground 后台在线测试：带系统提示发起一次对话并落用量（source=playground）。
func (s *Service) Playground(ctx context.Context, prompt, systemPrompt, model string, temperature float64, maxTokens int) (*ChatResult, error) {
	prompt = strings.TrimSpace(prompt)
	if prompt == "" {
		return nil, fmt.Errorf("ai: 测试内容为空")
	}
	st, err := s.Settings()
	if err != nil {
		return nil, err
	}
	msgs := make([]Message, 0, 2)
	if sys := composeSystem(st, systemPrompt); sys != "" {
		msgs = append(msgs, Message{Role: "system", Content: sys})
	}
	msgs = append(msgs, Message{Role: "user", Content: prompt})
	res, err := s.Complete(ctx, ChatRequest{Model: model, Messages: msgs, Temperature: temperature, MaxTokens: maxTokens})
	s.recordUsage(modelUsage(snapshot{BotID: "console", Scene: SourcePlayground}, SourcePlayground, model, res, err))
	return res, err
}

// flattenContent 兼容字符串与分片数组两种响应内容。
// parseInlineToolCalls 兼容部分模型把工具调用以文本标记（DSML）直接输出的情况：
// 正常应走 tool_calls 字段，但个别模型/代理会把调用写成
// <｜｜DSML｜｜ invoke name="rule_save"> ... <｜｜DSML｜｜ parameter name="x" string="false">{...}
// 这种纯文本。这里把它解析回 ToolCall，并从正文中剔除标记，避免标记泄漏给用户
// 或出现「模型输出了一堆标记却没有真正执行」的假失败。
// 返回值 second 为剔除标记后的正文；未发现标记时原样返回。
func parseInlineToolCalls(content string) ([]ToolCall, string) {
	if !strings.Contains(content, "DSML") {
		return nil, content
	}
	type param struct {
		name  string
		value string
		raw   bool
	}
	type inlineCall struct {
		name   string
		params []param
	}
	var calls []inlineCall
	var kept []string
	for _, line := range strings.Split(content, "\n") {
		t := strings.TrimSpace(line)
		if !strings.Contains(t, "DSML") {
			kept = append(kept, line)
			continue
		}
		low := strings.ToLower(t)
		switch {
		case strings.Contains(low, "invoke") && strings.Contains(low, "name="):
			if name := dsmlAttr(t, "name"); name != "" {
				calls = append(calls, inlineCall{name: name})
			}
		case strings.Contains(low, "parameter") && strings.Contains(low, "name=") && len(calls) > 0:
			name := dsmlAttr(t, "name")
			if name == "" {
				continue
			}
			calls[len(calls)-1].params = append(calls[len(calls)-1].params, param{
				name:  name,
				value: dsmlTagBody(t),
				raw:   strings.Contains(low, `string="false"`) || strings.Contains(low, "string='false'"),
			})
		}
	}
	cleaned := strings.TrimSpace(strings.Join(kept, "\n"))
	if len(calls) == 0 {
		return nil, cleaned
	}
	out := make([]ToolCall, 0, len(calls))
	stamp := time.Now().UnixNano()
	for i, c := range calls {
		args := map[string]any{}
		for _, p := range c.params {
			if p.raw {
				var v any
				if err := json.Unmarshal([]byte(p.value), &v); err == nil {
					args[p.name] = v
				} else {
					args[p.name] = p.value
				}
				continue
			}
			args[p.name] = p.value
		}
		raw, _ := json.Marshal(args)
		out = append(out, ToolCall{
			ID:       fmt.Sprintf("call_inline_%d_%d", stamp, i),
			Type:     "function",
			Function: ToolFunction{Name: c.name, Arguments: string(raw)},
		})
	}
	return out, cleaned
}

// dsmlAttr 读取标记中的属性值，如 name="rule_save"。
func dsmlAttr(tag, attr string) string {
	for _, q := range []string{"\"", "'"} {
		key := attr + "=" + q
		i := strings.Index(tag, key)
		if i < 0 {
			continue
		}
		rest := tag[i+len(key):]
		if j := strings.Index(rest, q); j >= 0 {
			return rest[:j]
		}
	}
	return ""
}

// dsmlTagBody 取标记开始标签之后、结束标签之前的正文。
func dsmlTagBody(tag string) string {
	gt := strings.IndexByte(tag, '>')
	if gt < 0 {
		return ""
	}
	body := tag[gt+1:]
	if j := strings.Index(body, "</"); j >= 0 {
		body = body[:j]
	}
	return strings.TrimSpace(body)
}

func flattenContent(v any) string {
	switch c := v.(type) {
	case string:
		return c
	case []any:
		var sb strings.Builder
		for _, item := range c {
			m, ok := item.(map[string]any)
			if !ok {
				continue
			}
			if t, ok := m["text"].(string); ok {
				sb.WriteString(t)
			}
		}
		return sb.String()
	}
	return ""
}

// Chat 调用 OpenAI 兼容的 /chat/completions 接口。
func (s *Service) Chat(ctx context.Context, req ChatRequest) (*ChatResult, error) {
	if len(req.Messages) == 0 {
		return nil, fmt.Errorf("ai: 消息为空")
	}
	st, err := s.Settings()
	if err != nil {
		return nil, err
	}
	if st.BaseURL == "" {
		return nil, fmt.Errorf("ai: 服务地址未配置")
	}
	endpoint := strings.TrimRight(st.BaseURL, "/")
	if !strings.HasSuffix(endpoint, "/chat/completions") {
		endpoint += "/chat/completions"
	}
	if _, err := egress.CheckURL(endpoint, s.allowLoopback); err != nil {
		return nil, fmt.Errorf("ai: %w", err)
	}

	model := strings.TrimSpace(req.Model)
	if model == "" {
		model = st.Model
	}
	temperature := req.Temperature
	if temperature <= 0 {
		temperature = st.Temperature
	}
	maxTokens := req.MaxTokens
	if maxTokens <= 0 {
		maxTokens = st.MaxTokens
	}

	body := map[string]any{
		"messages":   req.Messages,
		"max_tokens": maxTokens,
	}
	if model != "" {
		body["model"] = model
	}
	// 思考模式仅在 DeepSeek 服务地址下发；服务端默认开启，因此关闭时必须显式 disabled。
	thinkingOn := st.Thinking && !req.DisableThinking
	if req.ThinkingOn != nil {
		thinkingOn = *req.ThinkingOn
	}
	effort := strings.TrimSpace(st.ThinkingEffort)
	if e := strings.TrimSpace(req.ThinkingEffort); e != "" {
		effort = e
	}
	if isDeepSeekHost(endpoint) {
		thinking := map[string]any{"type": "disabled"}
		if thinkingOn {
			thinking["type"] = "enabled"
			if effort != "" {
				body["reasoning_effort"] = effort
			}
		}
		body["thinking"] = thinking
		if req.WantTitle {
			body["title"] = map[string]any{"enabled": true}
		}
		// 思考模式忽略 temperature，避免无意义参数干扰。
		if !thinkingOn {
			body["temperature"] = temperature
		}
	} else {
		body["temperature"] = temperature
	}
	if len(req.Tools) > 0 {
		body["tools"] = req.Tools
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("ai: 序列化请求失败: %w", err)
	}

	if err := egress.Acquire(ctx); err != nil {
		return nil, fmt.Errorf("ai: 等待出站并发名额失败: %w", err)
	}
	defer egress.Release()

	timeout := time.Duration(st.TimeoutMS) * time.Millisecond
	if timeout <= 0 {
		timeout = defaultTimeoutMS * time.Millisecond
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("ai: 构造请求失败: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")
	if st.APIKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+st.APIKey)
	}

	start := time.Now()
	resp, err := s.client(timeout).Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("ai: 请求失败: %w", err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, fmt.Errorf("ai: 读取响应失败: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var e struct {
			Error struct {
				Message string `json:"message"`
				Type    string `json:"type"`
			} `json:"error"`
		}
		_ = json.Unmarshal(raw, &e)
		msg := strings.TrimSpace(e.Error.Message)
		if msg == "" {
			msg = strings.TrimSpace(string(raw))
			if len(msg) > 300 {
				msg = msg[:300]
			}
		}
		return nil, fmt.Errorf("ai: 接口返回 %d: %s", resp.StatusCode, msg)
	}

	var out struct {
		Model   string `json:"model"`
		Choices []struct {
			Message struct {
				Role             string     `json:"role"`
				Content          any        `json:"content"`
				ReasoningContent string     `json:"reasoning_content"`
				ToolCalls        []ToolCall `json:"tool_calls"`
				Title            string     `json:"title"`
			} `json:"message"`
			FinishReason string `json:"finish_reason"`
		} `json:"choices"`
		Usage struct {
			PromptTokens       int `json:"prompt_tokens"`
			CompletionTokens   int `json:"completion_tokens"`
			TotalTokens        int `json:"total_tokens"`
			PromptCacheHitTok  int `json:"prompt_cache_hit_tokens"`
			PromptCacheMissTok int `json:"prompt_cache_miss_tokens"`
		} `json:"usage"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("ai: 解析响应失败: %w", err)
	}
	if len(out.Choices) == 0 {
		return nil, fmt.Errorf("ai: 响应没有 choices")
	}
	msg := out.Choices[0].Message
	content := strings.TrimSpace(flattenContent(msg.Content))
	calls := msg.ToolCalls
	if inline, cleaned := parseInlineToolCalls(content); strings.Contains(content, "DSML") {
		content = cleaned
		if len(inline) > 0 {
			calls = inline
		}
	}
	if content == "" && len(calls) == 0 {
		return nil, fmt.Errorf("ai: 响应内容为空")
	}
	modelName := out.Model
	if modelName == "" {
		modelName = model
	}
	return &ChatResult{
		Content:          content,
		ReasoningContent: strings.TrimSpace(msg.ReasoningContent),
		Model:            modelName,
		ToolCalls:        calls,
		FinishReason:     strings.ToLower(strings.TrimSpace(out.Choices[0].FinishReason)),
		Title:            strings.TrimSpace(msg.Title),
		PromptTokens:     out.Usage.PromptTokens,
		CompletionTokens: out.Usage.CompletionTokens,
		TotalTokens:      out.Usage.TotalTokens,
		CacheHitTokens:   out.Usage.PromptCacheHitTok,
		CacheMissTokens:  out.Usage.PromptCacheMissTok,
		Latency:          time.Since(start),
	}, nil
}

// isDeepSeekHost 判断服务地址是否指向 DeepSeek（思考/搜索等扩展参数仅对其下发）。
func isDeepSeekHost(endpoint string) bool {
	return strings.Contains(strings.ToLower(endpoint), "deepseek.com")
}

// ChatStream 以流式方式调用 /chat/completions：正文增量通过 onDelta 回传，
// 同时累积工具调用与用量。服务端不支持流式或返回错误时由调用方决定是否降级。
func (s *Service) ChatStream(ctx context.Context, req ChatRequest, onDelta func(string)) (*ChatResult, error) {
	if len(req.Messages) == 0 {
		return nil, fmt.Errorf("ai: 消息为空")
	}
	st, err := s.Settings()
	if err != nil {
		return nil, err
	}
	if st.BaseURL == "" {
		return nil, fmt.Errorf("ai: 服务地址未配置")
	}
	endpoint := strings.TrimRight(st.BaseURL, "/")
	if !strings.HasSuffix(endpoint, "/chat/completions") {
		endpoint += "/chat/completions"
	}
	if _, err := egress.CheckURL(endpoint, s.allowLoopback); err != nil {
		return nil, fmt.Errorf("ai: %w", err)
	}
	model := strings.TrimSpace(req.Model)
	if model == "" {
		model = st.Model
	}
	temperature := req.Temperature
	if temperature <= 0 {
		temperature = st.Temperature
	}
	maxTokens := req.MaxTokens
	if maxTokens <= 0 {
		maxTokens = st.MaxTokens
	}
	body := map[string]any{
		"messages":       req.Messages,
		"max_tokens":     maxTokens,
		"stream":         true,
		"stream_options": map[string]any{"include_usage": true},
	}
	if model != "" {
		body["model"] = model
	}
	if isDeepSeekHost(endpoint) {
		thinkingOn := st.Thinking && !req.DisableThinking
		if req.ThinkingOn != nil {
			thinkingOn = *req.ThinkingOn
		}
		effort := strings.TrimSpace(st.ThinkingEffort)
		if e := strings.TrimSpace(req.ThinkingEffort); e != "" {
			effort = e
		}
		thinking := map[string]any{"type": "disabled"}
		if thinkingOn {
			thinking["type"] = "enabled"
			if effort != "" {
				body["reasoning_effort"] = effort
			}
		}
		body["thinking"] = thinking
		if req.WantTitle {
			body["title"] = map[string]any{"enabled": true}
		}
		if !thinkingOn {
			body["temperature"] = temperature
		}
	} else {
		body["temperature"] = temperature
	}
	if len(req.Tools) > 0 {
		body["tools"] = req.Tools
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("ai: 序列化请求失败: %w", err)
	}
	if err := egress.Acquire(ctx); err != nil {
		return nil, fmt.Errorf("ai: 等待出站并发名额失败: %w", err)
	}
	defer egress.Release()
	timeout := time.Duration(st.TimeoutMS) * time.Millisecond
	if timeout <= 0 {
		timeout = defaultTimeoutMS * time.Millisecond
	}
	// 流式响应按整段读取计时，留出工具轮次与长回答的余量。
	if timeout < 120*time.Second {
		timeout = 120 * time.Second
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("ai: 构造请求失败: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "text/event-stream")
	if st.APIKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+st.APIKey)
	}
	start := time.Now()
	resp, err := s.client(timeout).Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("ai: 请求失败: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
		var e struct {
			Error struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		_ = json.Unmarshal(raw, &e)
		msg := strings.TrimSpace(e.Error.Message)
		if msg == "" {
			msg = strings.TrimSpace(string(raw))
			if len(msg) > 300 {
				msg = msg[:300]
			}
		}
		return nil, fmt.Errorf("ai: 接口返回 %d: %s", resp.StatusCode, msg)
	}

	var content, reasoning strings.Builder
	toolByIndex := map[int]*ToolCall{}
	modelName := model
	finishReason := ""
	sessionTitle := ""
	var promptTokens, completionTokens, totalTokens, cacheHit, cacheMiss int

	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 0, 64<<10), 2<<20)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, ":") {
			continue
		}
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if data == "" || data == "[DONE]" {
			if data == "[DONE]" {
				break
			}
			continue
		}
		var chunk struct {
			Model   string `json:"model"`
			Choices []struct {
				Delta struct {
					Content          any    `json:"content"`
					ReasoningContent string `json:"reasoning_content"`
					Title            string `json:"title"`
					ToolCalls        []struct {
						Index    int    `json:"index"`
						ID       string `json:"id"`
						Type     string `json:"type"`
						Function struct {
							Name      string `json:"name"`
							Arguments string `json:"arguments"`
						} `json:"function"`
					} `json:"tool_calls"`
				} `json:"delta"`
				FinishReason string `json:"finish_reason"`
			} `json:"choices"`
			Usage struct {
				PromptTokens       int `json:"prompt_tokens"`
				CompletionTokens   int `json:"completion_tokens"`
				TotalTokens        int `json:"total_tokens"`
				PromptCacheHitTok  int `json:"prompt_cache_hit_tokens"`
				PromptCacheMissTok int `json:"prompt_cache_miss_tokens"`
			} `json:"usage"`
		}
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			continue
		}
		if chunk.Model != "" {
			modelName = chunk.Model
		}
		if chunk.Usage.TotalTokens > 0 || chunk.Usage.PromptTokens > 0 || chunk.Usage.CompletionTokens > 0 {
			promptTokens = chunk.Usage.PromptTokens
			completionTokens = chunk.Usage.CompletionTokens
			totalTokens = chunk.Usage.TotalTokens
			cacheHit = chunk.Usage.PromptCacheHitTok
			cacheMiss = chunk.Usage.PromptCacheMissTok
		}
		for _, c := range chunk.Choices {
			if fr := strings.ToLower(strings.TrimSpace(c.FinishReason)); fr != "" {
				finishReason = fr
			}
			if c.Delta.ReasoningContent != "" {
				reasoning.WriteString(c.Delta.ReasoningContent)
			}
			if t := strings.TrimSpace(c.Delta.Title); t != "" {
				sessionTitle = t
			}
			if text := flattenContent(c.Delta.Content); text != "" {
				content.WriteString(text)
				if onDelta != nil {
					onDelta(text)
				}
			}
			for _, tc := range c.Delta.ToolCalls {
				item := toolByIndex[tc.Index]
				if item == nil {
					item = &ToolCall{Type: "function"}
					toolByIndex[tc.Index] = item
				}
				if tc.ID != "" {
					item.ID = tc.ID
				}
				if tc.Type != "" {
					item.Type = tc.Type
				}
				if tc.Function.Name != "" {
					item.Function.Name += tc.Function.Name
				}
				if tc.Function.Arguments != "" {
					item.Function.Arguments += tc.Function.Arguments
				}
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("ai: 读取流式响应失败: %w", err)
	}
	calls := make([]ToolCall, 0, len(toolByIndex))
	indexes := make([]int, 0, len(toolByIndex))
	for idx := range toolByIndex {
		indexes = append(indexes, idx)
	}
	sort.Ints(indexes)
	for _, idx := range indexes {
		calls = append(calls, *toolByIndex[idx])
	}
	out := strings.TrimSpace(content.String())
	if len(calls) == 0 && strings.Contains(out, "DSML") {
		inline, cleaned := parseInlineToolCalls(out)
		out = cleaned
		if len(inline) > 0 {
			calls = inline
		}
	}
	if out == "" && len(calls) == 0 {
		return nil, fmt.Errorf("ai: 响应内容为空")
	}
	return &ChatResult{
		Content:          out,
		ReasoningContent: strings.TrimSpace(reasoning.String()),
		Model:            modelName,
		ToolCalls:        calls,
		FinishReason:     finishReason,
		Title:            sessionTitle,
		PromptTokens:     promptTokens,
		CompletionTokens: completionTokens,
		TotalTokens:      totalTokens,
		CacheHitTokens:   cacheHit,
		CacheMissTokens:  cacheMiss,
		Latency:          time.Since(start),
	}, nil
}
