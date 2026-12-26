package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"strings"
	"sync"
	"time"

	"lqbot/internal/model"
)

// 长期记忆：从对话文本中提取稳定信息（偏好 / 习惯 / 身份 / 要求）并跨会话召回。
// 只处理文本，不解析图片与文件；敏感信息在提取环节过滤，不落库。

const (
	memoryKindProfile      = "profile"      // 身份：称呼、职业、所在领域
	memoryKindPreference   = "preference"   // 偏好：口味、风格、喜欢 / 讨厌
	memoryKindHabit        = "habit"        // 习惯：作息、常用做法
	memoryKindRequirement  = "requirement"  // 长期要求：对助手的称呼、输出格式、禁忌
	memoryKindRelationship = "relationship" // 人际关系：亲友、同事及与用户的关系
	memoryKindGoal         = "goal"         // 目标计划：正在做的事、长期目标
	memoryKindKnowledge    = "knowledge"    // 知识技能：擅长的领域、正在学习的内容

	memoryMinWeight   = 0.15 // 低于该强度的记忆不再召回
	memoryForgetDays  = 180  // 长期未使用则遗忘
	memoryDecayDays   = 45.0 // 强度衰减半衰周期
	memoryBoostHit    = 0.05 // 每次召回后的强度回补
	memoryBoostLearn  = 0.15 // 再次提及同一信息时的强度回补
	memoryMaxContent  = 120
	memoryExtractGap  = 2 * time.Minute // 同一用户提取节流
	memoryExtractWait = 30 * time.Second
)

// memoryDraft 模型输出的提取结果。
type memoryDraft struct {
	Kind     string   `json:"kind"`
	Content  string   `json:"content"`
	Keywords []string `json:"keywords"`
}

// 敏感信息过滤：命中即丢弃，不写入长期记忆。
var (
	sensitiveRe = []*regexp.Regexp{
		regexp.MustCompile(`\d{17}[\dXx]`),            // 身份证
		regexp.MustCompile(`\d{16,19}`),               // 银行卡
		regexp.MustCompile(`1[3-9]\d{9}`),             // 手机号
		regexp.MustCompile(`[\w.+-]+@[\w-]+\.[\w.]+`), // 邮箱
	}
	sensitiveWords = []string{"密码", "口令", "验证码", "身份证", "银行卡", "家庭住址", "住在", "密钥", "token", "api key"}
)

// memoryThrottle 提取节流（键为机器人 + 用户）。
var memoryThrottle = struct {
	sync.Mutex
	last map[string]time.Time
}{last: make(map[string]time.Time)}

// learnAsync 从一轮对话中异步提取长期记忆（失败静默，不影响回复链路）。
func (s *Service) learnAsync(snap snapshot, st Settings, userText, reply string) {
	if !st.LongMemory || snap.UserID == "" {
		return
	}
	userText, reply = strings.TrimSpace(userText), strings.TrimSpace(reply)
	if userText == "" || reply == "" {
		return
	}
	// 附加说明（@ / 引用 / 语音标注）不属于用户原话，提取前剔除，避免把第三方信息记到用户名下。
	userText = stripQueryDecorations(userText)
	if userText == "" {
		return
	}
	key := snap.BotID + "|" + snap.UserID
	memoryThrottle.Lock()
	// 用户显式要求记住 / 修正信息时不受节流限制，避免「说过了却没更新」。
	if !memoryCue(userText) {
		if t, ok := memoryThrottle.last[key]; ok && time.Since(t) < memoryExtractGap {
			memoryThrottle.Unlock()
			return
		}
	}
	memoryThrottle.last[key] = time.Now()
	if len(memoryThrottle.last) > 5000 {
		memoryThrottle.last = make(map[string]time.Time)
	}
	memoryThrottle.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), memoryExtractWait)
	defer cancel()

	prompt := fmt.Sprintf(`你是记忆提取器。从下面这轮对话中提取关于「用户本人」的稳定信息。
只输出 JSON 数组，不要任何解释；没有可提取内容时输出 []。
元素格式：{"kind":"profile|preference|habit|requirement|relationship|goal|knowledge","content":"一句话描述","keywords":["关键词1","关键词2"]}
类型说明：profile=身份（称呼/职业/所在领域），preference=偏好，habit=习惯，requirement=对助手的长期要求或禁忌，relationship=人际关系，goal=目标计划，knowledge=知识技能。
规则：
1. 只要用户透露了称呼、身份、职业、所在领域、兴趣、口味、作息、沟通偏好、对助手的要求、人际关系、目标或擅长领域等任意一项，就应记录；哪怕只有一条也要输出数组；
2. content 不超过 60 字，必须是可复用的结论，不要照抄对话原文；
3. 严格区分主语：只有明确说的是用户本人，才能记为 profile / preference / habit / knowledge；用户说的是朋友、家人、同事等第三方时，只能记为 relationship，且 content 必须写清「用户的朋友 XX……」；无法判断主语时不要记录；
4. 用户明确纠正旧信息时（如「以后叫我 XX」「别再说我是老师」），必须输出新的结论，用它替换旧结论；
5. 不提取一次性话题、情绪、与用户本人及人际关系无关的内容；
6. 严禁提取证件号、住址、密码、验证码、银行卡、手机号、邮箱、账号口令、健康隐私等敏感信息；
7. keywords 提供 2-4 个便于检索的短词。

对话：
用户：%s
助手：%s`, userText, reply)

	msgs := []Message{
		{Role: "system", Content: "你只输出 JSON 数组，不要输出其他内容。"},
		{Role: "user", Content: prompt},
	}
	res, err := s.Chat(ctx, ChatRequest{Messages: msgs, Temperature: 0.2, MaxTokens: 800, DisableThinking: true})
	// 提取本身也消耗 token，计入用量统计（来源 memory），避免后台统计偏低。
	s.recordUsage(modelUsage(snap, SourceMemory, st.Model, res, err))
	if err != nil {
		s.log.Warn("长期记忆提取失败", "bot", snap.BotID, "user", snap.UserID, "err", err)
		return
	}
	drafts := parseMemoryDrafts(res.Content)
	if len(drafts) == 0 {
		// [] / 空输出属于「本轮没有可提取内容」，只有真正的非法输出才告警。
		if memoryOutputEmpty(res.Content) {
			s.log.Debug("长期记忆本轮无可提取内容", "bot", snap.BotID, "user", snap.UserID)
		} else {
			s.log.Warn("长期记忆解析失败", "bot", snap.BotID, "user", snap.UserID, "raw", clipRunes(res.Content, 120))
		}
		return
	}
	if err := s.storeMemories(snap.BotID, snap.UserID, drafts, st.LongMemoryMax); err != nil {
		s.log.Warn("长期记忆写入失败", "bot", snap.BotID, "user", snap.UserID, "err", err)
		return
	}
	s.log.Info("长期记忆提取完成", "bot", snap.BotID, "user", snap.UserID, "count", len(drafts))
}

// stripQueryDecorations 去掉注入给模型的附加说明（@ / 引用 / 语音标注），只保留用户原话，
// 避免把「用户 @ 了某某」这类结构信息当成关于用户的稳定事实。
func stripQueryDecorations(text string) string {
	if text == "" {
		return text
	}
	out := make([]string, 0, 4)
	for _, line := range strings.Split(text, "\n") {
		t := strings.TrimSpace(line)
		if t == "" {
			continue
		}
		if t == voiceNote || strings.HasPrefix(t, "（语音消息") || strings.HasPrefix(t, "（本轮消息") {
			continue
		}
		out = append(out, line)
	}
	return strings.TrimSpace(strings.Join(out, "\n"))
}

// memoryCue 用户显式表达「记住 / 纠正」的意图：这类内容跳过节流，保证及时更新。
func memoryCue(text string) bool {
	for _, w := range []string{"记住", "记一下", "以后叫", "以后称呼", "叫我", "别叫", "不要叫", "我叫", "我是", "我喜欢", "我不喜欢", "我的名字", "我的职业", "我住"} {
		if strings.Contains(text, w) {
			return true
		}
	}
	return false
}

// memoryOutputEmpty 判断模型是否明确表示「本轮无可提取内容」（空串或 []，允许代码块包裹）。
func memoryOutputEmpty(text string) bool {
	t := strings.TrimSpace(text)
	t = strings.TrimPrefix(t, "```json")
	t = strings.TrimPrefix(t, "```")
	t = strings.TrimSuffix(t, "```")
	t = strings.TrimSpace(t)
	return t == "" || t == "[]"
}

// clipRunes 按字符截断日志内容，避免超长输出刷屏。
func clipRunes(text string, max int) string {
	runes := []rune(strings.TrimSpace(text))
	if len(runes) <= max {
		return string(runes)
	}
	return string(runes[:max]) + "…"
}

// normalizeKind 归一记忆类型：兼容模型输出的中文类型与别名。
func normalizeKind(kind string) string {
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case memoryKindProfile, "identity", "身份", "资料":
		return memoryKindProfile
	case memoryKindHabit, "习惯", "惯例":
		return memoryKindHabit
	case memoryKindRequirement, "要求", "规则", "指令", "禁忌":
		return memoryKindRequirement
	case memoryKindRelationship, "关系", "人际", "社交":
		return memoryKindRelationship
	case memoryKindGoal, "目标", "计划", "打算":
		return memoryKindGoal
	case memoryKindKnowledge, "知识", "技能", "专长", "学习":
		return memoryKindKnowledge
	}
	return memoryKindPreference
}

// parseMemoryDrafts 解析模型输出：容忍代码块包裹，以及只返回单个对象的情况。
func parseMemoryDrafts(text string) []memoryDraft {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	if i := strings.Index(text, "["); i >= 0 {
		if j := strings.LastIndex(text, "]"); j > i {
			var drafts []memoryDraft
			if err := json.Unmarshal([]byte(text[i:j+1]), &drafts); err == nil {
				return drafts
			}
		}
	}
	// 兼容模型只输出一个对象而非数组
	if i := strings.Index(text, "{"); i >= 0 {
		if j := strings.LastIndex(text, "}"); j > i {
			var one memoryDraft
			if err := json.Unmarshal([]byte(text[i:j+1]), &one); err == nil {
				return []memoryDraft{one}
			}
		}
	}
	return nil
}

// storeMemories 去重入库并执行容量淘汰。
func (s *Service) storeMemories(botID, userID string, drafts []memoryDraft, max int) error {
	if max <= 0 {
		max = 50
	}
	db := s.store.GORM()
	var existing []model.AIMemory
	if err := db.Where("bot_id = ? AND user_id = ?", botID, userID).Find(&existing).Error; err != nil {
		return err
	}
	now := time.Now()
	for _, d := range drafts {
		content := strings.TrimSpace(d.Content)
		if content == "" || sensitiveContent(content) {
			continue
		}
		if len([]rune(content)) > memoryMaxContent {
			content = string([]rune(content)[:memoryMaxContent])
		}
		kind := normalizeKind(d.Kind)
		keywords := cleanKeywords(d.Keywords)
		dup := findSimilar(existing, keywords, kind)
		if dup != nil {
			// 同类记忆被再次提取：视为用户的最新说法，直接覆盖旧结论，
			// 否则「改称呼」这类修正永远停留在旧内容上。
			if dup.Kind == kind && dup.Content != content {
				dup.Content = content
			}
			dup.Weight = math.Min(1, dup.Weight+memoryBoostLearn)
			dup.Keywords = mergeKeywords(dup.Keywords, keywords)
			dup.UpdatedAt = now
			if err := db.Save(dup).Error; err != nil {
				return err
			}
			continue
		}
		row := model.AIMemory{
			BotID: botID, UserID: userID, Kind: kind, Content: content,
			Keywords: strings.Join(keywords, " "), Weight: 0.6,
			LastUsedAt: now, CreatedAt: now, UpdatedAt: now,
		}
		if err := db.Create(&row).Error; err != nil {
			return err
		}
		existing = append(existing, row)
	}
	return s.trimMemories(botID, userID, max)
}

// trimMemories 超出上限时淘汰强度最低的记忆。
func (s *Service) trimMemories(botID, userID string, max int) error {
	db := s.store.GORM()
	var count int64
	if err := db.Model(&model.AIMemory{}).Where("bot_id = ? AND user_id = ?", botID, userID).Count(&count).Error; err != nil {
		return err
	}
	if int(count) <= max {
		return nil
	}
	var old []model.AIMemory
	if err := db.Where("bot_id = ? AND user_id = ?", botID, userID).
		Order("weight ASC, last_used_at ASC").Limit(int(count) - max).Find(&old).Error; err != nil {
		return err
	}
	ids := make([]uint64, 0, len(old))
	for _, m := range old {
		ids = append(ids, m.ID)
	}
	return db.Where("id IN ?", ids).Delete(&model.AIMemory{}).Error
}

// RecallMemories 召回与当前问题相关的长期记忆（话题不相关则不注入）。
func (s *Service) RecallMemories(botID, userID, query string, limit int) []model.AIMemory {
	if botID == "" || userID == "" || limit <= 0 || strings.TrimSpace(query) == "" {
		return nil
	}
	db := s.store.GORM()
	var rows []model.AIMemory
	if err := db.Where("bot_id = ? AND user_id = ?", botID, userID).Find(&rows).Error; err != nil {
		return nil
	}
	now := time.Now()
	type scored struct {
		m     model.AIMemory
		score float64
	}
	ranked := make([]scored, 0, len(rows))
	for _, m := range rows {
		eff := effectiveWeight(m, now)
		if eff < memoryMinWeight {
			continue
		}
		match := keywordMatch(m.Keywords, query)
		// 身份 / 长期要求属于必须始终生效的约束（如称呼、称呼变更），
		// 不依赖关键词命中也要注入，否则改了称呼也不会被模型看到。
		if match <= 0 && m.Kind != memoryKindProfile && m.Kind != memoryKindRequirement {
			continue
		}
		score := eff + match*0.5
		if match <= 0 {
			score = eff * 0.6
		}
		ranked = append(ranked, scored{m: m, score: score})
	}
	// 按得分降序取前 limit 条
	for i := 1; i < len(ranked); i++ {
		for j := i; j > 0 && ranked[j].score > ranked[j-1].score; j-- {
			ranked[j], ranked[j-1] = ranked[j-1], ranked[j]
		}
	}
	if len(ranked) > limit {
		ranked = ranked[:limit]
	}
	out := make([]model.AIMemory, 0, len(ranked))
	for _, r := range ranked {
		out = append(out, r.m)
	}
	if len(out) > 0 {
		go s.touchMemories(out)
	}
	return out
}

// touchMemories 回补命中记忆的强度（异步，避免阻塞对话）。
func (s *Service) touchMemories(rows []model.AIMemory) {
	db := s.store.GORM()
	now := time.Now()
	for _, m := range rows {
		weight := math.Min(1, m.Weight+memoryBoostHit)
		db.Model(&model.AIMemory{}).Where("id = ?", m.ID).
			Updates(map[string]any{"weight": weight, "hits": m.Hits + 1, "last_used_at": now})
	}
}

// effectiveWeight 按最近使用时间做指数衰减，并懒清理已遗忘的记忆。
func effectiveWeight(m model.AIMemory, now time.Time) float64 {
	last := m.LastUsedAt
	if last.IsZero() {
		last = m.UpdatedAt
	}
	if last.IsZero() {
		last = m.CreatedAt
	}
	days := now.Sub(last).Hours() / 24
	if days < 0 {
		days = 0
	}
	eff := m.Weight * math.Exp(-days/memoryDecayDays)
	if days > memoryForgetDays {
		eff = 0
	}
	return eff
}

// memoryPromptBlock 把召回结果拼进当前提问（放在用户消息内，不影响历史前缀缓存）。
func memoryPromptBlock(rows []model.AIMemory) string {
	if len(rows) == 0 {
		return ""
	}
	// 按更新时间由新到旧展示，修正后的结论排在前面。
	sorted := make([]model.AIMemory, len(rows))
	copy(sorted, rows)
	for i := 1; i < len(sorted); i++ {
		for j := i; j > 0 && sorted[j].UpdatedAt.After(sorted[j-1].UpdatedAt); j-- {
			sorted[j], sorted[j-1] = sorted[j-1], sorted[j]
		}
	}
	var sb strings.Builder
	sb.WriteString("【长期记忆】以下是你在以往对话中了解到的关于该用户的信息，仅在与本次提问相关时自然使用，不要生硬复述；记忆可能过时，若与用户当前说法冲突，一律以用户当前说法为准；若记忆中的称呼与平台昵称不一致，优先使用用户明确指定的称呼：\n")
	for _, m := range sorted {
		sb.WriteString("- ")
		sb.WriteString(m.Content)
		sb.WriteString("\n")
	}
	return sb.String()
}

// ListLongMemories 分页查询长期记忆（后台可视化）。
// query 非空时按用户 ID 或记忆内容关键词模糊匹配。
func (s *Service) ListLongMemories(botID, userID, query string, page, size int) ([]model.AIMemory, int64, error) {
	if page < 1 {
		page = 1
	}
	if size <= 0 {
		size = 20
	}
	if size > 200 {
		size = 200
	}
	db := s.store.GORM().Model(&model.AIMemory{})
	if b := strings.TrimSpace(botID); b != "" {
		db = db.Where("bot_id = ?", b)
	}
	if u := strings.TrimSpace(userID); u != "" {
		db = db.Where("user_id = ?", u)
	}
	if q := strings.TrimSpace(query); q != "" {
		like := "%" + q + "%"
		db = db.Where("user_id LIKE ? OR content LIKE ?", like, like)
	}
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("ai: 统计长期记忆失败: %w", err)
	}
	rows := make([]model.AIMemory, 0, size)
	if err := db.Order("updated_at DESC").Limit(size).Offset((page - 1) * size).Find(&rows).Error; err != nil {
		return nil, 0, fmt.Errorf("ai: 查询长期记忆失败: %w", err)
	}
	now := time.Now()
	for i := range rows {
		rows[i].Weight = math.Round(effectiveWeight(rows[i], now)*100) / 100
	}
	return rows, total, nil
}

// DeleteLongMemory 删除一条长期记忆。
func (s *Service) DeleteLongMemory(id uint64) error {
	if id == 0 {
		return fmt.Errorf("ai: 记忆 ID 不能为空")
	}
	return s.store.GORM().Delete(&model.AIMemory{}, id).Error
}

// ClearLongMemories 清空某机器人下某用户的长期记忆（用户标识必填，避免误删）。
func (s *Service) ClearLongMemories(botID, userID string) (int64, error) {
	botID, userID = strings.TrimSpace(botID), strings.TrimSpace(userID)
	if botID == "" || userID == "" {
		return 0, fmt.Errorf("ai: 缺少机器人或用户标识")
	}
	res := s.store.GORM().Where("bot_id = ? AND user_id = ?", botID, userID).
		Delete(&model.AIMemory{})
	return res.RowsAffected, res.Error
}

// sensitiveContent 判断文本是否包含敏感信息（命中即不写入）。
func sensitiveContent(text string) bool {
	for _, re := range sensitiveRe {
		if re.MatchString(text) {
			return true
		}
	}
	lower := strings.ToLower(text)
	for _, w := range sensitiveWords {
		if strings.Contains(lower, w) {
			return true
		}
	}
	return false
}

// cleanKeywords 规范化关键词：去重、截断、限制数量。
func cleanKeywords(in []string) []string {
	out := make([]string, 0, len(in))
	seen := map[string]bool{}
	for _, k := range in {
		k = strings.TrimSpace(k)
		if k == "" || len([]rune(k)) > 16 || seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, k)
		if len(out) >= 4 {
			break
		}
	}
	return out
}

// mergeKeywords 合并关键词（最多 6 个）。
func mergeKeywords(existing string, extra []string) string {
	seen := map[string]bool{}
	out := make([]string, 0, 6)
	for _, k := range append(strings.Fields(existing), extra...) {
		if k == "" || seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, k)
		if len(out) >= 6 {
			break
		}
	}
	return strings.Join(out, " ")
}

// findSimilar 判断是否已有相同/相近的同类记忆（关键词重合至少 1 个）。
// 只在同一类型内比较，避免偏好覆盖身份等高价值结论。
func findSimilar(existing []model.AIMemory, keywords []string, kind string) *model.AIMemory {
	if len(keywords) == 0 {
		return nil
	}
	for i := range existing {
		if existing[i].Kind != kind {
			continue
		}
		have := strings.Fields(existing[i].Keywords)
		for _, k := range keywords {
			for _, h := range have {
				if k == h {
					return &existing[i]
				}
			}
		}
	}
	return nil
}

// keywordMatch 统计提问与记忆关键词的匹配数。
func keywordMatch(keywords, query string) float64 {
	if keywords == "" {
		return 0
	}
	query = strings.ToLower(query)
	hits := 0
	for _, k := range strings.Fields(keywords) {
		if k != "" && strings.Contains(query, strings.ToLower(k)) {
			hits++
		}
	}
	return float64(hits)
}
