package ai

import (
	"fmt"
	"regexp"
	"strings"

	"lqbot/internal/actions"
	"lqbot/internal/event"
	"lqbot/internal/rich"
)

// maxButtons 单条回复最多保留的按钮数（平台键盘上限 5 行 × 5 列）。
const maxButtons = 25

// localInvalidMarker 匹配解析失败后残留在正文里的组件标记：
// 正常情况下合法标记会被 rich.Parse 解析成消息段，仍留在文本里的说明写法不合法
// （如 [btn:xxx] 字段缺失、[at:] 为空），直接剔除避免用户看到原始标记。
var localInvalidMarker = regexp.MustCompile(`(?i)\[(?:btn|button|at|face|emoji|cmdinput|cmdin|img|image|video|voice|file|ch|channel):[^\[\]]*\]`)

// cardMarker 图文卡片标记：[card:标题|描述|封面图URL|跳转链接]（封面可省略）。
var cardMarker = regexp.MustCompile(`(?is)\[card:([^\[\]]*)\]`)

// mdImage Markdown 图片语法：模型常输出 ![alt](url)，统一转成 [img:url] 组件；
// 平台素材链接 qqbot-media:// 同样按图片处理（只能走 Markdown 引用发送）。
var mdImage = regexp.MustCompile(`!\[[^\]\n]*\]\(\s*((?:https?|qqbot-media)://[^\s()<>]+)(?:\s+"[^"]*")?\s*\)`)

// fencedBlock Markdown 代码块（含语言标注）。
var fencedBlock = regexp.MustCompile("(?s)```[^\\n]*\\n(.*?)```")

// historyIDMarker 模型可能照抄上下文里的 [消息ID:xxx] 标注，发送前统一剔除。
var historyIDMarker = regexp.MustCompile(`(?i)\[\s*消息\s*ID\s*:[^\]\n]{1,200}\]\s*`)

// outboundOptions 回复投递选项（由全局配置与动作参数组合而成）。
type outboundOptions struct {
	Markdown   bool   // 以 Markdown 发送
	Rich       bool   // 解析富文本组件（图片 / @ / 按钮 / 参数指令）
	AtSender   bool   // 群聊先 @ 发送者
	Stream     bool   // 单聊流式输出
	Quote      bool   // 引用消息（message_reference）
	QuoteMsgID string // 引用目标的引用索引（群/单聊 REFIDX，频道为消息 id）；为空表示引用触发消息
	SelfCheck  bool   // 发送前自检并纠正组件标记
	Safety     bool   // 输出敏感词过滤
	Blocked    []string
}

// mergeAttachments 把发送类工具产生的媒体标记合并进回复正文。
// 合并后必须强制开启富文本解析（Rich），否则标记会原样发给用户。
func mergeAttachments(content string, attachments []string) (string, bool) {
	if len(attachments) == 0 {
		return content, false
	}
	// 标记紧跟在正文后面，不再额外插入空行：解析时标记被移除，
	// 残留的多余换行会让文案下方出现大片空白。
	body := strings.TrimSpace(content)
	markers := strings.Join(attachments, "\n")
	if body == "" {
		return markers, true
	}
	return body + "\n" + markers, true
}

// toolEnv 生成能力工具上下文；后台 Playground 等无会话场景不调用。
func (snap snapshot) toolEnv() *ToolEnv {
	return &ToolEnv{
		BotID: snap.BotID, Scene: snap.Scene, PeerID: snap.PeerID,
		UserID: snap.UserID, MsgID: snap.MsgID, Kind: snap.Kind, Role: snap.Role,
		QuoteID: snap.QuoteID, Query: snap.Query, Images: snap.Images,
	}
}

// optionsFromSettings 由全局配置生成默认投递选项。
func optionsFromSettings(st Settings) outboundOptions {
	return outboundOptions{
		Markdown: st.ReplyMarkdown, Rich: st.RichReply, Quote: st.QuoteMode == QuoteModeAlways,
		SelfCheck: st.SelfCheck, Safety: st.SafetyFilter, Blocked: st.BlockedWords,
	}
}

// buildReply 构造回复：Markdown + 富文本段、纯富文本段或纯文本。
// 开启 Markdown / 富文本 / @发送者时统一先解析组件并做规范化（去重 @ 与按钮、
// 剔除非法标记），避免重复 @、按钮标记漏进正文等问题。
func buildReply(snap snapshot, text string, opt outboundOptions) *actions.Reply {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	// 回复自检：纠正误用的指令按钮、清理残缺 / 重复组件标记。
	if opt.SelfCheck {
		text = strings.TrimSpace(selfCheckReply(text, snap.Query))
	}
	// 输出敏感词过滤：仅处理 AI 出站内容，不影响聊天记录。
	if opt.Safety {
		text = filterBlockedWords(text, opt.Blocked)
	}
	if text == "" {
		return nil
	}
	// 上下文里的消息 id 标注仅供模型定位引用目标，不能出现在回复正文中
	text = strings.TrimSpace(historyIDMarker.ReplaceAllString(text, ""))
	if text == "" {
		return nil
	}
	// 图文卡片：标记单独抽出为一条卡片消息，剩余文字照常投递
	card, text := extractCard(text)
	text = strings.TrimSpace(text)
	if text == "" && card == nil {
		return nil
	}
	// 正文写了彩色文字标记时自动按 Markdown 投递，否则纯文本通道会把颜色去掉
	if !opt.Markdown && rich.HasColorMarkup(text) &&
		(snap.Scene == event.SceneGroup || snap.Scene == event.SceneC2C) {
		opt.Markdown = true
	}
	r := &actions.Reply{
		BotID: snap.BotID, Scene: snap.Scene, PeerID: snap.PeerID,
		MsgID: snap.MsgID, UserID: snap.UserID,
		Card: card,
	}
	// 引用回复：默认引用触发本次回复的消息，也可引用模型指定的历史消息（仅消息类事件有 msg_id）
	if opt.Quote && snap.Kind == event.KindMessage {
		ref := strings.TrimSpace(opt.QuoteMsgID)
		if ref == "" {
			ref = snap.quoteTargetID()
		}
		if ref != "" {
			r.ReferenceMsgID = ref
		}
	}
	// 被动回复二选一：消息类事件只能用 msg_id，只有按钮/互动/通知事件才用 event_id。
	// 同时带上 event_id 会被平台判为「该事件不能回复消息」（频道 40034027）。
	if snap.Kind != event.KindMessage && snap.MsgID == "" {
		r.EventID = snap.EventID
	}
	if text == "" {
		return r
	}
	// 模型常用 Markdown 图片语法，先归一为 [img:] 组件；
	// 有些模型会把图片语法包在 ``` 代码块里，此时去掉围栏只保留图片，避免正文残留 ``` 碎片
	text = mdImage.ReplaceAllString(unwrapImageFences(text), "[img:$1]")
	atSender := opt.AtSender && snap.UserID != "" &&
		(snap.Scene == event.SceneGroup || snap.Scene == event.SceneChannel)
	if !opt.Markdown && !opt.Rich && !atSender {
		r.Text = text
		return r
	}

	segs := normalizeSegments(rich.Parse(text), snap.Scene)
	// 模型有时在已附带媒体的回复里再写「[图片]」「[语音]」占位，会渲染成一行多余文字；
	// 有真实媒体段时直接剔除这些纯占位文本。
	if hasMediaSegment(segs) {
		segs = dropMediaPlaceholders(segs)
	}
	if atSender {
		segs = insertSenderAt(segs, snap.UserID)
	}
	if opt.Markdown {
		// Markdown 正文只保留文字：@ / 表情等组件由消息段交给适配器渲染（避免正文出现
		// 原始标记，也避免与文本链标记重复），媒体与按钮同样不在正文中出现。
		r.Markdown = strings.TrimSpace(bodyText(segs))
		r.Segments = segs
		return r
	}
	if hasRichSegment(segs) {
		r.Segments = segs
		// 回退纯文本：适配器不支持媒体 / 组件段时仍能发出文字部分。
		// 必须去掉尾部空白：媒体标记被移除后留下的换行会渲染成一片空行。
		r.Text = strings.TrimSpace(textOnly(segs))
		return r
	}
	r.Text = strings.TrimSpace(bodyText(segs))
	return r
}

// quoteTargetID 取「引用触发消息」时应填的 message_reference.message_id：
// 群聊 / 单聊只认 message_scene.ext 的 REFIDX 引用索引，用消息 id 引用不会生效；
// 频道消息没有该索引，仍用消息 id。索引缺失时回退消息 id，保持与旧行为一致。
func (snap snapshot) quoteTargetID() string {
	if ref := strings.TrimSpace(snap.MsgIdx); ref != "" {
		return ref
	}
	return strings.TrimSpace(snap.MsgID)
}

// unwrapImageFences 去掉「内容只有 Markdown 图片」的代码块围栏：
// 模型有时会写成 ```markdown\n![图](url)\n```，若原样投递会在正文留下空代码块碎片；
// 真正包含代码的代码块保持原样不动。
func unwrapImageFences(text string) string {
	blocks := fencedBlock.FindAllStringSubmatchIndex(text, -1)
	if len(blocks) == 0 {
		return text
	}
	var sb strings.Builder
	last := 0
	for _, m := range blocks {
		body := text[m[2]:m[3]]
		sb.WriteString(text[last:m[0]])
		if mdImage.MatchString(body) && strings.TrimSpace(mdImage.ReplaceAllString(body, "")) == "" {
			sb.WriteString(body)
		} else {
			sb.WriteString(text[m[0]:m[1]])
		}
		last = m[1]
	}
	sb.WriteString(text[last:])
	return sb.String()
}

// extractCard 从回复文本中取出图文卡片标记（只取第一个）：
// [card:标题|描述|封面图URL|跳转链接] 或 [card:标题|描述|跳转链接]。
// 字段不合法时丢弃标记（不把原始标记发给用户），返回剩余文本。
func extractCard(text string) (*event.Card, string) {
	loc := cardMarker.FindStringSubmatchIndex(text)
	if loc == nil {
		return nil, text
	}
	rest := text[:loc[0]] + text[loc[1]:]
	body := text[loc[2]:loc[3]]
	parts := strings.Split(body, "|")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	title, desc, pic, url := "", "", "", ""
	switch len(parts) {
	case 4:
		title, desc, pic, url = parts[0], parts[1], parts[2], parts[3]
	case 3:
		title, desc, url = parts[0], parts[1], parts[2]
	default:
		return nil, rest
	}
	url, ok := event.CleanURL(url)
	if !ok || !strings.HasPrefix(strings.ToLower(url), "https://") || title == "" || desc == "" {
		return nil, rest
	}
	// 封面地址非法时降级为无封面卡片：平台会直接拒绝 pic_url 无效的卡片消息；
	// 卡片链接只接受 https（http 会被平台以 40011021 拒绝）。
	if pic != "" {
		if cleaned, ok := event.CleanURL(pic); ok && strings.HasPrefix(strings.ToLower(cleaned), "https://") {
			pic = cleaned
		} else {
			pic = ""
		}
	}
	return &event.Card{Type: "tuwen", Title: title, Description: desc, PicURL: pic, URL: url}, rest
}

// cleanMediaURL 规范化媒体地址；素材库引用（media://）与平台素材（qqbot-media://）原样保留。
func cleanMediaURL(raw string) (string, bool) {
	v := strings.TrimSpace(raw)
	low := strings.ToLower(v)
	if strings.HasPrefix(low, "media://") || strings.HasPrefix(low, "qqbot-media://") {
		return v, true
	}
	return event.CleanURL(raw)
}

// normalizeSegments 规范化消息段：
//   - 剔除解析失败残留在正文中的组件标记；
//   - @ 按用户去重（同一用户只保留一次，含 @全体）；
//   - 按钮按标识去重并限制数量，避免平台因重复 id / 超限拒绝整条消息；
//   - 群聊 / 频道不支持文本链指令（40034106 群消息不支持 qqbot-cmd-enter），
//     自动降级为「指令按钮」，点击后仍能发送同一指令。
func normalizeSegments(segs []event.Segment, scene string) []event.Segment {
	out := make([]event.Segment, 0, len(segs))
	atSeen := make(map[string]bool)
	btnSeen := make(map[string]bool)
	mediaSeen := make(map[string]bool)
	buttons := 0
	row := 0
	pendingBreak := false
	for _, s := range segs {
		switch s.Type {
		case "text":
			s.Text = localInvalidMarker.ReplaceAllString(s.Text, "")
			if s.Text == "" {
				continue
			}
			if strings.Contains(s.Text, "\n") {
				pendingBreak = true
			}
			out = append(out, s)
		case "buttonrow":
			row++
			pendingBreak = false
		case "image", "video", "voice", "file":
			// [file:xxx] 把文件名/地址放在 ID 上（rich.Parse 的约定），其余媒体在 URL 上
			addr := strings.TrimSpace(s.URL)
			if s.Type == "file" || addr == "" {
				addr = strings.TrimSpace(s.ID)
			}
			// 平台素材（qqbot-media://）只能作为 Markdown 图片引用，不能当语音/视频/文件上传
			if strings.HasPrefix(strings.ToLower(addr), "qqbot-media://") && s.Type != "image" {
				continue
			}
			// 规范化地址：模型常把 URL 写坏（中文标点、&amp;、未编码字符），
			// 平台 /files 会直接返回 40093010「上传URL错误」；无法修正的直接丢弃。
			clean, ok := cleanMediaURL(addr)
			if !ok {
				continue
			}
			if s.Type == "file" {
				s.ID = clean
			} else {
				s.URL = clean
			}
			// 同一媒体地址只发一份（模型可能同时输出 Markdown 图片与组件标记）
			if mediaSeen[clean] {
				continue
			}
			mediaSeen[clean] = true
			out = append(out, s)
		case "at":
			id := normalizeAtTarget(s.ID)
			if !validAtTarget(id) {
				continue
			}
			key := strings.ToLower(id)
			if atSeen[key] {
				continue
			}
			atSeen[key] = true
			s.ID = id
			out = append(out, s)
		case "cmd", "cmdinput":
			// 文本链指令仅 markdown 支持：单聊可用回车指令与参数指令；
			// 群聊只支持参数指令（cmd-enter 在群聊/文字子频道会被平台拒绝，40034106）；
			// 频道统一降级为等价的指令按钮，避免整条消息被平台拒绝。
			allow := s.Type == "cmdinput" &&
				(scene == event.SceneC2C || scene == event.SceneGroup) ||
				s.Type == "cmd" && scene == event.SceneC2C
			if allow {
				out = append(out, s)
				continue
			}
			label := strings.TrimSpace(s.ID)
			if label == "" {
				label = strings.TrimSpace(s.Text)
			}
			cmd := strings.TrimSpace(s.Text)
			if label == "" || cmd == "" || buttons >= maxButtons {
				continue
			}
			if pendingBreak {
				row++
				pendingBreak = false
			}
			buttons++
			id := fmt.Sprintf("cmd%d", buttons)
			btnSeen[id] = true
			out = append(out, event.Segment{
				Type: "button", ID: id, Text: label, Action: event.ButtonActCommand,
				URL: cmd, Style: event.ButtonStyleBlue, Perm: event.ButtonPermAll, Row: row,
			})
		case "button":
			if buttons >= maxButtons {
				continue
			}
			id := strings.TrimSpace(s.ID)
			if id == "" || btnSeen[strings.ToLower(id)] {
				continue
			}
			btnSeen[strings.ToLower(id)] = true
			buttons++
			if pendingBreak {
				row++
				pendingBreak = false
			}
			if s.Row > row {
				row = s.Row
			}
			s.Row = row
			out = append(out, s)
		default:
			out = append(out, s)
		}
	}
	return out
}

// normalizeAtTarget 修正模型常见的 @ 写法：去掉误带的「ID:」前缀（历史标注格式）。
func normalizeAtTarget(raw string) string {
	id := strings.TrimSpace(raw)
	if len(id) > 3 && strings.EqualFold(id[:3], "id:") {
		id = strings.TrimSpace(id[3:])
	}
	return id
}

// validAtTarget 校验 @ 目标是否为平台可解析的 openid：
// 昵称（中文、空格、@ 等）冒充 ID 时无法真正 @ 到人，直接丢弃避免原样显示成文字。
func validAtTarget(id string) bool {
	if id == "" {
		return false
	}
	if id == "everyone" {
		return true
	}
	for _, r := range id {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
		case r == '-', r == '_', r == '.':
		default:
			return false
		}
	}
	return true
}

// insertSenderAt 在回复开头 @ 发送者：已 @ 过该用户或已 @全体 时不重复插入。
func insertSenderAt(segs []event.Segment, userID string) []event.Segment {
	for _, s := range segs {
		if s.Type != "at" {
			continue
		}
		if s.ID == "everyone" || strings.EqualFold(strings.TrimSpace(s.ID), userID) {
			return segs
		}
	}
	return append([]event.Segment{{Type: "at", ID: userID}, {Type: "text", Text: " "}}, segs...)
}

// textOnly 拼接纯文本段（组件全部丢弃），作为不支持富文本时的回退内容。
func textOnly(segs []event.Segment) string {
	var sb strings.Builder
	for _, seg := range segs {
		if seg.Type != "text" || seg.Text == "" {
			continue
		}
		if sb.Len() > 0 {
			sb.WriteString("\n")
		}
		sb.WriteString(seg.Text)
	}
	return sb.String()
}

// bodyText 按原顺序拼接文字段（保留 Markdown 格式），组件标记不写入正文。
func bodyText(segs []event.Segment) string {
	var sb strings.Builder
	for _, s := range segs {
		if s.Type == "text" {
			sb.WriteString(s.Text)
		}
	}
	return sb.String()
}

// mediaPlaceholderOnly 整段文字只是媒体占位（如「[图片]」「[语音]」）。
var mediaPlaceholderOnly = regexp.MustCompile(`^\s*[\[\(【]?\s*(?:图片|image|images|照片|语音|voice|视频|video|文件|file|表情|emoji)\s*[\]\)】]?\s*$`)

// mediaPlaceholderInline 正文里内嵌的媒体占位（如「我发你[图片]」），有真实媒体时一并剔除。
var mediaPlaceholderInline = regexp.MustCompile(`[\[\(【]\s*(?:图片|image|images|照片|语音|voice|视频|video|文件|file|表情|emoji)\s*[\]\)】]`)

// hasMediaSegment 判断消息段中是否存在真正的媒体段。
func hasMediaSegment(segs []event.Segment) bool {
	for _, s := range segs {
		switch s.Type {
		case "image", "video", "voice", "file":
			return true
		}
	}
	return false
}

// dropMediaPlaceholders 剔除纯媒体占位文字段（保留媒体段与其它正文）。
func dropMediaPlaceholders(segs []event.Segment) []event.Segment {
	out := make([]event.Segment, 0, len(segs))
	for _, s := range segs {
		if s.Type == "text" && mediaPlaceholderOnly.MatchString(s.Text) {
			continue
		}
		if s.Type == "text" && mediaPlaceholderInline.MatchString(s.Text) {
			s.Text = strings.TrimSpace(mediaPlaceholderInline.ReplaceAllString(s.Text, ""))
			if s.Text == "" {
				continue
			}
		}
		out = append(out, s)
	}
	return out
}

// hasMediaPlaceholder 正文里是否出现了「[图片]」这类媒体占位文字。
func hasMediaPlaceholder(text string) bool {
	return mediaPlaceholderInline.MatchString(text) || mediaPlaceholderOnly.MatchString(text)
}

// placeholderMediaKind 从占位文字推断媒体类型（image / voice / video / file）。
func placeholderMediaKind(text string) string {
	low := strings.ToLower(text)
	switch {
	case strings.Contains(text, "语音") || strings.Contains(low, "voice"):
		return "voice"
	case strings.Contains(text, "视频") || strings.Contains(low, "video"):
		return "video"
	case strings.Contains(text, "文件") || strings.Contains(low, "file"):
		return "file"
	case strings.Contains(text, "图片") || strings.Contains(text, "照片") || strings.Contains(low, "image"):
		return "image"
	}
	return ""
}

// hasRichSegment 判断富文本段中是否存在非纯文本组件。
func hasRichSegment(segs []event.Segment) bool {
	for _, s := range segs {
		if s.Type != "text" {
			return true
		}
	}
	return false
}

// sendReply 投递回复：单聊流式优先，其次是 Markdown / 富文本单条，最后才分段纯文本。
func (s *Service) sendReply(sender actions.Sender, snap snapshot, st Settings, text string, opt outboundOptions) error {
	if sender == nil {
		return fmt.Errorf("ai: 回复通道未配置")
	}
	text = strings.TrimSpace(text)
	if text == "" {
		return fmt.Errorf("ai: 回复内容为空")
	}

	if opt.Stream && snap.Scene == event.SceneC2C {
		r := buildReply(snap, text, opt)
		// 只有纯文本内容才流式：含图片 / 按钮等组件时分片会丢内容，改走整条发送。
		if r != nil && !hasRichSegment(r.Segments) {
			body, contentType := strings.TrimSpace(r.Text), "text"
			if r.Markdown != "" {
				body, contentType = strings.TrimSpace(r.Markdown), "markdown"
			}
			if body != "" {
				r.Text, r.Markdown = body, ""
				// 流式接口不支持 message_reference，引用留到整条发送时生效
				r.ReferenceMsgID = ""
				r.Stream = &event.StreamOptions{ContentType: contentType, ChunkSize: 40, IntervalMS: 80}
				return sender.Send(r)
			}
		}
	}
	if opt.Markdown || opt.Rich {
		r := buildReply(snap, text, opt)
		if r == nil {
			return fmt.Errorf("ai: 回复内容为空")
		}
		return sender.Send(r)
	}

	chunks := splitText(text, st.ReplyMaxChars)
	for i, chunk := range chunks {
		r := buildReply(snap, chunk, opt)
		if r == nil {
			continue
		}
		if i > 0 {
			r.MsgID, r.EventID, r.ReferenceMsgID = "", "", ""
		}
		if err := sender.Send(r); err != nil {
			return err
		}
	}
	return nil
}

// sendSeparateMedia 把媒体标记逐条作为独立消息发送（图片 / 文件各自一条），
// 不并入主回复。firstPassive 表示主回复未发送、第一条媒体可沿用本次触发的被动回复 id；
// 后续消息改为主动消息（与长文本分段一致，避免同一 msg_id 连续回复被平台拒绝）。
func (s *Service) sendSeparateMedia(sender actions.Sender, snap snapshot, st Settings, markers []string, firstPassive bool) error {
	if sender == nil || len(markers) == 0 {
		return nil
	}
	for i, marker := range markers {
		marker = strings.TrimSpace(marker)
		if marker == "" {
			continue
		}
		segSnap := snap
		if !firstPassive || i > 0 {
			segSnap.MsgID, segSnap.EventID = "", ""
		}
		if err := s.sendReply(sender, segSnap, st, marker, outboundOptions{Rich: true}); err != nil {
			return err
		}
	}
	return nil
}
