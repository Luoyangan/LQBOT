package ai

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"lqbot/internal/actions"
	"lqbot/internal/event"
	"lqbot/internal/model"
)

// 本文件集中实现后台可开关的增强能力：
//   - 回复自检与组件纠错（把误用的指令按钮纠正为回车指令、清理残缺标记）
//   - 输出敏感词过滤
//   - 知识库 / FAQ 注入
//   - 群资料上下文注入
//   - 回复风格与场景模型
//   - 长对话自动摘要
//   - AI 主动搭话

// 组件标记正则。
var (
	// emptyDirective 缺内容的指令标记：[cmd:] / [cmdinput:|文字] 等。
	emptyDirective = regexp.MustCompile(`(?i)\[\s*(?:cmd|cmdin|cmdinput)\s*:\s*(?:\|[^\[\]\n]*)?\]`)
	// commandButton 指令按钮：[btn:id|文字|command|指令|样式|范围]（动作也接受中文「指令 / cmd」）。
	commandButton = regexp.MustCompile(`(?i)\[\s*btn\s*:\s*([^|\]\n]*)\|([^|\]\n]*)\|\s*(?:command|指令|cmd)\s*\|([^|\]\n]*)((?:[^\[\]\n]*))\]`)
	// anyCmd 回车指令标记，用于去重。
	anyCmd = regexp.MustCompile(`(?i)\[\s*cmd\s*:\s*([^\[\]\n]*)\]`)
	// brokenButton 字段不足的按钮标记（少于两段）。
	brokenButton = regexp.MustCompile(`(?i)\[\s*btn\s*:\s*[^|\]\n]*\]`)
)

// enterCommandCues 用户明确要求「回车指令」的说法。
var enterCommandCues = []string{"回车指令", "回车标签", "指令操作", "直接发送指令", "文本链指令", "文本链"}

// selfCheckReply 回复发送前的自检与纠错：
//  1. 用户要「回车指令」时，把模型误写成 command 按钮的指令改回 [cmd:指令]（按钮仅当用户明确要按钮时保留）；
//  2. 同一指令只保留一条回车指令，避免重复渲染；
//  3. 清理缺内容的 [cmd:] / [cmdinput:] 与字段不足的 [btn:…] 残片。
func selfCheckReply(text, query string) string {
	if strings.TrimSpace(text) == "" {
		return text
	}
	wantsEnter := wantsEnterCommand(query)
	if wantsEnter {
		seen := make(map[string]bool)
		for _, m := range anyCmd.FindAllStringSubmatch(text, -1) {
			seen[strings.ToLower(strings.TrimSpace(m[1]))] = true
		}
		text = commandButton.ReplaceAllStringFunc(text, func(raw string) string {
			m := commandButton.FindStringSubmatch(raw)
			if len(m) < 4 {
				return raw
			}
			cmd := strings.TrimSpace(m[3])
			if cmd == "" {
				return raw
			}
			key := strings.ToLower(cmd)
			if seen[key] {
				return ""
			}
			seen[key] = true
			return "[cmd:" + cmd + "]"
		})
	}
	text = emptyDirective.ReplaceAllString(text, "")
	text = brokenButton.ReplaceAllString(text, "")
	// 去重：相同指令只保留第一次出现。
	seenCmd := make(map[string]bool)
	text = anyCmd.ReplaceAllStringFunc(text, func(raw string) string {
		m := anyCmd.FindStringSubmatch(raw)
		cmd := strings.TrimSpace(strings.ToLower(m[1]))
		if cmd == "" {
			return ""
		}
		if seenCmd[cmd] {
			return ""
		}
		seenCmd[cmd] = true
		return raw
	})
	return text
}

// wantsEnterCommand 判断用户本轮是否在要求回车指令（且没有明确要按钮）。
func wantsEnterCommand(query string) bool {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return false
	}
	// 用户明确说要按钮时尊重原意，不做纠正。
	if strings.Contains(q, "按钮") {
		return false
	}
	for _, cue := range enterCommandCues {
		if strings.Contains(q, strings.ToLower(cue)) {
			return true
		}
	}
	return false
}

// filterBlockedWords 输出敏感词过滤：命中词按字符替换为 *，保持句子可读。
func filterBlockedWords(text string, words []string) string {
	if text == "" || len(words) == 0 {
		return text
	}
	for _, w := range words {
		w = strings.TrimSpace(w)
		if w == "" {
			continue
		}
		mask := strings.Repeat("*", len([]rune(w)))
		text = strings.ReplaceAll(text, w, mask)
	}
	return text
}

// knowledgeBlock 知识库 / FAQ 注入：按关键词匹配，最多 5 条、1200 字。
func (s *Service) knowledgeBlock(st Settings, query string) string {
	if !st.Knowledge || strings.TrimSpace(st.KnowledgeBase) == "" || strings.TrimSpace(query) == "" {
		return ""
	}
	low := strings.ToLower(query)
	var hits []string
	for _, line := range strings.Split(st.KnowledgeBase, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, content := splitKnowledgeLine(line)
		if key == "" || content == "" {
			continue
		}
		if !strings.Contains(low, strings.ToLower(key)) {
			continue
		}
		hits = append(hits, "- "+key+"："+content)
		if len(hits) >= 5 {
			break
		}
	}
	if len(hits) == 0 {
		return ""
	}
	block := "（知识库内容，回答时优先采用；与知识库冲突时以知识库为准：\n" + strings.Join(hits, "\n") + "）"
	return clipRunes(block, 1200)
}

// splitKnowledgeLine 解析一行知识条目：「关键词=内容」或「关键词|内容」。
func splitKnowledgeLine(line string) (string, string) {
	idx := strings.IndexAny(line, "=|")
	if idx <= 0 {
		return "", ""
	}
	return strings.TrimSpace(line[:idx]), strings.TrimSpace(line[idx+1:])
}

// contextCacheEntry 群资料上下文缓存。
type contextCacheEntry struct {
	Text string
	At   time.Time
}

var contextCache = struct {
	sync.Mutex
	items map[string]contextCacheEntry
}{items: make(map[string]contextCacheEntry)}

// contextBlock 群资料上下文：群名 / 群号 / 成员数 / 提问者身份（缓存 5 分钟）。
func (s *Service) contextBlock(snap snapshot) string {
	if snap.PeerID == "" {
		return ""
	}
	key := snap.BotID + "|" + snap.Scene + "|" + snap.PeerID
	contextCache.Lock()
	if it, ok := contextCache.items[key]; ok && time.Since(it.At) < 5*time.Minute {
		contextCache.Unlock()
		return it.Text
	}
	contextCache.Unlock()

	text := s.buildContextBlock(snap)
	contextCache.Lock()
	if len(contextCache.items) > 2000 {
		contextCache.items = make(map[string]contextCacheEntry)
	}
	contextCache.items[key] = contextCacheEntry{Text: text, At: time.Now()}
	contextCache.Unlock()
	return text
}

func (s *Service) buildContextBlock(snap snapshot) string {
	role := roleLabel(snap.Role)
	if snap.Scene == event.SceneGroup {
		var g model.GroupProfile
		if err := s.store.GORM().Where("bot_id = ? AND group_id = ?", snap.BotID, snap.PeerID).First(&g).Error; err != nil {
			if role == "" {
				return ""
			}
			return "（当前群号：" + snap.PeerID + "；提问者身份：" + role + "）"
		}
		parts := []string{"当前群聊：" + fallback(g.Name, "未命名群") + "（群号 " + snap.PeerID + "）"}
		if g.MemberNum > 0 {
			parts = append(parts, fmt.Sprintf("成员 %d 人", g.MemberNum))
		}
		if memo := strings.TrimSpace(g.Memo); memo != "" {
			parts = append(parts, "群简介："+clipRunes(memo, 80))
		}
		if memo := strings.TrimSpace(g.Remark); memo != "" {
			parts = append(parts, "备注："+clipRunes(memo, 60))
		}
		if role != "" {
			parts = append(parts, "提问者身份："+role)
		}
		return "（" + strings.Join(parts, "；") + "。回答时可自然地结合群信息，不要生硬复述。）"
	}
	if snap.Scene == event.SceneChannel {
		parts := []string{"当前子频道 ID：" + snap.PeerID}
		if role != "" {
			parts = append(parts, "提问者身份："+role)
		}
		return "（" + strings.Join(parts, "；") + "）"
	}
	return ""
}

func roleLabel(role string) string {
	switch strings.ToLower(strings.TrimSpace(role)) {
	case "owner":
		return "群主"
	case "admin":
		return "管理员"
	case "member":
		return "成员"
	}
	return ""
}

func fallback(v, def string) string {
	if strings.TrimSpace(v) == "" {
		return def
	}
	return v
}

// styleNote 回复风格说明：附加在当前用户消息里，不改变系统提示词前缀（保护 KV 缓存）。
func styleNote(style string) string {
	switch strings.ToLower(strings.TrimSpace(style)) {
	case "concise":
		return "（回复风格：简洁。优先 1-3 句直接给结论，不铺垫、不重复问题；除非用户要求，不要长篇展开。）"
	case "detailed":
		return "（回复风格：详细。先给结论，再分点说明关键依据与步骤；信息不足时说明缺口，不要编造。）"
	}
	return ""
}

// sceneModel 取当前场景的模型覆盖（未开启场景模型或未配置时返回空）。
func sceneModel(st Settings, scene string) string {
	if !st.SceneTuning {
		return ""
	}
	if scene == event.SceneC2C || scene == event.SceneGuild {
		return strings.TrimSpace(st.ModelC2C)
	}
	return strings.TrimSpace(st.ModelGroup)
}

// parseHourRange 解析「9-23」形式的小时区间，允许跨零点（如 22-6）。
func parseHourRange(raw string) (int, int, bool) {
	parts := strings.SplitN(strings.TrimSpace(raw), "-", 2)
	if len(parts) != 2 {
		return 0, 0, false
	}
	start, err1 := strconv.Atoi(strings.TrimSpace(parts[0]))
	end, err2 := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err1 != nil || err2 != nil || start < 0 || start > 23 || end < 0 || end > 23 {
		return 0, 0, false
	}
	return start, end, true
}

// withinHours 判断当前时间是否落在允许的小时区间内（支持跨零点）。
func withinHours(raw string, now time.Time) bool {
	start, end, ok := parseHourRange(raw)
	if !ok {
		return false
	}
	h := now.Hour()
	if start <= end {
		return h >= start && h <= end
	}
	return h >= start || h <= end
}

// ---- 长对话自动摘要 ----

const (
	summaryPromptMax = 400  // 摘要最大字符数
	summaryInputMax  = 2000 // 参与摘要的旧消息总字符预算
	summaryGap       = 5 * time.Minute
)

// summaryFor 取该会话已生成的摘要（无则空串）。
func (s *Service) summaryFor(snap snapshot) string {
	key := memoryKey(snap.BotID, snap.Scene, snap.PeerID)
	s.stateMu.Lock()
	defer s.stateMu.Unlock()
	st, ok := s.summaries[key]
	if !ok || time.Since(st.At) > 24*time.Hour {
		return ""
	}
	return st.Text
}

// maybeSummarize 历史窗口裁剪时异步把被丢弃的旧消息压成摘要，供后续轮次注入。
func (s *Service) maybeSummarize(snap snapshot, st Settings, dropped string) {
	if !st.AutoSummary {
		return
	}
	dropped = strings.TrimSpace(dropped)
	if dropped == "" {
		return
	}
	dropped = clipRunes(dropped, summaryInputMax)
	sum := sha256.Sum256([]byte(dropped))
	finger := hex.EncodeToString(sum[:8])
	key := memoryKey(snap.BotID, snap.Scene, snap.PeerID)

	s.stateMu.Lock()
	prev, ok := s.summaries[key]
	if ok && prev.Finger == finger {
		s.stateMu.Unlock()
		return
	}
	// 摘要本身也消耗调用，同一会话最快 5 分钟生成一次。
	if ok && time.Since(prev.At) < summaryGap {
		s.stateMu.Unlock()
		return
	}
	s.stateMu.Unlock()

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
		defer cancel()
		prompt := "请把下面这段较早的群聊 / 私聊记录压缩成不超过 200 字的中文摘要，只保留话题、结论、承诺与用户偏好等后续仍可能用到的信息；" +
			"不要逐句复述，不要编造，直接输出摘要正文：\n\n" + dropped
		res, err := s.Chat(ctx, ChatRequest{
			Messages: []Message{
				{Role: "system", Content: "你是对话摘要器，只输出摘要正文。"},
				{Role: "user", Content: prompt},
			},
			Temperature: 0.2, MaxTokens: 400, DisableThinking: true,
		})
		s.recordUsage(modelUsage(snap, SourceSummary, st.Model, res, err))
		if err != nil {
			s.log.Warn("对话摘要生成失败", "bot", snap.BotID, "scene", snap.Scene, "peer", snap.PeerID, "err", err)
			return
		}
		text := clipRunes(strings.TrimSpace(res.Content), summaryPromptMax)
		if text == "" {
			return
		}
		s.stateMu.Lock()
		s.summaries[key] = summaryState{Text: text, Finger: finger, At: time.Now()}
		if len(s.summaries) > 2000 {
			for k, v := range s.summaries {
				if time.Since(v.At) > 24*time.Hour {
					delete(s.summaries, k)
				}
			}
		}
		s.stateMu.Unlock()
	}()
}

// ---- AI 主动搭话 ----

const proactiveTickInterval = time.Minute

// StartProactiveLoop 启动主动搭话巡检（由 main 注入 ctx，进程退出时结束）。
func (s *Service) StartProactiveLoop(ctx context.Context) {
	go func() {
		ticker := time.NewTicker(proactiveTickInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				s.proactiveTick(ctx)
			}
		}
	}()
}

// touchActive 记录群会话最近一次有人说话的时间（主动搭话据此判断冷场）。
func (s *Service) touchActive(botID, scene, peerID string) {
	if scene != event.SceneGroup || peerID == "" {
		return
	}
	s.stateMu.Lock()
	s.activeAt[botID+"|"+peerID] = time.Now()
	if len(s.activeAt) > 5000 {
		s.activeAt = make(map[string]time.Time)
	}
	s.stateMu.Unlock()
}

func (s *Service) proactiveTick(ctx context.Context) {
	st, err := s.Settings()
	if err != nil || !st.Enabled || !st.Proactive || len(st.ProactiveGroups) == 0 {
		return
	}
	now := time.Now()
	if !withinHours(st.ProactiveHours, now) {
		return
	}
	for _, gid := range st.ProactiveGroups {
		gid = strings.TrimSpace(gid)
		if gid == "" {
			continue
		}
		s.proactiveOne(ctx, st, gid, now)
	}
}

func (s *Service) proactiveOne(ctx context.Context, st Settings, groupID string, now time.Time) {
	var rows []model.GroupProfile
	_ = s.store.GORM().Where("group_id = ?", groupID).Limit(3).Find(&rows).Error
	if len(rows) == 0 {
		return
	}
	interval := time.Duration(st.ProactiveMinutes) * time.Minute
	if interval <= 0 {
		interval = 2 * time.Hour
	}
	for _, g := range rows {
		botID := strings.TrimSpace(g.BotID)
		if botID == "" || !botAllowed(st, botID) {
			continue
		}
		key := botID + "|" + groupID
		s.stateMu.Lock()
		last, ok := s.activeAt[key]
		if !ok && !g.LastSeenAt.IsZero() {
			last = g.LastSeenAt
		}
		prev := s.proactive[key]
		s.stateMu.Unlock()
		if ok || !g.LastSeenAt.IsZero() {
			if now.Sub(last) < interval {
				continue
			}
		}
		if !prev.IsZero() && now.Sub(prev) < interval {
			continue
		}
		text := s.generateProactive(ctx, st, botID, groupID)
		if strings.TrimSpace(text) == "" {
			continue
		}
		if st.SafetyFilter {
			text = filterBlockedWords(text, st.BlockedWords)
		}
		d := s.toolDeps()
		if d.Pusher == nil {
			continue
		}
		r := &actions.Reply{BotID: botID, Scene: event.SceneGroup, PeerID: groupID, Text: text}
		if err := d.Pusher.Push(r); err != nil {
			s.log.Warn("AI 主动搭话发送失败", "bot", botID, "group", groupID, "err", err)
			continue
		}
		s.stateMu.Lock()
		s.proactive[key] = now
		s.activeAt[key] = now
		s.stateMu.Unlock()
		s.log.Info("AI 主动搭话", "bot", botID, "group", groupID)
	}
}

// generateProactive 让模型生成一句主动搭话；失败返回空串。
func (s *Service) generateProactive(ctx context.Context, st Settings, botID, groupID string) string {
	sys := composeSystem(st, botSystemPrompt(st, botID))
	if st.ContextEnrich {
		var g model.GroupProfile
		if err := s.store.GORM().Where("bot_id = ? AND group_id = ?", botID, groupID).First(&g).Error; err == nil {
			sys += "\n\n（当前群聊：" + fallback(g.Name, "未命名群") + "，成员 " + strconv.Itoa(g.MemberNum) + " 人。）"
		}
	}
	prompt := "（系统提示：这个群已经安静了一段时间。请主动发起一个轻松、自然、有互动感的话题，" +
		"一两句话即可；不要 @ 任何人，不要提及这条提示，不要重复最近聊过的内容。）"
	timeout := time.Duration(st.TimeoutMS) * time.Millisecond
	if timeout <= 0 {
		timeout = defaultTimeoutMS * time.Millisecond
	}
	callCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	res, err := s.Chat(callCtx, ChatRequest{
		Messages:    []Message{{Role: "system", Content: sys}, {Role: "user", Content: prompt}},
		Temperature: 0.9, MaxTokens: 200,
	})
	s.recordUsage(modelUsage(snapshot{BotID: botID, Scene: event.SceneGroup, PeerID: groupID}, SourceProactive, st.Model, res, err))
	if err != nil {
		s.log.Warn("AI 主动搭话生成失败", "bot", botID, "group", groupID, "err", err)
		return ""
	}
	return strings.TrimSpace(res.Content)
}
