package ai

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"lqbot/internal/actions"
	"lqbot/internal/event"
)

// ChatAction 规则动作 ai_chat：调用 AI 并把回复投递给当前会话。
type ChatAction struct {
	Svc *Service
}

// Name 动作名。
func (a *ChatAction) Name() string { return "ai_chat" }

// Schema 动作字段。
func (a *ChatAction) Schema() []actions.FieldSchema {
	return []actions.FieldSchema{
		{Name: "prompt", Label: "提问内容", Type: "text", Required: true,
			Placeholder: "支持 {变量} 模板，如「请总结：{message.content}」",
			Help:        "作为 user 消息发送给模型；未命中变量时保留原文"},
		{Name: "system_prompt", Label: "系统提示词", Type: "text",
			Placeholder: "留空使用 AI 配置里的系统提示词",
			Help:        "本次调用的临时人格设定"},
		{Name: "model", Label: "模型", Type: "string",
			Placeholder: "留空使用 AI 配置里的模型",
			Help:        "临时覆盖模型名"},
		{Name: "temperature", Label: "采样温度", Type: "string",
			Placeholder: "0-2，留空使用配置值",
			Help:        "值越大回复越发散"},
		{Name: "max_tokens", Label: "最大输出 Token", Type: "int",
			Placeholder: "留空使用配置值", Help: "单次回复的最大 token 数"},
		{Name: "history_turns", Label: "上下文轮数", Type: "int",
			Placeholder: "留空使用配置值", Help: "0 表示不带历史，负数视为使用配置值"},
		{Name: "save_to", Label: "结果变量", Type: "string", Default: "ai",
			Help: "回复内容写入作用域，默认 {ai.reply}；也可写入自定义变量名"},
		{Name: "reply", Label: "直接回复", Type: "bool", Default: true,
			Help: "是否把结果直接发送到当前会话；关闭后仅写入变量"},
		{Name: "format", Label: "发送格式", Type: "string", Default: "auto",
			Help: "auto=跟随全局配置，markdown=Markdown 发送，text=纯文本"},
		{Name: "rich", Label: "解析富文本组件", Type: "bool", Default: true,
			Help: "支持 [img:URL] [at:ID] [face:ID] [cmd:指令] [cmdinput:指令|文字] [btn:...] [btnrow] 与 [color:]/[gradient:]/[rainbow] 彩色文字，实现图文、@成员、指令、多行按钮与着色"},
		{Name: "at_sender", Label: "回复时 @ 发送者", Type: "bool", Default: false,
			Help: "群聊 / 频道中回复时先 @ 提问的人"},
		{Name: "with_images", Label: "携带消息图片", Type: "bool", Default: true,
			Help: "把触发消息里的图片交给多模态模型识别；需全局开启图片识别"},
		{Name: "image_urls", Label: "附加图片地址", Type: "text",
			Placeholder: "逗号或换行分隔的 http(s) 图片地址",
			Help:        "额外指定要识别的图片，与消息内图片合并后去重"},
		{Name: "stream", Label: "单聊流式发送", Type: "bool", Default: false,
			Help: "仅单聊且纯文本格式时生效"},
	}
}

// Run 执行动作。
func (a *ChatAction) Run(ctx *actions.Context, params map[string]any) (actions.Result, error) {
	if a.Svc == nil {
		return actions.Result{}, fmt.Errorf("ai: 服务未初始化")
	}
	prompt := strings.TrimSpace(expand(ctx, paramStr(params, "prompt")))
	if prompt == "" {
		return actions.Result{}, fmt.Errorf("ai: 提问内容为空")
	}
	// 语音消息：转写文本与打字文本无法区分，标注来源
	if hasVoiceSegment(ctx.EV) && !strings.HasPrefix(prompt, voiceNote) {
		prompt = voiceNote + "\n" + prompt
	}
	st, err := a.Svc.Settings()
	if err != nil {
		return actions.Result{}, err
	}
	if !st.Enabled {
		return actions.Result{}, fmt.Errorf("ai: 未启用 AI（请在「AI」页开启）")
	}
	if ctx.EV != nil && !botAllowed(st, ctx.EV.BotID) {
		return actions.Result{}, fmt.Errorf("ai: 当前机器人未接入 AI")
	}

	snap := snapshotFromEvent(ctx.EV)
	if extra := chatContextNote(snap); extra != "" {
		prompt = extra + "\n" + prompt
	}
	systemPrompt := expand(ctx, paramStr(params, "system_prompt"))
	turns := st.HistoryTurns
	if _, ok := params["history_turns"]; ok {
		if n := paramInt(params, "history_turns"); n >= 0 {
			turns = int(n)
		}
	}
	// 图片：消息内图片（可选）+ 手工指定的附加图片
	var urls []string
	if st.Vision && paramBool(params, "with_images", true) {
		urls = collectImageURLs(ctx.EV, st.VisionMax)
	}
	if st.Vision {
		extra := splitURLList(expand(ctx, paramStr(params, "image_urls")), st.VisionMax)
		urls = mergeImages(urls, extra, st.VisionMax)
	}
	// 追问历史图片：动作触发时同样可从会话历史还原刚才的图片
	if st.Vision && len(urls) == 0 && imageFollowup(prompt) {
		urls = a.Svc.recentImageURLs(snap, imageFollowupWindow, st.VisionMax)
	}
	// 图片由本机下载后内联，避免模型服务侧拉不动 QQ 多媒体 CDN
	var images []ContentPart
	if len(urls) > 0 {
		images = a.Svc.loadImages(context.Background(), st, strings.TrimSpace(expand(ctx, paramStr(params, "model"))), urls)
	}
	req := ChatRequest{
		Model:       strings.TrimSpace(expand(ctx, paramStr(params, "model"))),
		Messages:    a.Svc.buildMessages(snap, st, systemPrompt, prompt, images, nil, turns),
		Temperature: st.Temperature,
		MaxTokens:   st.MaxTokens,
		Env:         snap.toolEnv(),
	}
	if raw := strings.TrimSpace(paramStr(params, "temperature")); raw != "" {
		if f, err := strconv.ParseFloat(expand(ctx, raw), 64); err == nil {
			req.Temperature = f
		}
	}
	if _, ok := params["max_tokens"]; ok {
		if n := paramInt(params, "max_tokens"); n > 0 {
			req.MaxTokens = int(n)
		}
	}

	timeout := time.Duration(st.TimeoutMS) * time.Millisecond
	if timeout <= 0 {
		timeout = defaultTimeoutMS * time.Millisecond
	}
	callCtx, cancel := context.WithTimeout(context.Background(), timeout+5*time.Second)
	defer cancel()

	res, err := a.Svc.Complete(callCtx, req)
	if err != nil {
		a.Svc.recordUsage(modelUsage(snap, SourceAction, req.Model, nil, err))
		return actions.Result{}, fmt.Errorf("ai_chat: %w", err)
	}
	a.Svc.recordUsage(modelUsage(snap, SourceAction, req.Model, res, nil))
	// 规则动作同样参与长期记忆提取，避免只有自动回复时才会学习
	go a.Svc.learnAsync(snap, st, prompt, res.Content)

	// 写入作用域，供后续动作引用
	obj, _ := ctx.Scope["ai"].(map[string]any)
	if obj == nil {
		obj = map[string]any{}
	}
	obj["reply"] = res.Content
	obj["model"] = res.Model
	obj["prompt_tokens"] = res.PromptTokens
	obj["completion_tokens"] = res.CompletionTokens
	obj["total_tokens"] = res.TotalTokens
	ctx.Scope["ai"] = obj
	saveTo := strings.TrimSpace(paramStr(params, "save_to"))
	if saveTo != "" && saveTo != "ai" {
		ctx.Scope[saveTo] = res.Content
	}

	if !paramBool(params, "reply", true) {
		return actions.Result{}, nil
	}
	if ctx.Shadow || ctx.Silent != "" {
		logShadow(ctx, res.Content)
		return actions.Result{}, nil
	}
	res.Attachments = a.Svc.autoAttachMedia(snap.toolEnv(), prompt, res.Content, res.Attachments)
	content, hasAttach := mergeAttachments(res.Content, res.Attachments)
	opt := optionsFromSettings(st)
	if hasAttach {
		opt.Rich = true
	}
	// 引用模式 auto：模型调用 quote_message 后才引用，可指定历史消息 id
	if st.QuoteMode == QuoteModeAuto && res.QuoteRequested {
		opt.Quote = true
		opt.QuoteMsgID = res.QuoteMessageID
	}
	switch strings.ToLower(strings.TrimSpace(expand(ctx, paramStr(params, "format")))) {
	case "markdown", "md":
		opt.Markdown = true
	case "text", "plain":
		opt.Markdown = false
	}
	opt.Rich = paramBool(params, "rich", opt.Rich)
	if hasAttach {
		opt.Rich = true
		opt.Markdown = false
	}
	opt.AtSender = paramBool(params, "at_sender", false)
	opt.Stream = paramBool(params, "stream", false) && !opt.Markdown && !opt.Rich
	mainSent := false
	if strings.TrimSpace(content) != "" {
		if err := a.Svc.sendReply(ctx.Sender, snap, st, content, opt); err != nil {
			return actions.Result{}, fmt.Errorf("ai_chat: 投递失败: %w", err)
		}
		mainSent = true
	}
	if err := a.Svc.sendSeparateMedia(ctx.Sender, snap, st, res.SeparateAttachments, !mainSent); err != nil {
		return actions.Result{}, fmt.Errorf("ai_chat: 独立媒体投递失败: %w", err)
	}
	return actions.Result{}, nil
}

func logShadow(ctx *actions.Context, content string) {
	if ctx.Log == nil {
		return
	}
	ctx.Log.Info("动作留痕（未发送）", "shadow", ctx.Shadow, "silent", ctx.Silent, "kind", "ai_chat", "content", content)
}

func snapshotFromEvent(ev *event.Event) snapshot {
	snap := snapshot{}
	if ev == nil {
		return snap
	}
	snap.BotID = ev.BotID
	snap.Kind = ev.Kind
	snap.Scene, snap.PeerID = scenePeer(ev)
	snap.UserID = ev.UserID
	if snap.UserID == "" && snap.Scene == event.SceneC2C {
		snap.UserID = snap.PeerID
	}
	snap.MsgID = ev.MsgID
	snap.MsgIdx = ev.MsgIdx
	snap.EventID = ev.EventID
	snap.AtMe = ev.IsAtMe
	snap.Voice = hasVoiceSegment(ev)
	snap.Replied = strings.TrimSpace(ev.Replied)
	snap.AtNames = mentionNames(ev)
	snap.UserName = userNickname(ev)
	snap.Role = eventUserRole(ev)
	snap.QuoteID = strings.TrimSpace(ev.RepliedID)
	snap.Query = strings.TrimSpace(ev.Content)
	return snap
}

func expand(ctx *actions.Context, raw string) string {
	if ctx == nil || ctx.Vars == nil {
		return raw
	}
	return ctx.Vars.ExpandScope(raw, ctx.Scope)
}

func paramStr(params map[string]any, key string) string {
	if v, ok := params[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
		return fmt.Sprint(v)
	}
	return ""
}

func paramInt(params map[string]any, key string) int64 {
	switch v := params[key].(type) {
	case float64:
		return int64(v)
	case int64:
		return v
	case int:
		return int64(v)
	case string:
		n, _ := strconv.ParseInt(strings.TrimSpace(v), 10, 64)
		return n
	}
	return 0
}

func paramBool(params map[string]any, key string, def bool) bool {
	switch v := params[key].(type) {
	case bool:
		return v
	case string:
		return v == "true" || v == "1"
	}
	return def
}
