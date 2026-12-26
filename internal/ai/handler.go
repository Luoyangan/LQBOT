package ai

import (
	"context"
	"fmt"
	"strings"
	"time"

	"lqbot/internal/event"
)

// snapshot 事件快照：自动回复在独立协程执行，避免阻塞事件管道。
type snapshot struct {
	BotID    string
	Kind     string // 事件类型：消息类事件用 msg_id 被动回复，按钮/互动事件才用 event_id
	Scene    string
	PeerID   string
	UserID   string
	MsgID    string
	MsgIdx   string // 本条消息的引用索引（REFIDX_…）：引用回复时填 message_reference.message_id
	EventID  string
	AtMe     bool
	Voice    bool     // 当前消息为语音（内容可能是平台转写文本）
	Replied  string   // 被引用消息的文本内容
	AtNames  []string // 本条消息 @ 的其他成员昵称
	UserName string   // 发送者平台昵称（QQ 昵称 / 群名片）
	Role     string   // 发送者群角色：owner/admin/member（平台事件提供时）
	QuoteID  string   // 本条消息引用/回复的目标消息 id
	Query    string   // 用户原始消息文本（供工具判断撤回意图）
	Images   []string // 本轮消息里的图片地址，供改图工具复用
}

// Handle 自动回复 Handler：挂在规则引擎之后，处理未命中规则且未被门禁拦截的消息，
// 以及 AI 自己发出的回调按钮（标识以 ai: 开头）。
func (s *Service) Handle(ev *event.Event) {
	if ev == nil || ev.Blocked || ev.MatchedRuleID != 0 {
		return
	}
	st, err := s.Settings()
	if err != nil {
		s.log.Warn("AI 配置读取失败", "err", err)
		return
	}
	if !st.Enabled {
		return
	}
	// 机器人接入范围：后台可指定哪些账号接入 AI
	if !botAllowed(st, ev.BotID) {
		return
	}

	scene, peer := scenePeer(ev)
	if peer == "" {
		return
	}
	// 记录群会话活跃时间，供「AI 主动搭话」判断是否冷场。
	s.touchActive(ev.BotID, scene, peer)
	// 部分事件不带触发者 openid：私聊可用会话 id 兜底，否则长期记忆按用户隔离会失效。
	userID := strings.TrimSpace(ev.UserID)
	if userID == "" && scene == event.SceneC2C {
		userID = peer
	}
	// 群/频道白名单与黑名单
	if scene == event.SceneGroup || scene == event.SceneChannel {
		if containsAny(st.GroupWhitelist, peer) == false && len(st.GroupWhitelist) > 0 {
			return
		}
		if containsAny(st.GroupBlacklist, peer) {
			return
		}
	}
	if len(st.UserBlacklist) > 0 && containsAny(st.UserBlacklist, userID) {
		return
	}

	// 回调按钮：不参与触发方式判断，直接由 AI 结合上下文继续回应。
	if isAIButton(ev) {
		if st.Buttons {
			s.handleButton(ev, st, scene, peer, userID)
		}
		return
	}
	if ev.Kind != event.KindMessage {
		return
	}

	query := strings.TrimSpace(ev.Content)
	switch triggerModeFor(st, scene) {
	case TriggerAt:
		if (scene == event.SceneGroup || scene == event.SceneChannel) && !ev.IsAtMe {
			return
		}
	case TriggerPrefix:
		prefix := st.TriggerPrefix
		if prefix == "" || !strings.HasPrefix(query, prefix) {
			return
		}
		query = strings.TrimSpace(strings.TrimPrefix(query, prefix))
	case TriggerAll:
	default:
		return
	}
	// 图片识别：当前消息图片优先，用户引用图片时把被引用图片一并交给视觉模型
	var images []string
	if st.Vision {
		images = collectImageURLs(ev, st.VisionMax)
		if remain := st.VisionMax - len(images); remain > 0 {
			images = append(images, collectQuotedImageURLs(ev, remain)...)
		}
	}
	// 语音：平台已转写时直接用文字；没有转写文本时下载语音交给支持音频输入的模型
	var voiceURL, voiceFormat string
	if st.Voice {
		if query == "" {
			voiceURL, voiceFormat = voiceSource(ev)
		}
		// 用户引用语音：语音不在当前消息段中，且没有平台转写时再下载被引用语音
		if voiceURL == "" && quotedVoiceText(ev) == "" {
			voiceURL, voiceFormat = quotedVoiceSource(ev)
		}
	}
	if query == "" && len(images) == 0 && voiceURL == "" && quotedVoiceText(ev) == "" {
		return
	}
	// 只引用语音且没有附带文字时，用平台转写作为提问内容，避免 autoReply 按空消息跳过
	if query == "" {
		query = quotedVoiceText(ev)
	}
	// 参数指令：命中则用配置的提示词模板替换提问内容（{args} 为指令后的参数）
	if prompt, ok := matchCommand(st, query); ok {
		query = prompt
	}

	key := ev.BotID + "|" + userID
	if userID == "" {
		key = ev.BotID + "|" + peer
	}
	if !s.limiter.allow(key, st.RateLimitPerMin, time.Now()) {
		s.log.Info("AI 请求超出限频", "bot", ev.BotID, "scene", scene, "user", userID, "limit", st.RateLimitPerMin)
		return
	}

	snap := snapshot{
		BotID: ev.BotID, Kind: ev.Kind, Scene: scene, PeerID: peer, UserID: userID,
		MsgID: ev.MsgID, MsgIdx: ev.MsgIdx, EventID: ev.EventID, AtMe: ev.IsAtMe, Voice: hasVoiceSegment(ev),
		Replied: strings.TrimSpace(ev.Replied), AtNames: mentionNames(ev), UserName: userNickname(ev),
		Role: eventUserRole(ev), QuoteID: strings.TrimSpace(ev.RepliedID),
		Query: strings.TrimSpace(ev.Content), Images: images,
	}
	go s.autoReply(snap, st, query, images, voiceURL, voiceFormat)
}

// autoReply 调用 AI 并投递回复（独立协程执行）。
func (s *Service) autoReply(snap snapshot, st Settings, query string, images []string, voiceURL, voiceFormat string) {
	timeout := time.Duration(st.TimeoutMS) * time.Millisecond
	if timeout <= 0 {
		timeout = defaultTimeoutMS * time.Millisecond
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout+20*time.Second)
	defer cancel()

	// 语音下载在协程内执行，避免阻塞事件管道；此时当前消息可能已落库，故上下文按 MsgID 去重
	var audio *ContentPart
	if voiceURL != "" {
		audio = s.loadAudio(ctx, voiceURL, voiceFormat)
	}
	if query == "" && audio == nil && len(images) == 0 {
		s.log.Info("AI 跳过空消息", "bot", snap.BotID, "scene", snap.Scene, "peer", snap.PeerID)
		return
	}
	// @ 与引用：模型看不到原始消息结构，用文字补充说明，避免它声称「看不到」。
	if extra := chatContextNote(snap); extra != "" && !strings.HasPrefix(query, extra) {
		query = extra + "\n" + query
	}
	// 语音消息：转写文本会在历史里落成普通文本，这里显式标注来源
	if snap.Voice && query != "" && !strings.HasPrefix(query, voiceNote) {
		query = voiceNote + "\n" + query
	}
	// 追问历史图片：当前消息没带图，但提问在指代刚才发的图时，从会话历史还原最近图片
	if len(images) == 0 && st.Vision && imageFollowup(query) {
		if urls := s.recentImageURLs(snap, imageFollowupWindow, st.VisionMax); len(urls) > 0 {
			images = urls
			s.log.Info("沿用会话最近图片", "bot", snap.BotID, "scene", snap.Scene, "peer", snap.PeerID, "count", len(urls))
		}
	}
	// 图片由本机下载后内联，避免模型服务侧拉不动 QQ 多媒体 CDN
	parts := s.loadImages(ctx, st, "", images)
	msgs := s.buildMessages(snap, st, "", query, parts, audio, st.HistoryTurns)

	res, err := s.Complete(ctx, ChatRequest{
		Model:       sceneModel(st, snap.Scene),
		Messages:    msgs,
		Temperature: st.Temperature,
		MaxTokens:   st.MaxTokens,
		Env:         snap.toolEnv(),
	})
	if err != nil {
		s.recordUsage(modelUsage(snap, SourceAuto, st.Model, nil, err))
		s.log.Warn("AI 自动回复失败", "bot", snap.BotID, "scene", snap.Scene, "peer", snap.PeerID, "err", err)
		s.notifyError("AI 自动回复失败", fmt.Sprintf("账号 %s → %s/%s：%v", snap.BotID, snap.Scene, snap.PeerID, err), snap.BotID)
		return
	}
	s.recordUsage(modelUsage(snap, SourceAuto, res.Model, res, nil))
	// 长期记忆：异步从本轮对话中提取稳定信息（不解析图片 / 文件，仅文本）
	go s.learnAsync(snap, st, query, res.Content)
	// 模型只回「[图片]」这类占位文字时自动补发素材（它没有真正调用 send_media）
	res.Attachments = s.autoAttachMedia(snap.toolEnv(), query, res.Content, res.Attachments)
	// 发送类工具的媒体标记合并进同一条回复，节省被动回复配额
	content, hasAttach := mergeAttachments(res.Content, res.Attachments)
	opt := optionsFromSettings(st)
	if hasAttach {
		// 媒体标记必须走富文本解析，纯 Markdown 会把标记原样发出
		opt.Rich = true
		opt.Markdown = false
	}
	// 引用模式 auto：模型调用 quote_message 后才引用，可指定历史消息 id
	if st.QuoteMode == QuoteModeAuto && res.QuoteRequested {
		opt.Quote = true
		opt.QuoteMsgID = res.QuoteMessageID
	}
	opt.AtSender = st.ReplyAtSender
	// 流式仅在纯文本模式下启用，避免 Markdown / 富文本分片后结构破坏
	opt.Stream = st.StreamC2C
	mainSent := false
	if strings.TrimSpace(content) != "" {
		if err := s.sendReply(s.senderRef(), snap, st, content, opt); err != nil {
			// 投递失败已由统一出站层写入通知中心，这里只留日志，避免重复告警
			s.log.Warn("AI 回复投递失败", "bot", snap.BotID, "scene", snap.Scene, "peer", snap.PeerID, "err", err)
		} else {
			mainSent = true
		}
	}
	// 模型要求单独发送的图片 / 文件：各自作为独立消息投递
	if err := s.sendSeparateMedia(s.senderRef(), snap, st, res.SeparateAttachments, !mainSent); err != nil {
		s.log.Warn("AI 独立媒体投递失败", "bot", snap.BotID, "scene", snap.Scene, "peer", snap.PeerID, "err", err)
	}
}

// userNickname 取发送者的平台昵称（私聊为 QQ 昵称，群聊优先生效群名片）。
func userNickname(ev *event.Event) string {
	if ev == nil || ev.User == nil {
		return ""
	}
	return strings.TrimSpace(ev.User.Nickname)
}

// eventUserRole 取事件携带的群角色（部分平台事件不返回，返回空串）。
func eventUserRole(ev *event.Event) string {
	if ev == nil || ev.User == nil {
		return ""
	}
	return strings.ToLower(strings.TrimSpace(ev.User.Role))
}

// mentionNames 取本条消息 @ 的成员（昵称 + openid），让模型能直接用 [at:openid] 正确 @ 到人。
func mentionNames(ev *event.Event) []string {
	if ev == nil || len(ev.AtList) == 0 {
		return nil
	}
	seen := make(map[string]bool, len(ev.AtList))
	out := make([]string, 0, len(ev.AtList))
	for _, id := range ev.AtList {
		id = strings.TrimSpace(id)
		name := strings.TrimSpace(ev.AtNames[id])
		var item string
		switch {
		case name != "" && id != "":
			item = name + "（ID:" + id + "）"
		case id != "":
			item = id
		case name != "":
			item = name
		}
		key := item
		if key == "" || seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, item)
	}
	return out
}

// chatContextNote 生成 @ / 引用的文字说明，拼在当前提问前。
func chatContextNote(snap snapshot) string {
	parts := make([]string, 0, 4)
	if snap.UserName != "" || snap.UserID != "" {
		who := snap.UserName
		if who == "" {
			who = "未提供昵称"
		}
		id := snap.UserID
		if id == "" {
			id = "未知"
		}
		parts = append(parts, "当前对话用户："+who+"（ID:"+id+"）")
	}
	if len(snap.AtNames) > 0 {
		parts = append(parts, "用户 @ 了："+strings.Join(snap.AtNames, "、"))
	}
	if snap.Replied != "" {
		parts = append(parts, "用户引用了以下消息（可能是文字、图片、语音转写或文件；用户很可能在追问或针对它提问，"+
			"请直接基于该内容回答，不要说看不到）：「"+clipRunes(snap.Replied, 300)+"」")
	}
	if len(parts) == 0 {
		if !isGroupScene(snap.Scene) {
			return ""
		}
		return "（本轮消息来自提问者本人。历史中【成员｜昵称】标注仅标明说话人，判断归属时以标注为准，不要把别人的信息当成提问者的。）"
	}
	note := "（本轮消息附加信息：" + strings.Join(parts, "；") + "。请据此理解用户在指谁、在回应哪条消息。"
	note += "本轮消息来自提问者本人；历史中的【成员｜昵称】标注仅标明说话人，不要当成提问者说的话。）"
	return note
}

// triggerModeFor 取当前场景的触发方式：私聊 / 群聊可分别覆盖，未设置时跟随统一配置。
func triggerModeFor(st Settings, scene string) string {
	if scene == event.SceneC2C || scene == event.SceneGuild {
		if m := strings.TrimSpace(st.TriggerModeC2C); m != "" {
			return m
		}
	} else if m := strings.TrimSpace(st.TriggerModeGroup); m != "" {
		return m
	}
	return st.TriggerMode
}

// scenePeer 事件 → (场景, 会话目标)。
func scenePeer(ev *event.Event) (string, string) {
	if ev == nil {
		return "", ""
	}
	switch ev.Scene {
	case event.SceneGroup:
		return event.SceneGroup, ev.GroupID
	case event.SceneChannel:
		return event.SceneChannel, ev.ChannelKey()
	case event.SceneGuild:
		return event.SceneGuild, ev.GuildID
	}
	return ev.Scene, ev.UserID
}

// splitText 按字符上限分段，优先在换行处切分。
func splitText(text string, limit int) []string {
	if limit <= 0 {
		limit = defaultReplyChars
	}
	runes := []rune(text)
	if len(runes) <= limit {
		return []string{text}
	}
	out := make([]string, 0, len(runes)/limit+1)
	for len(runes) > 0 {
		n := limit
		if len(runes) < n {
			n = len(runes)
		}
		if n < len(runes) {
			if idx := lastNewline(runes[:n]); idx > n/2 {
				n = idx + 1
			}
		}
		out = append(out, strings.TrimSpace(string(runes[:n])))
		runes = runes[n:]
	}
	return out
}

func lastNewline(runes []rune) int {
	for i := len(runes) - 1; i >= 0; i-- {
		if runes[i] == '\n' {
			return i
		}
	}
	return -1
}

func containsAny(list []string, v string) bool {
	v = strings.TrimSpace(v)
	if v == "" {
		return false
	}
	for _, item := range list {
		if strings.EqualFold(strings.TrimSpace(item), v) {
			return true
		}
	}
	return false
}

// botAllowed 判断机器人账号是否接入 AI：黑名单优先，白名单为空表示全部接入。
func botAllowed(st Settings, botID string) bool {
	id := strings.TrimSpace(botID)
	if id == "" {
		return true
	}
	if containsAny(st.BotBlacklist, id) {
		return false
	}
	return len(st.BotWhitelist) == 0 || containsAny(st.BotWhitelist, id)
}
