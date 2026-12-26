package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"lqbot/internal/chatlog"
	"lqbot/internal/event"
)

const (
	// maxToolRounds 单次对话最多执行的工具调用轮次，避免模型陷入无限检索。
	maxToolRounds = 3
	// toolWebSearch 联网搜索工具名。
	toolWebSearch = "web_search"
	// toolFetchURL 网页抓取工具名。
	toolFetchURL = "fetch_url"
	// toolQuoteMessage 引用触发消息工具名（引用模式为 auto 时下发，由模型自主决定是否引用）。
	toolQuoteMessage = "quote_message"
	// toolItemMaxChars 单条搜索结果写入提示词的最大字符数。
	toolItemMaxChars = 600
	// toolOutputMaxChars 工具结果整体预算，避免挤占上下文。
	toolOutputMaxChars = 6000
)

// webSearchTool 联网搜索工具声明。
func webSearchTool() Tool {
	return Tool{
		Type: "function",
		Function: ToolSchema{
			Name: toolWebSearch,
			Description: "联网搜索实时网页信息。当问题涉及最新新闻、实时数据、价格、赛事、" +
				"你不确定或可能过时的事实时调用；闲聊与常识问题不要调用。",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"query": map[string]any{
						"type":        "string",
						"description": "搜索关键词，可包含 site: / after: 等搜索语法",
					},
				},
				"required": []string{"query"},
			},
		},
	}
}

// webFetchTool 网页抓取工具声明：用于读取搜索结果之外的完整正文。
func webFetchTool() Tool {
	return Tool{
		Type: "function",
		Function: ToolSchema{
			Name: toolFetchURL,
			Description: "抓取指定网页的完整正文（Markdown）。当搜索结果摘要不足以回答、" +
				"需要核对原文细节或用户直接给出链接时调用；地址必须是 http/https。" +
				"优先抓取搜索结果中的链接，不要一次抓取多个页面。",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"url": map[string]any{
						"type":        "string",
						"description": "要抓取的网页地址（http/https，含域名）",
					},
				},
				"required": []string{"url"},
			},
		},
	}
}

// quoteMessageTool 引用消息工具声明：不传参数时引用本次触发消息，传 message_id 时引用历史消息。
func quoteMessageTool() Tool {
	return Tool{
		Type: "function",
		Function: ToolSchema{
			Name: toolQuoteMessage,
			Description: "让本轮回复引用一条消息。默认引用用户本次触发的消息；" +
				"如果用户明确在追问或回应历史上某条消息，可把该消息前面标注的 [消息ID:xxx] 填入 message_id，" +
				"引用历史消息以便对照。该标注仅供你定位消息，不要在回复正文里输出；纯闲聊时不要调用。",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"message_id": map[string]any{
						"type":        "string",
						"description": "要引用的历史消息 id，取自历史消息前的 [消息ID:xxx] 标注；留空表示引用本次触发消息",
					},
				},
			},
		},
	}
}

// Complete 发起对话：按需携带联网搜索 / 网页抓取 / 引用消息工具并执行工具调用循环。
// 搜索 / 抓取接口仅 DeepSeek 提供，其他服务地址下即使开启联网也按普通对话处理，
// 避免模型调用工具后必然拿到「接口不存在」的失败结果。
// 引用模式为 auto 时额外下发 quote_message，由模型决定是否引用触发消息。
func (s *Service) Complete(ctx context.Context, req ChatRequest) (*ChatResult, error) {
	st, err := s.Settings()
	if err != nil {
		return nil, err
	}
	searchEnabled := st.Search && isDeepSeekHost(st.BaseURL)
	// 工具顺序固定：联网 → 引用 → 能力工具，保证同一机器人每轮前缀一致（提升 KV 缓存命中）。
	tools := make([]Tool, 0, 9)
	if searchEnabled {
		tools = append(tools, webSearchTool(), webFetchTool())
	}
	if st.QuoteMode == QuoteModeAuto {
		tools = append(tools, quoteMessageTool())
	}
	if req.Env != nil && st.Tools {
		tools = append(tools, s.capabilityTools(st)...)
	}
	if len(tools) == 0 {
		return s.Chat(ctx, req)
	}
	req.Tools = tools
	msgs := make([]Message, 0, len(req.Messages)+6)
	msgs = append(msgs, req.Messages...)
	// 可引用的历史消息 id 集合：只接受注入过 [消息ID:xxx] 标注的消息，避免模型编造 id。
	knownIDs := collectHistoryMsgIDs(req.Messages)

	var promptTokens, completionTokens, totalTokens, cacheHit, cacheMiss int
	quoteRequested := false
	quoteMessageID := ""
	attachments := make([]string, 0, toolAttachMax)
	separate := make([]string, 0, toolSeparateMax)
	for round := 0; ; round++ {
		req.Messages = msgs
		res, err := s.Chat(ctx, req)
		if err != nil {
			return nil, err
		}
		promptTokens += res.PromptTokens
		completionTokens += res.CompletionTokens
		totalTokens += res.TotalTokens
		cacheHit += res.CacheHitTokens
		cacheMiss += res.CacheMissTokens
		if len(res.ToolCalls) == 0 || round >= maxToolRounds {
			res.PromptTokens, res.CompletionTokens, res.TotalTokens = promptTokens, completionTokens, totalTokens
			res.CacheHitTokens, res.CacheMissTokens = cacheHit, cacheMiss
			if quoteMessageID != "" {
				quoteMessageID = s.resolveQuoteRefID(req.Env, quoteMessageID)
			}
			res.QuoteRequested = quoteRequested
			res.QuoteMessageID = quoteMessageID
			res.Attachments = attachments
			res.SeparateAttachments = separate
			if strings.TrimSpace(res.Content) == "" && len(attachments) == 0 && len(separate) == 0 {
				if searchEnabled {
					res.Content = "（联网检索没有找到可用结果，请稍后再试）"
				} else {
					res.Content = "（模型没有返回内容，请稍后再试）"
				}
			}
			return res, nil
		}
		// 回传工具调用轮次：assistant 的 tool_calls 与 reasoning_content 必须原样带回，
		// 否则 DeepSeek 会以 400 拒绝下一轮请求。
		msgs = append(msgs, Message{
			Role: "assistant", Content: res.Content,
			ReasoningContent: res.ReasoningContent, ToolCalls: res.ToolCalls,
		})
		for _, call := range res.ToolCalls {
			out, id, isQuote := s.runTool(ctx, call, st.SearchCount, knownIDs, req.Env, &attachments, &separate)
			if isQuote {
				quoteRequested = true
				quoteMessageID = id
			}
			msgs = append(msgs, Message{
				Role: "tool", ToolCallID: call.ID, Content: out,
			})
		}
	}
}

// runTool 执行单个工具调用，失败时把原因作为工具结果返回给模型。
// isQuote 表示模型要求本轮回复引用消息；quoteID 为空表示引用本次触发消息。
func (s *Service) runTool(ctx context.Context, call ToolCall, count int, knownIDs map[string]bool,
	env *ToolEnv, attachments, separate *[]string) (string, string, bool) {
	name := strings.TrimSpace(call.Function.Name)
	switch name {
	case toolWebSearch:
		return s.runWebSearch(ctx, call, count), "", false
	case toolFetchURL:
		return s.runFetch(ctx, call), "", false
	case toolSendMedia, toolGroupManage, toolGroupQuery, toolQueryDB, toolHTTPRequest, toolScheduleTask:
		out, ok := s.runCapabilityTool(ctx, call, env, attachments, separate)
		if !ok {
			return fmt.Sprintf("未知工具：%s", name), "", false
		}
		return out, "", false
	case toolQuoteMessage:
		var args struct {
			MessageID string `json:"message_id"`
		}
		if raw := strings.TrimSpace(call.Function.Arguments); raw != "" {
			if err := json.Unmarshal([]byte(raw), &args); err != nil {
				return "引用参数不是合法 JSON，已改为引用本次触发消息。", "", true
			}
		}
		id := strings.TrimSpace(args.MessageID)
		if id == "" {
			return "已记录：本条回复会引用用户本次触发的消息。", "", true
		}
		if !knownIDs[id] {
			return "未找到该消息 id（只能引用历史消息前标注的 [消息ID:xxx]），已改为引用本次触发消息。", "", true
		}
		return "已记录：本条回复会引用历史消息 " + id + "。", id, true
	default:
		return fmt.Sprintf("未知工具：%s", name), "", false
	}
}

// resolveQuoteRefID 把历史标注里的消息 id 换成平台可用的引用索引：
// 群聊 / 单聊引用必须填 REFIDX（入站 msg_idx、机器人消息的 ext_info.ref_idx），
// 直接填消息 id 不生效，所以按 msg_id 在本地历史里反查 REFIDX；查询不到保持原 id。
// 频道消息没有引用索引，始终使用消息 id。
func (s *Service) resolveQuoteRefID(env *ToolEnv, id string) string {
	if env == nil || id == "" || env.Scene == event.SceneChannel ||
		strings.Contains(strings.ToUpper(id), "REFIDX") {
		return id
	}
	s.mu.RLock()
	h := s.history
	s.mu.RUnlock()
	if h == nil {
		return id
	}
	rows, _, err := h.List(chatlog.Query{
		BotID: env.BotID, Scene: env.Scene, PeerID: env.PeerID, Limit: 200,
	})
	if err != nil {
		return id
	}
	for _, row := range rows {
		if strings.TrimSpace(row.MsgID) == id || containsMessageID(row.MsgIDs, id) {
			if ref := strings.TrimSpace(row.RefIdx); ref != "" {
				return ref
			}
		}
	}
	return id
}

// containsMessageID 判断逗号分隔的消息 id 列表里是否包含目标 id。
func containsMessageID(list, id string) bool {
	for _, item := range strings.Split(list, ",") {
		if strings.TrimSpace(item) == id {
			return true
		}
	}
	return false
}

// collectHistoryMsgIDs 从注入过 [消息ID:xxx] 标注的上下文消息中收集可引用的消息 id。
func collectHistoryMsgIDs(msgs []Message) map[string]bool {
	ids := make(map[string]bool)
	const prefix = "[消息ID:"
	for _, m := range msgs {
		content, ok := m.Content.(string)
		if !ok {
			continue
		}
		rest := content
		for {
			i := strings.Index(rest, prefix)
			if i < 0 {
				break
			}
			rest = rest[i+len(prefix):]
			j := strings.IndexByte(rest, ']')
			if j < 0 {
				break
			}
			if id := strings.TrimSpace(rest[:j]); id != "" {
				ids[id] = true
			}
			rest = rest[j+1:]
		}
	}
	return ids
}

func (s *Service) runWebSearch(ctx context.Context, call ToolCall, count int) string {
	var args struct {
		Query string `json:"query"`
	}
	if raw := strings.TrimSpace(call.Function.Arguments); raw != "" {
		if err := json.Unmarshal([]byte(raw), &args); err != nil {
			return "搜索失败：参数不是合法 JSON"
		}
	}
	query := strings.TrimSpace(args.Query)
	if query == "" {
		return "搜索失败：缺少关键词"
	}
	results, err := s.Search(ctx, query, count)
	if err != nil {
		return "搜索失败：" + err.Error()
	}
	if len(results) == 0 {
		return "没有找到相关结果。"
	}
	return formatSearchResults(results)
}

func (s *Service) runFetch(ctx context.Context, call ToolCall) string {
	var args struct {
		URL string `json:"url"`
	}
	if raw := strings.TrimSpace(call.Function.Arguments); raw != "" {
		if err := json.Unmarshal([]byte(raw), &args); err != nil {
			return "抓取失败：参数不是合法 JSON"
		}
	}
	if strings.TrimSpace(args.URL) == "" {
		return "抓取失败：缺少网页地址"
	}
	page, err := s.Fetch(ctx, args.URL)
	if err != nil {
		return "抓取失败：" + err.Error()
	}
	return formatFetchResult(page)
}

// formatFetchResult 把抓取结果整理成给模型阅读的文本，正文按上下文预算截断。
func formatFetchResult(page *FetchResult) string {
	if page == nil {
		return "抓取失败：没有返回内容"
	}
	title := strings.TrimSpace(page.Title)
	content := strings.TrimSpace(page.Content)
	if content == "" {
		return "抓取成功，但页面没有可读正文。"
	}
	if runes := []rune(content); len(runes) > toolOutputMaxChars {
		content = string(runes[:toolOutputMaxChars]) + "\n…（内容已截断）"
	}
	if title == "" {
		return "正文：\n" + content
	}
	return "标题：" + title + "\n正文：\n" + content
}

// formatSearchResults 把搜索结果整理成给模型阅读的紧凑文本（含来源链接）。
func formatSearchResults(results []SearchResult) string {
	var sb strings.Builder
	for i, r := range results {
		body := strings.TrimSpace(r.Summary)
		if body == "" {
			body = strings.TrimSpace(r.Snippet)
		}
		if runes := []rune(body); len(runes) > toolItemMaxChars {
			body = string(runes[:toolItemMaxChars]) + "…"
		}
		line := fmt.Sprintf("%d. %s\n", i+1, strings.TrimSpace(r.Title))
		if site := strings.TrimSpace(r.SiteName); site != "" {
			line += "来源：" + site
			if date := strings.TrimSpace(r.Date); date != "" {
				line += "｜" + date
			}
			line += "\n"
		}
		line += "链接：" + strings.TrimSpace(r.URL) + "\n摘要：" + body + "\n"
		if sb.Len()+len(line) > toolOutputMaxChars {
			break
		}
		sb.WriteString(line)
	}
	if sb.Len() == 0 {
		return "没有找到相关结果。"
	}
	return sb.String()
}
