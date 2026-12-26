// Package event 定义统一事件模型与分发管道：
// 三通道（openapi/ws/webhook）各自转换为 Event 后进入管道，上层逻辑与接入通道完全解耦。
package event

import (
	"fmt"
	"log/slog"
	"net/url"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

// CleanURL 规范化出站资源地址：去掉首尾空白、引号与中文标点，还原 HTML 转义，
// 并百分号编码非 ASCII 字符。非 http(s) 绝对地址返回 ok=false。
// 平台 /files 接口遇到畸形地址会直接返回 40093010「上传URL错误」。
func CleanURL(raw string) (string, bool) {
	s := strings.TrimSpace(raw)
	s = strings.Trim(s, "<>\"'“”‘’")
	s = strings.TrimRight(s, "。，、；：！？,.;:!?）)】]》>\"'")
	s = strings.ReplaceAll(s, "&amp;", "&")
	if s == "" {
		return "", false
	}
	u, err := url.Parse(s)
	if err != nil || u.Host == "" {
		return "", false
	}
	switch strings.ToLower(u.Scheme) {
	case "http", "https":
		return u.String(), true
	}
	return "", false
}

// 平台（接入通道）标识。
const (
	PlatformOpenAPI = "openapi"
	PlatformWS      = "ws"
	PlatformWebhook = "webhook"
)

// 事件大类（Kind）。
const (
	KindMessage     = "message"
	KindNotice      = "notice"
	KindRequest     = "request"
	KindInteraction = "interaction"
	KindAudit       = "audit"
	KindForum       = "forum"
	KindAudio       = "audio"
	KindButton      = "button"
)

// 场景（Scene）。
const (
	SceneGroup   = "group"
	SceneC2C     = "c2c"
	SceneChannel = "channel"
	SceneGuild   = "guild"
)

// Segment 消息段（文本/图片/语音/文件/表情/@/引用/按钮）。
type Segment struct {
	Type   string `json:"type"`              // text / image / voice / video / file / face / at / quote / button
	Text   string `json:"text"`              // text / face 的文本或表情 id
	URL    string `json:"url"`               // 媒体资源地址；按钮段为跳转链接或指令文本
	ID     string `json:"id"`                // at 的目标 / 文件 id；按钮段为回调标识
	WavURL string `json:"wav_url,omitempty"` // 语音段：AMR 转 WAV 后的地址（平台提供）
	ASR    string `json:"asr,omitempty"`     // 语音段：语音转文字结果（可能为空）
	// 以下字段用于文件段（file/图片/视频/语音）
	FileInfo string `json:"file_info,omitempty"` // 文件信息（文件名、大小等JSON）
	// 以下字段仅按钮段使用（0 均为默认值，不影响既有行为）。
	Action int `json:"action,omitempty"` // 按钮动作，取值见 ButtonAct* 常量（0 = 自动判定）
	Style  int `json:"style,omitempty"`  // 按钮样式颜色，取值见 ButtonStyle* 常量（0 = 灰色线框）
	Perm   int `json:"perm,omitempty"`   // 按钮可点击范围，取值见 ButtonPerm* 常量（0 = 所有人）
	Row    int `json:"row,omitempty"`    // 键盘行号：同一行号的按钮并排，行号变化即换行
}

// Segment.Action 取值（按钮动作）。
const (
	ButtonActAuto     = 0 // 自动：填了 url 走跳转，否则回调
	ButtonActLink     = 1 // 跳转链接
	ButtonActCallback = 2 // 回调按钮（点击后平台推送按钮事件）
	ButtonActCommand  = 3 // 指令按钮（点击后在输入框 @机器人 发送指令）
)

// Segment.Style 取值（按钮样式颜色）。
const (
	ButtonStyleGray   = 0 // 灰色线框（默认）
	ButtonStyleBlue   = 1 // 蓝色线框
	ButtonStyleRed    = 2 // 红色实心
	ButtonStyleGreen  = 3 // 绿色实心
	ButtonStylePurple = 4 // 紫色实心
)

// Segment.Perm 取值（按钮可点击范围）。
const (
	ButtonPermAll       = 0 // 所有人（默认）
	ButtonPermManager   = 1 // 仅管理者
	ButtonPermSpecified = 2 // 指定用户
)

// Card 图文卡片消息内容（QQ 开放平台 msg_type=8）。
type Card struct {
	Type        string `json:"type"` // tuwen = 图文卡片（空值按 tuwen）
	Title       string `json:"title"`
	Description string `json:"description"`
	URL         string `json:"url"`     // https 链接
	PicURL      string `json:"pic_url"` // https 图片链接
}

// 图文卡片平台限制：标题 1~50 字、描述 1~200 字、链接长度 ≤1024。
const (
	CardTitleMaxLen = 50
	CardDescMaxLen  = 200
	CardURLMaxLen   = 1024
)

// ValidateCard 校验图文卡片（type=tuwen）是否满足平台要求。
// 平台只接受 https 的 url / pic_url，http、media://、相对路径与本机地址都会返回 40011021。
func ValidateCard(c *Card) error {
	if c == nil {
		return nil
	}
	if t := strings.TrimSpace(c.Type); t != "" && !strings.EqualFold(t, "tuwen") {
		return fmt.Errorf("card.type 目前仅支持 tuwen")
	}
	title := strings.TrimSpace(c.Title)
	desc := strings.TrimSpace(c.Description)
	if title == "" || desc == "" {
		return fmt.Errorf("card 的标题与描述均为必填")
	}
	if utf8.RuneCountInString(title) > CardTitleMaxLen {
		return fmt.Errorf("card.title 不能超过 %d 个字符", CardTitleMaxLen)
	}
	if utf8.RuneCountInString(desc) > CardDescMaxLen {
		return fmt.Errorf("card.description 不能超过 %d 个字符", CardDescMaxLen)
	}
	for name, raw := range map[string]string{"url": c.URL, "pic_url": c.PicURL} {
		v := strings.TrimSpace(raw)
		if v == "" {
			return fmt.Errorf("card.%s 不能为空", name)
		}
		if len(v) > CardURLMaxLen {
			return fmt.Errorf("card.%s 长度不能超过 %d 个字符", name, CardURLMaxLen)
		}
		u, err := url.Parse(v)
		if err != nil || !u.IsAbs() || !strings.EqualFold(u.Scheme, "https") || u.Host == "" {
			return fmt.Errorf("card.%s 必须是公网可直接访问的 https 地址（不支持 http / media:// / 相对路径）", name)
		}
		switch strings.ToLower(u.Hostname()) {
		case "localhost", "127.0.0.1", "::1":
			return fmt.Errorf("card.%s 不能使用本机地址，平台无法访问", name)
		}
	}
	return nil
}

// UserBrief 触发者档案（openid 只在本 BotID 维度有效）。
type UserBrief struct {
	OpenID         string   `json:"openid"`
	Nickname       string   `json:"nickname"`
	MemberNickname string   `json:"member_nickname"` // 群内昵称（群聊事件，20261116 起）
	Avatar         string   `json:"avatar"`
	Role           string   `json:"role"`         // 群内角色：owner / admin / member
	UnionOpenID    string   `json:"union_openid"` // 跨应用统一 OpenID（可能为空）
	Tags           []string `json:"tags"`
}

// Outbound 统一出站消息：适配器按 Scene 组装平台协议。
// Text 与 Markdown 二选一（Markdown 优先）；Segments 承载富媒体与按钮段。
// MsgID/EventID 非空时表示被动回复（平台按被动消息计费与限频），IsWakeup 表示单聊互动召回。
type Outbound struct {
	Scene    string    `json:"scene"`     // group / c2c / channel / guild
	PeerID   string    `json:"peer_id"`   // group_openid / user_openid / channel_id / guild_id
	Text     string    `json:"text"`      // 纯文本
	Markdown string    `json:"markdown"`  // Markdown 内容（平台支持时优先）
	Segments []Segment `json:"segments"`  // 富媒体 / 按钮段
	MsgID    string    `json:"msg_id"`    // 被动回复：源消息 id
	EventID  string    `json:"event_id"`  // 被动回复：源事件 id（按钮回调等）
	IsWakeup bool      `json:"is_wakeup"` // 互动召回（单聊，与 MsgID/EventID 互斥）
	// ReferenceMsgID 引用回复：非空时以引用形式发出（message_reference）。
	// 群聊 / 单聊必须填引用索引（REFIDX_…，入站取 message_scene.ext.msg_idx、
	// 机器人消息取发送响应 ext_info.ref_idx），填消息 id 不会生效；频道消息按消息 id。
	// openapi 通道也可通过 quote 段（ID=引用 id）携带。
	ReferenceMsgID string `json:"reference_msg_id,omitempty"`

	// Card 图文卡片（QQ 开放平台 msg_type=8，type=tuwen）；非空时优先作为一条独立消息发出。
	Card *Card `json:"card,omitempty"`
	// ForceVerifyImageResource 为 true 时，Markdown 图片转存失败会中断发送并返回错误。
	ForceVerifyImageResource bool `json:"force_verify_image_resource,omitempty"`

	// InputNotify 输入中状态（msg_type=6，仅单聊）；非空时作为独立消息先行发出。
	InputNotify *InputNotify `json:"input_notify,omitempty"`

	// Stream 单聊流式回复选项；非空时把 Text/Markdown 按分片切分逐条送入
	// stream_messages（自动拼接 stream_msg_id、递增 index、末片结束输入）。
	Stream *StreamOptions `json:"stream,omitempty"`

	// SuggestPrompt 自动建议（20261218 新增，单聊文本 / Markdown 与流式消息支持）：
	// 最多 3 条、每条最多 20 个汉字；流式发送时在状态 20 的结束片携带。
	SuggestPrompt []SuggestPrompt `json:"suggest_prompt,omitempty"`

	// SentMsgID 平台返回的「已发出消息 id」，投递成功后由适配器回填。
	// 与 MsgID（被动回复的源消息 id）不同：这是机器人自己那条消息的 id，
	// 用于后台聊天历史里撤回机器人发出的内容。
	SentMsgID string `json:"-"`
	// SentMsgIDs 本次投递实际发出的全部平台消息 id（一条出站消息可能拆成
	// 文本 + 多个富媒体分多条投递）。SentMsgID 为其中第一条，便于只关心首条的调用方。
	SentMsgIDs []string `json:"-"`
	// SentRefIdx 平台返回的引用索引（发送响应 ext_info.ref_idx）：机器人自己发出的消息
	// 之后被引用时，message_reference.message_id 必须填它（REFIDX_…），而不是 SentMsgID。
	SentRefIdx string `json:"-"`
}

// InputNotify 单聊「输入中」状态（msg_type=6）。
type InputNotify struct {
	InputType   int `json:"input_type"`   // 固定填 1
	InputSecond int `json:"input_second"` // 状态持续时间（秒），最长 60
}

// SuggestPrompt 自动建议（20261218 新增）：点击后直接作为用户消息发送。
type SuggestPrompt struct {
	Text string `json:"text"`
}

// 自动建议平台限制：单条消息最多 3 条、每条最多 20 个汉字且不能为空。
const (
	MaxSuggestPrompts     = 3
	MaxSuggestPromptRunes = 20
)

// ValidateSuggestPrompts 校验并规范化自动建议（去首尾空白、校验数量与字数）。
// 返回空切片表示未配置，不视为错误。
func ValidateSuggestPrompts(in []SuggestPrompt) ([]SuggestPrompt, error) {
	if len(in) == 0 {
		return nil, nil
	}
	if len(in) > MaxSuggestPrompts {
		return nil, fmt.Errorf("自动建议最多 %d 条", MaxSuggestPrompts)
	}
	out := make([]SuggestPrompt, 0, len(in))
	for i, s := range in {
		text := strings.TrimSpace(s.Text)
		if text == "" {
			return nil, fmt.Errorf("第 %d 条自动建议不能为空", i+1)
		}
		if utf8.RuneCountInString(text) > MaxSuggestPromptRunes {
			return nil, fmt.Errorf("第 %d 条自动建议不能超过 %d 个汉字", i+1, MaxSuggestPromptRunes)
		}
		out = append(out, SuggestPrompt{Text: text})
	}
	return out, nil
}

// StreamOptions 单聊流式回复选项。
// ContentType 为空时按 Markdown 优先自动推断；ChunkSize 默认 40（按字符计）；
// IntervalMS 为分片之间的等待毫秒数（0 表示连续发送，平台下限约 20ms）。
type StreamOptions struct {
	ContentType string `json:"content_type,omitempty"` // markdown / text
	ChunkSize   int    `json:"chunk_size,omitempty"`
	IntervalMS  int    `json:"interval_ms,omitempty"`
}

// BotBrief 机器人档案。
type BotBrief struct {
	ID   string `json:"id"`
	Name string `json:"name"` // 本地账号名（后台备注），非平台用户名
	// Username 平台侧机器人用户名（OpenAPI GET /users/@me 的 username）；
	// 平台未就绪时为空，取值方应回落 Name。{bot.name} 优先使用它。
	Username string `json:"username"`
	AppID    string `json:"app_id"`
	Avatar   string `json:"avatar"`
	Mention  string `json:"mention"` // 该机器人在消息中的 @ 标记
}

// Event 统一事件模型：消息类与非消息类共用，Kind 区分；
// Raw 保留原始 d，官方新增字段无需改代码即可使用。
type Event struct {
	// ---- 通道与账号元信息 ----
	BotID    string    // 收到该事件的机器人账号 id
	Bot      *BotBrief // 机器人档案
	Platform string    // openapi / ws / webhook
	EventID  string    // 事件 ID（payload 最外层 id，被动消息 event_id 取自此值）
	MsgID    string    // 消息 ID（消息类事件的 d.id，被动回复时作为平台 msg_id）
	// MsgIdx 本消息的引用索引（message_scene.ext 的 msg_idx，形如 REFIDX_…）。
	// 引用回复时 message_reference.message_id 只能填它，与消息 ID 不是同一套值。
	MsgIdx    string
	EventName string         // payload.t，原始事件名
	Op        int            // payload.op（0 Dispatch / 13 验证 / 12 ACK…）
	Seq       int64          // payload.s
	Intent    int64          // 命中的 intents 位
	Raw       map[string]any // payload.d 原文

	// ---- 归一化字段 ----
	Kind    string // message / notice / interaction / audit / forum / audio…
	Scene   string // group / c2c / channel / guild
	GroupID string // group_openid（群聊）
	// UnionGroupOpenID 跨应用关联群 openid（20261116 起，绑定 3 方应用时有效）。
	UnionGroupOpenID string
	GuildID          string            // 频道（公会）id：频道结构事件与频道私信 /dms/{guild_id} 使用
	ChannelID        string            // 子频道 id（频道消息收发目标 /channels/{channel_id}）
	SubChannelID     string            // 平台显式给出的 sub_channel_id（缺省为空）
	UserID           string            // 触发者 openid
	User             *UserBrief        // 触发者档案（自动建档后填充）
	AtList           []string          // 被 @ 的成员
	AtNames          map[string]string // @用户昵称映射 {openid: 昵称}
	// BotSelfIDs 本机器人在本事件中可能出现的平台 id（全局 openid / 群内 member_openid 等），
	// 供变量引擎从 @ 列表中剔除「@ 了机器人自己」的项；由接入通道按能力填充。
	BotSelfIDs     []string
	IsAtMe         bool      // 是否 @ 了本账号
	Content        string    // 纯文本（参数提取基于此；已按配置的指令前缀归一）
	ContentRaw     string    // 平台原始文本（未剥离指令前缀，供需要原文的场景使用）
	Segments       []Segment // 消息段
	Replied        string    // 被引用消息内容
	RepliedID      string    // 被引用消息 id
	RefMsgIdx      string    // 被引用消息的引用索引（message_scene.ext 的 ref_msg_idx）
	QuotedSegments []Segment // 被引用消息的附件段（引用图片 / 语音 / 文件等）

	// ---- 状态 ----
	ReceivedAt time.Time
	// normalized 表示已执行过 NormalizeContent（幂等标志）。
	// 不以 ContentRaw 非空判断：openapi 适配器解析时会预设 ContentRaw（含 @ 标签原文），
	// 前缀剥离仍需照常进行。
	normalized bool // 已执行过 NormalizeContent（幂等标志；适配器预设 ContentRaw 不影响归一）
	// Blocked 为 true 表示事件被前置门禁拦截（如用户/群封禁），规则引擎应整体跳过；
	// 采集与建档等只读处理仍照常进行。
	Blocked     bool
	BlockReason string

	// ---- 规则命中（规则引擎执行后写入，供事件日志与事件调试台展示）----
	MatchedRuleID   uint64 // 命中的规则 id，0 = 未命中
	MatchedRuleName string // 命中的规则名
	MatchedShadow   bool   // 命中规则处于影子模式（只记录不发送）

	// ---- 按钮回调（Kind = button）----
	ButtonID    string // 点击的按钮 id（回调路由键）
	ButtonValue string // 按钮携带值（平台返回的业务数据）

	// ---- 互动事件（INTERACTION_CREATE）----
	// 官方类型：11 消息按钮 / 12 快捷菜单 / 13 消息反馈 / 14 清空会话 /
	// 15 进出故事集 / 16 切换模型 / 18 用户授权 / 19 群授权 / 20 群授权状态变更；
	// 仅 11/12 需要回应（否则客户端持续 loading），明细数据在 Raw.data.resolved。
	InteractionType int
	// InteractionID 互动回调 id（事件体 d.id）：调用 PUT /interactions/{id} 回应时使用，
	// 与 EventID（被动消息用的 payload.id）是两个不同的值，混用会导致 event_id 无效。
	InteractionID string
}

// ChannelKey 子频道键：优先平台显式 sub_channel_id，回落 channel_id
// （供频道建档与匹配使用）。
func (ev *Event) ChannelKey() string {
	if ev == nil {
		return ""
	}
	if ev.SubChannelID != "" {
		return ev.SubChannelID
	}
	return ev.ChannelID
}

// SceneKey 场景域键：频道私信（guild）与频道消息（channel）同属频道域
// （AT_MESSAGE_CREATE / MESSAGE_CREATE 归一为 channel，DIRECT_MESSAGE_CREATE 归一为 guild，
// 三者共用同一套频道用户 id），用户/频道建档与规则场景匹配均以此为键。
func (ev *Event) SceneKey() string {
	if ev == nil {
		return ""
	}
	if ev.Scene == SceneGuild {
		return SceneChannel
	}
	return ev.Scene
}

// Handler 事件处理器。
type Handler func(*Event)

// Dispatcher 分发管道：按注册顺序同步扇出，单个 handler panic 不影响后续。
type Dispatcher struct {
	mu       sync.RWMutex
	handlers []Handler
	log      *slog.Logger
}

// NewDispatcher 创建分发器。
func NewDispatcher(log *slog.Logger) *Dispatcher {
	if log == nil {
		log = slog.Default()
	}
	return &Dispatcher{log: log}
}

// AddHandler 注册处理器。
func (d *Dispatcher) AddHandler(h Handler) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.handlers = append(d.handlers, h)
}

// Dispatch 分发事件到所有处理器。
func (d *Dispatcher) Dispatch(ev *Event) {
	if ev.ReceivedAt.IsZero() {
		ev.ReceivedAt = time.Now()
	}
	d.mu.RLock()
	handlers := make([]Handler, len(d.handlers))
	copy(handlers, d.handlers)
	d.mu.RUnlock()
	for _, h := range handlers {
		d.safeCall(h, ev)
	}
}

func (d *Dispatcher) safeCall(h Handler, ev *Event) {
	defer func() {
		if r := recover(); r != nil {
			d.log.Error("事件处理器 panic",
				"panic", r, "event", ev.EventName, "bot", ev.BotID)
		}
	}()
	h(ev)
}

// SortSegments 让 at 段排在最前、quote 段最后（内容提取顺序约定）。
func SortSegments(segs []Segment) {
	rank := map[string]int{"quote": -2, "at": -1}
	sort.SliceStable(segs, func(i, j int) bool {
		return rank[segs[i].Type] < rank[segs[j].Type]
	})
}

// 内容首尾需要剔除的空白：常规空白 + 平台常用不可见分隔符
// （U+2005 四分之一全角空格、U+00A0 不换行空格、U+3000 全角空格、U+200B 零宽空格）。
const contentTrimCutset = " \t\r\n\v\f\u00a0\u2005\u2006\u200b\u3000"

// NormalizeContent 归一消息内容，供规则匹配与参数提取使用：
//  1. 剔除首尾不可见空白（平台在 @ 之后常带 U+2005 分隔符）；
//  2. 若以配置的指令前缀开头则剥离一个前缀（平台指令面板默认发 "/指令"）并再次去空白。
//
// 原始文本写入 ContentRaw（适配器已写入时保留其原文，如 openapi 的 @ 标签原文）；
// 幂等：同一事件重复调用不会二次剥离（以 normalized 标志判断，而非 ContentRaw 是否为空）。
// prefixes 为逗号分隔的前缀集合（支持全角逗号，如 "/" 或 "/,!"），空串表示不启用前缀剥离。
func NormalizeContent(ev *Event, prefixes string) {
	if ev == nil || ev.Kind != KindMessage || ev.normalized {
		return
	}
	ev.normalized = true
	raw := strings.Trim(ev.Content, contentTrimCutset)
	if ev.ContentRaw == "" {
		ev.ContentRaw = raw
	}

	content := raw
	for _, p := range strings.FieldsFunc(prefixes, func(r rune) bool { return r == ',' || r == '，' }) {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if strings.HasPrefix(content, p) {
			content = strings.Trim(strings.TrimPrefix(content, p), contentTrimCutset)
			break
		}
	}
	ev.Content = content
}
