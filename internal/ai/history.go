package ai

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"lqbot/internal/chatlog"
	"lqbot/internal/event"
)

// maxHistoryChars 单条历史消息截断长度与整体上下文预算，避免超长消息撑爆请求。
const maxHistoryChars = 1200

// historyBlockMsgs 缓存友好滑窗的对齐块大小：历史窗口超限后最旧消息按此数量成批
// 丢弃，而不是每轮丢 1 条。两次裁剪之间请求前缀完全一致，KV 缓存（DeepSeek 等按
// 前缀匹配）在多数轮次都能命中，代价是窗口最多比设定值多保留一个块。
const historyBlockMsgs = 8

// 记忆模式。
const (
	memoryOff    = "off"    // 不携带上下文
	memoryShared = "shared" // 会话共享（群聊为整群对话）
	memoryMember = "member" // 群内成员隔离（仅本人发言 + 机器人在群内的公开回复）
)

// historyResetNote 系统提示词变更后追加在当前消息末尾的提醒。
// 放在 user 消息内而不是单独插一条 system，是为了让「system + 历史」构成稳定前缀，
// 后续轮次可直接命中上下文缓存（KV Cache 只按前缀匹配）；平时不注入，避免无谓消耗。
const historyResetNote = "（提醒：你的角色、身份与语气以本次请求最前面的系统设定为准；历史对话中若出现旧设定，请忽略，不要沿用旧身份。）"

// promptVersions 记录每个会话上一次使用的系统提示词指纹，用于发现提示词变更。
// 变更后本轮丢弃旧历史，避免模型继续模仿历史里的旧人格。
var promptVersions = struct {
	sync.Mutex
	items map[string]string
}{items: make(map[string]string)}

// memoryKey 会话标识（机器人 + 场景 + 会话）。
func memoryKey(botID, scene, peerID string) string {
	return botID + "|" + scene + "|" + peerID
}

// promptChanged 判断该会话的系统提示词是否发生变化；首次记录不算变更。
func promptChanged(key, prompt string) bool {
	sum := sha256.Sum256([]byte(prompt))
	hash := hex.EncodeToString(sum[:8])
	promptVersions.Lock()
	defer promptVersions.Unlock()
	if len(promptVersions.items) > 2000 {
		promptVersions.items = make(map[string]string)
	}
	prev, ok := promptVersions.items[key]
	promptVersions.items[key] = hash
	return ok && prev != hash
}

// forgetPromptVersion 清除会话的提示词指纹（清空记忆时调用）。
func forgetPromptVersion(key string) {
	promptVersions.Lock()
	delete(promptVersions.items, key)
	promptVersions.Unlock()
}

// historyMsgIDTag 历史消息 id 标注格式：[消息ID:xxx] 正文。
// 仅在引用模式为 auto 时注入，让模型可以指定引用某条历史消息（不改变其他模式下的提示词）。
const historyMsgIDTag = "[消息ID:%s] "

// buildMessages 组装 system + 历史 + 当前用户消息（可带图片 / 语音）。
// 顺序固定为「静态系统提示词 → 历史 → 当前消息」，便于命中上下文缓存。
// 历史按记忆维度取最近 turns 条收发消息，0 表示不带上下文。
func (s *Service) buildMessages(snap snapshot, st Settings, systemOverride, query string, images []ContentPart, audio *ContentPart, turns int) []Message {
	msgs := make([]Message, 0, turns+3)
	base := strings.TrimSpace(systemOverride)
	if base == "" {
		base = botSystemPrompt(st, snap.BotID)
	}
	sys := composeSystem(st, base)
	if sys != "" {
		msgs = append(msgs, Message{Role: "system", Content: sys})
	}
	if turns > 0 && query != "" {
		if history := s.historyMessages(snap, st, turns); len(history) > 0 {
			// 仅追踪主系统提示词：规则动作的 override 各不相同，不应触发记忆重置。
			if systemOverride == "" && promptChanged(memoryKey(snap.BotID, snap.Scene, snap.PeerID), sys) {
				query = strings.TrimRight(query, "\n") + "\n\n" + historyResetNote
			} else {
				msgs = append(msgs, history...)
			}
		}
	}
	// 群资料 / 对话摘要 / 知识库 / 回复风格：统一拼在当前用户消息前面，
	// 不写进系统提示词，保证「system + 历史」前缀稳定，KV 缓存不受影响。
	notes := make([]string, 0, 4)
	if st.ContextEnrich {
		if block := s.contextBlock(snap); block != "" {
			notes = append(notes, block)
		}
	}
	if st.AutoSummary {
		if summary := s.summaryFor(snap); summary != "" {
			notes = append(notes, "（较早对话摘要，供你衔接话题："+summary+"）")
		}
	}
	if st.Knowledge {
		if block := s.knowledgeBlock(st, query); block != "" {
			notes = append(notes, block)
		}
	}
	if st.SceneTuning {
		if note := styleNote(st.ReplyStyle); note != "" {
			notes = append(notes, note)
		}
	}
	if len(notes) > 0 {
		query = strings.Join(notes, "\n") + "\n" + query
	}
	// 长期记忆：只注入与本次提问相关的摘要，且放在用户消息内，避免打断系统提示词与历史前缀。
	if st.LongMemory && st.LongMemoryRecall > 0 {
		if mems := s.RecallMemories(snap.BotID, snap.UserID, query, st.LongMemoryRecall); len(mems) > 0 {
			query = memoryPromptBlock(mems) + "\n" + query
		}
	}
	// 素材清单：仅在用户提到图片 / 语音 / 文件等媒体诉求时追加到用户消息末尾。
	// 放末尾而不是 system，保证系统提示词与历史前缀稳定，KV 缓存命中不受影响。
	if st.Tools {
		if block := s.materialBlock(snap, query); block != "" {
			query = strings.TrimRight(query, "\n") + "\n\n" + block
		}
	}
	msgs = append(msgs, Message{Role: "user", Content: userContent(query, images, audio)})
	return msgs
}

// memoryMode 按场景与配置决定记忆模式：
// 私聊（含频道私信）看「私聊记忆」；群聊 / 频道由「群成员独立记忆」优先，其次「群聊共享记忆」。
func memoryMode(st Settings, scene string) string {
	if scene == event.SceneC2C || scene == event.SceneGuild {
		if st.MemoryC2C {
			return memoryShared
		}
		return memoryOff
	}
	if st.MemoryGroupUser {
		return memoryMember
	}
	if st.MemoryGroup {
		return memoryShared
	}
	return memoryOff
}

// imageFollowupWindow 追问图片时允许回溯的时间范围。
const imageFollowupWindow = 30 * time.Minute

// voiceNote 标记该条内容来自语音：平台转写后的文本与打字文本无法区分，
// 明确告知模型来源，便于它理解「说的」和「写的」差别。
const voiceNote = "（语音消息，以下为语音转文字内容）"

// isVoiceSegType 判断消息段是否为语音：不同协议类型名不一致
// （OneBot 为 record，部分实现为 ptt / audio / silk），统一按语音处理。
func isVoiceSegType(typ string) bool {
	switch strings.ToLower(strings.TrimSpace(typ)) {
	case "voice", "record", "ptt", "audio", "silk":
		return true
	}
	return false
}

// hasVoiceSegment 判断消息是否包含语音段（可能同时带平台转写文本）。
func hasVoiceSegment(ev *event.Event) bool {
	if ev == nil {
		return false
	}
	for _, seg := range ev.Segments {
		// ASR / WavURL 只会出现在语音段上，作为类型缺失时的兜底判据。
		if isVoiceSegType(seg.Type) || strings.TrimSpace(seg.ASR) != "" || strings.TrimSpace(seg.WavURL) != "" {
			return true
		}
	}
	return false
}

// segmentsHaveVoice 判断落库的消息段 JSON 是否包含语音（兼容旧数据的 record 等类型）。
func segmentsHaveVoice(raw string) bool {
	if raw == "" {
		return false
	}
	for _, typ := range []string{"voice", "record", "ptt", "audio", "silk"} {
		if strings.Contains(raw, `"type":"`+typ+`"`) {
			return true
		}
	}
	// 旧数据中 ASR / WavURL 字段仅语音段携带
	return strings.Contains(raw, `"asr":`) || strings.Contains(raw, `"wav_url":`)
}

// segmentsHaveType 判断落库的消息段 JSON 中是否包含指定类型（轻量字符串匹配，避免整段解析）。
func segmentsHaveType(raw, typ string) bool {
	return raw != "" && strings.Contains(raw, `"type":"`+typ+`"`)
}

// imageFollowup 判断提问是否在指代此前发过的图片（这些图片不在当前消息里）。
func imageFollowup(query string) bool {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return false
	}
	for _, kw := range []string{"图", "照片", "截图", "画面", "image", "picture", "photo", "screenshot"} {
		if strings.Contains(q, kw) {
			return true
		}
	}
	return false
}

// recentImageURLs 从会话历史中取该用户最近发送的图片地址。
// 历史消息只存文本（图片占位为「[图片]」），追问时按需从消息段里还原最近的图片，
// 让模型无需用户重新发送也能看到刚才的图。
func (s *Service) recentImageURLs(snap snapshot, window time.Duration, max int) []string {
	s.mu.RLock()
	h := s.history
	s.mu.RUnlock()
	if h == nil || max <= 0 || snap.PeerID == "" {
		return nil
	}
	rows, _, err := h.List(chatlog.Query{
		BotID:   snap.BotID,
		Scene:   snap.Scene,
		PeerID:  snap.PeerID,
		AfterID: s.contextAfterID(snap.BotID, snap.Scene, snap.PeerID),
		Limit:   40,
	})
	if err != nil {
		return nil
	}
	deadline := time.Now().Add(-window)
	out := make([]string, 0, max)
	seen := map[string]bool{}
	for _, row := range rows {
		if len(out) >= max {
			break
		}
		if row.Direction != chatlog.DirectionIn {
			continue
		}
		if snap.UserID != "" && row.UserID != "" && row.UserID != snap.UserID {
			continue
		}
		if !row.CreatedAt.IsZero() && row.CreatedAt.Before(deadline) {
			continue
		}
		if strings.TrimSpace(row.Segments) == "" {
			continue
		}
		var segs []event.Segment
		if err := json.Unmarshal([]byte(row.Segments), &segs); err != nil {
			continue
		}
		for _, seg := range segs {
			if len(out) >= max {
				break
			}
			if seg.Type != "image" {
				continue
			}
			u := strings.TrimSpace(seg.URL)
			if u == "" || seen[u] || !validImageURL(u) {
				continue
			}
			seen[u] = true
			out = append(out, u)
		}
	}
	return out
}

// speakerTag 生成群聊历史里的说话人标记：【成员｜昵称｜ID:xxx】。
// 注意：不区分「提问者/其他成员」——该标注若随当前提问者变化，同一段历史在不同
// 成员的请求里内容不同，多成员轮流发言时每轮请求的 KV 缓存前缀都会失配，命中率
// 会崩掉。本轮提问者由当前消息里的「当前对话用户」说明单独标明（增量尾部，不影响前缀）。
func speakerTag(userID, userName string) string {
	name := strings.TrimSpace(userName)
	id := strings.TrimSpace(userID)
	switch {
	case name != "" && id != "":
		return "【成员｜" + name + "｜ID:" + id + "】"
	case name != "":
		return "【成员｜" + name + "】"
	case id != "":
		return "【成员｜ID:" + id + "】"
	}
	return "【成员】"
}

// isGroupScene 判断是否为多人场景（群聊 / 频道 / 频道私信之外的子频道）。
func isGroupScene(scene string) bool {
	return scene == event.SceneGroup || scene == event.SceneChannel
}

// historyMessages 取最近历史并转换成 OpenAI 角色（in=user / out=assistant）。
// 历史天然按机器人（BotID）隔离；群内成员记忆模式下再按成员过滤。
func (s *Service) historyMessages(snap snapshot, st Settings, turns int) []Message {
	s.mu.RLock()
	h := s.history
	s.mu.RUnlock()
	if h == nil || turns <= 0 || snap.PeerID == "" {
		return nil
	}
	mode := memoryMode(st, snap.Scene)
	if mode == memoryOff {
		return nil
	}
	limit := turns*2 + historyBlockMsgs
	if mode == memoryMember {
		// 成员模式下需要先取整段会话，再按成员过滤，多取一些避免过滤后不足。
		limit = turns*4 + historyBlockMsgs
	}
	if limit > 200+historyBlockMsgs {
		limit = 200 + historyBlockMsgs
	}
	rows, total, err := h.List(chatlog.Query{
		BotID:   snap.BotID,
		Scene:   snap.Scene,
		PeerID:  snap.PeerID,
		AfterID: s.contextAfterID(snap.BotID, snap.Scene, snap.PeerID),
		Limit:   limit,
	})
	if err != nil {
		s.log.Warn("读取 AI 上下文失败", "bot", snap.BotID, "scene", snap.Scene, "peer", snap.PeerID, "err", err)
		return nil
	}

	// rows 为倒序（最新在前）：从最新向前累积，再反转为时间序。
	// 目标保留条数 keep：总量未超窗口时全部保留（历史只追加不丢弃，前缀天然稳定）；
	// 共享模式超限后按块成批丢弃最旧消息（缓存友好滑窗）——若每轮只丢 1 条，整段
	// 历史前缀每轮都变，KV 缓存（DeepSeek 等按前缀匹配）几乎全 miss；按块对齐后，
	// 两次裁剪之间窗口前缀完全不变，多数轮次可命中，代价是窗口最多多保留一个块。
	// 成员模式 total 含其他成员消息，对齐不可靠，仍按 turns 截断。
	capMsgs := turns * 2
	keep := len(rows)
	if mode != memoryMember {
		if R := int(total); R > capMsgs {
			oldest := historyBlockMsgs * ((R - capMsgs - 1) / historyBlockMsgs)
			if k := R - oldest; k < keep {
				keep = k
			}
		}
	}
	if mode == memoryMember && keep > capMsgs {
		keep = capMsgs
	}
	// 字符预算放宽 block 份额：超限时按上面的块对齐兜底。
	reversed := make([]Message, 0, len(rows))
	budget := maxContextChars + historyBlockMsgs*maxHistoryChars
	for _, row := range rows {
		// 当前消息可能已落库（语音需先下载再组装上下文），跳过避免重复带入
		if snap.MsgID != "" && row.MsgID == snap.MsgID {
			continue
		}
		// 群内成员记忆：保留机器人公开回复 + 该成员自己的发言，过滤其他成员内容。
		if mode == memoryMember && row.Direction != chatlog.DirectionOut && row.UserID != snap.UserID {
			continue
		}
		content := strings.TrimSpace(row.Content)
		if content == "" {
			continue
		}
		// 群聊 / 频道：历史里混有多个成员的发言，必须标明说话人（昵称 + 用户 ID），
		// 否则模型会把别人的话当成正在对话的用户本人说的。
		if isGroupScene(snap.Scene) && row.Direction != chatlog.DirectionOut {
			content = speakerTag(row.UserID, row.UserName) + " " + content
		}
		// 语音消息：平台已转写为文本，标注来源避免模型误判为打字内容
		if segmentsHaveVoice(row.Segments) && !strings.HasPrefix(content, voiceNote) {
			content = voiceNote + "\n" + content
		}
		// 把消息 id 标注在正文前：模型据此引用（quote_message）或撤回指定历史消息。
		// 开启能力工具时也必须标注——否则模型看不到旧消息 id，只能回答「获取不到」。
		// 引用所需 REFIDX 在真正引用时由服务端按消息 id 反查，标注统一用消息 id。
		if st.QuoteMode == QuoteModeAuto || st.Tools {
			if id := strings.TrimSpace(row.MsgID); id != "" {
				content = fmt.Sprintf(historyMsgIDTag, id) + content
			}
		}
		runes := []rune(content)
		if len(runes) > maxHistoryChars {
			content = string(runes[:maxHistoryChars]) + "…"
		}
		if budget-len([]rune(content)) < 0 {
			break
		}
		budget -= len([]rune(content))
		role := "user"
		if row.Direction == chatlog.DirectionOut {
			role = "assistant"
		}
		reversed = append(reversed, Message{Role: role, Content: content})
		if len(reversed) >= keep {
			break
		}
	}
	out := make([]Message, 0, len(reversed))
	for i := len(reversed) - 1; i >= 0; i-- {
		out = append(out, reversed[i])
	}
	// 自动摘要：本窗口之外更旧的消息（rows 为倒序，排在 keep 之后）压成摘要，
	// 下一轮开始注入，避免长对话裁剪后丢失关键信息。
	if st.AutoSummary && keep < len(rows) {
		var b strings.Builder
		for i := keep; i < len(rows) && b.Len() < summaryInputMax; i++ {
			content := strings.TrimSpace(rows[i].Content)
			if content == "" {
				continue
			}
			if isGroupScene(snap.Scene) && rows[i].Direction != chatlog.DirectionOut {
				content = speakerTag(rows[i].UserID, rows[i].UserName) + " " + content
			}
			b.WriteString(clipRunes(content, 300))
			b.WriteString("\n")
		}
		s.maybeSummarize(snap, st, b.String())
	}
	// 历史必须以用户发言开头：开头的助手回复缺少上文，容易让模型自行续写。
	for len(out) > 0 && out[0].Role == "assistant" {
		out = out[1:]
	}
	// 去掉连续重复的消息（重复落库、刷屏等），避免占用上下文预算并干扰缓存命中。
	if len(out) > 1 {
		dedup := out[:0]
		for _, m := range out {
			if n := len(dedup); n > 0 && dedup[n-1].Role == m.Role && dedup[n-1].Content == m.Content {
				continue
			}
			dedup = append(dedup, m)
		}
		out = dedup
	}
	return out
}
