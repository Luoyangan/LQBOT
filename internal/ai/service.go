// Package ai AI 助手：OpenAI 兼容模型接入、聊天上下文、自动回复与 ai_chat 规则动作。
package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"lqbot/internal/accounts"
	"lqbot/internal/actions"
	"lqbot/internal/chatlog"
	"lqbot/internal/config"
	"lqbot/internal/event"
	"lqbot/internal/kvstore"
	"lqbot/internal/model"
	"lqbot/internal/push"
	"lqbot/internal/storage"
)

// 触发方式。
const (
	TriggerOff    = "off"
	TriggerAt     = "at"
	TriggerPrefix = "prefix"
	TriggerAll    = "all"
)

// 引用回复模式。
const (
	QuoteModeOff    = "off"    // 不引用
	QuoteModeAlways = "always" // 每条回复都引用触发消息
	QuoteModeAuto   = "auto"   // 由 AI 自主决定是否引用
)

// 调用来源。
const (
	SourceAuto       = "auto"
	SourceAction     = "action"
	SourcePlayground = "playground"
	SourceMemory     = "memory"    // 长期记忆提取
	SourceSummary    = "summary"   // 长对话摘要
	SourceProactive  = "proactive" // 主动搭话
)

// 默认值（配置缺失时生效）。
const (
	defaultBaseURL     = "https://api.openai.com/v1"
	defaultTemperature = 0.7
	defaultMaxTokens   = 1024
	defaultHistory     = 8
	defaultRateLimit   = 5
	defaultReplyChars  = 2000
	defaultTimeoutMS   = 60000
	defaultVisionMax   = 4
	maxContextChars    = 12000
)

// Settings AI 配置（APIKey 为解密后的明文，仅进程内使用）。
type Settings struct {
	Enabled          bool
	BaseURL          string
	APIKey           string
	Model            string
	SystemPrompt     string
	Temperature      float64
	MaxTokens        int
	HistoryTurns     int
	TriggerMode      string
	TriggerModeC2C   string // 私聊触发方式；留空跟随 TriggerMode
	TriggerModeGroup string // 群聊 / 频道触发方式；留空跟随 TriggerMode
	TriggerPrefix    string
	BotPrompts       map[string]string // 按机器人覆盖系统提示词：机器人 ID → 提示词
	GroupWhitelist   []string
	GroupBlacklist   []string
	UserBlacklist    []string
	RateLimitPerMin  int
	ReplyMaxChars    int
	TimeoutMS        int
	StreamC2C        bool
	Vision           bool
	VisionMax        int
	Voice            bool
	ReplyMarkdown    bool
	RichReply        bool
	ReplyAtSender    bool
	QuoteMode        string // 引用回复模式：off / always / auto
	CommandPrefix    string
	Commands         map[string]string // 指令名 → 提示词模板（含 {args} 占位）
	BotWhitelist     []string          // 接入 AI 的机器人（ID 或名称）；空表示全部
	BotBlacklist     []string          // 不接入 AI 的机器人
	MemoryC2C        bool              // 私聊记忆
	MemoryGroup      bool              // 群聊共享记忆
	MemoryGroupUser  bool              // 群内成员独立记忆
	Thinking         bool              // 思考模式（DeepSeek thinking 参数）
	ThinkingEffort   string            // 思考强度：high / max
	Search           bool              // 联网搜索（工具调用）
	SearchCount      int               // 单次搜索结果条数
	LongMemory       bool              // 长期记忆：提取并跨会话召回
	LongMemoryMax    int               // 每人长期记忆条数上限
	LongMemoryRecall int               // 每轮召回条数
	Tools            bool              // 能力工具调用总开关
	AdminTools       bool              // 允许 AI 执行群管理写操作（撤回/禁言/踢人/公告）
	Buttons          bool              // 接管 AI 发出的回调按钮（标识以 ai: 开头）
	AdminUsers       []string          // 群管理授权名单（openid），平台无法返回角色时兜底
	// 回复自检与组件纠错：发送前修复残缺/冲突的富文本标记。
	SelfCheck bool
	// 群资料上下文注入：每轮附带群名称、成员数与提问者身份。
	ContextEnrich bool
	// 知识库 / FAQ：关键词命中时把条目内容注入提示词。
	Knowledge     bool
	KnowledgeBase string
	// 场景模型与回复风格：私聊 / 群聊可分别指定模型，并控制回复长度。
	SceneTuning bool
	ModelC2C    string
	ModelGroup  string
	ReplyStyle  string // concise / standard / detailed
	// 输出敏感词过滤。
	SafetyFilter bool
	BlockedWords []string
	// 长对话自动摘要：历史被裁剪时把旧消息压成摘要继续注入。
	AutoSummary bool
	// AI 主动搭话。
	Proactive        bool
	ProactiveMinutes int
	ProactiveHours   string
	ProactiveGroups  []string
	// 记忆自助管理工具。
	MemoryTools bool
	// 生图（文生图）：聊天回复与后台助手共用。
	ImageEnabled  bool
	ImageBaseURL  string
	ImageAPIKey   string
	ImageModel    string
	ImageSize     string
	ImageDailyMax int
}

// ToolDeps 能力工具的外部依赖（由 main 注入）。
type ToolDeps struct {
	GroupAdmin     func(botID string) (accounts.GroupAdmin, error)
	GroupManager   func(botID string) (accounts.GroupManager, error)
	GroupInfo      func(botID string) (accounts.GroupInfoProvider, error)
	Media          func(kind, keyword string, limit int) ([]MediaItem, error)
	PlatformImages func(ctx context.Context, botID string, limit int) ([]MediaItem, error)
	// MediaSave 保存生成/下载的媒体到素材库，返回素材 id。
	MediaSave   func(name string, data []byte, category string) (uint64, error)
	KV          *kvstore.Service
	Pusher      *push.Service
	ReloadTask  func(id uint64)                    // 定时任务增删后即时重排
	ReloadRules func() error                       // 规则启停后重新加载引擎
	BotInfo     func(botID string) *event.BotBrief // 机器人账号信息（头像链接需要 AppID）
	// AdminCall 进程内调用管理后台 API（由 main 注入），让后台助手能操作框架全部能力。
	// path 必须已含查询参数；返回状态码与响应体。
	AdminCall func(ctx context.Context, method, path string, body []byte) (int, []byte, error)
	// CanvasList / CanvasRender 画布模板能力（AI 工具 canvas_render）。
	// CanvasRender 把渲染结果写入素材库，返回 media:// 引用与模板名。
	CanvasList   func() ([]CanvasBrief, error)
	CanvasRender func(ctx context.Context, template string, params map[string]string) (ref string, name string, err error)
}

// SettingsView 后台视图（不回显 API Key 明文）。
type SettingsView struct {
	Enabled          bool              `json:"enabled"`
	BaseURL          string            `json:"base_url"`
	APIKeySet        bool              `json:"api_key_set"`
	APIKeyMask       string            `json:"api_key_mask"`
	Model            string            `json:"model"`
	SystemPrompt     string            `json:"system_prompt"`
	Temperature      float64           `json:"temperature"`
	MaxTokens        int               `json:"max_tokens"`
	HistoryTurns     int               `json:"history_turns"`
	TriggerMode      string            `json:"trigger_mode"`
	TriggerModeC2C   string            `json:"trigger_mode_c2c"`
	TriggerModeGroup string            `json:"trigger_mode_group"`
	TriggerPrefix    string            `json:"trigger_prefix"`
	BotPrompts       map[string]string `json:"bot_prompts"` // 机器人 ID → 专属系统提示词
	GroupWhitelist   []string          `json:"group_whitelist"`
	GroupBlacklist   []string          `json:"group_blacklist"`
	UserBlacklist    []string          `json:"user_blacklist"`
	RateLimitPerMin  int               `json:"rate_limit_per_min"`
	ReplyMaxChars    int               `json:"reply_max_chars"`
	TimeoutMS        int               `json:"timeout_ms"`
	StreamC2C        bool              `json:"stream_c2c"`
	Vision           bool              `json:"vision_enabled"`
	VisionMax        int               `json:"vision_max_images"`
	Voice            bool              `json:"voice_enabled"`
	ReplyMarkdown    bool              `json:"reply_markdown"`
	RichReply        bool              `json:"rich_reply"`
	ReplyAtSender    bool              `json:"reply_at_sender"`
	QuoteMode        string            `json:"quote_mode"`
	CommandPrefix    string            `json:"command_prefix"`
	Commands         string            `json:"commands"` // 原文多行，便于后台编辑
	BotWhitelist     []string          `json:"bot_whitelist"`
	BotBlacklist     []string          `json:"bot_blacklist"`
	MemoryC2C        bool              `json:"memory_c2c"`
	MemoryGroup      bool              `json:"memory_group"`
	MemoryGroupUser  bool              `json:"memory_group_member"`
	Thinking         bool              `json:"thinking_enabled"`
	ThinkingEffort   string            `json:"thinking_effort"`
	Search           bool              `json:"search_enabled"`
	SearchCount      int               `json:"search_count"`
	LongMemory       bool              `json:"long_memory_enabled"`
	LongMemoryMax    int               `json:"long_memory_max"`
	LongMemoryRecall int               `json:"long_memory_recall"`
	Tools            bool              `json:"tools_enabled"`
	AdminTools       bool              `json:"admin_tools_enabled"`
	Buttons          bool              `json:"button_reply_enabled"`
	AdminUsers       []string          `json:"admin_users"`
	SelfCheck        bool              `json:"self_check_enabled"`
	ContextEnrich    bool              `json:"context_enrich_enabled"`
	Knowledge        bool              `json:"knowledge_enabled"`
	KnowledgeBase    string            `json:"knowledge_base"`
	SceneTuning      bool              `json:"scene_tuning_enabled"`
	ModelC2C         string            `json:"model_c2c"`
	ModelGroup       string            `json:"model_group"`
	ReplyStyle       string            `json:"reply_style"`
	SafetyFilter     bool              `json:"safety_filter_enabled"`
	BlockedWords     []string          `json:"blocked_words"`
	AutoSummary      bool              `json:"auto_summary_enabled"`
	Proactive        bool              `json:"proactive_enabled"`
	ProactiveMinutes int               `json:"proactive_interval_minutes"`
	ProactiveHours   string            `json:"proactive_hours"`
	ProactiveGroups  []string          `json:"proactive_groups"`
	MemoryTools      bool              `json:"memory_tools_enabled"`
	// 生图配置（API Key 仅返回是否已配置与掩码）。
	ImageEnabled    bool   `json:"image_enabled"`
	ImageBaseURL    string `json:"image_base_url"`
	ImageModel      string `json:"image_model"`
	ImageSize       string `json:"image_size"`
	ImageDailyMax   int    `json:"image_daily_limit"`
	ImageAPIKeySet  bool   `json:"image_api_key_set"`
	ImageAPIKeyMask string `json:"image_api_key_mask"`
}

// UsageSummary AI 用量汇总。
type UsageSummary struct {
	TotalRequests    int64           `json:"total_requests"`
	OK               int64           `json:"ok"`
	Failed           int64           `json:"failed"`
	PromptTokens     int64           `json:"prompt_tokens"`
	CompletionTokens int64           `json:"completion_tokens"`
	TotalTokens      int64           `json:"total_tokens"`
	CacheHitTokens   int64           `json:"cache_hit_tokens"`
	CacheMissTokens  int64           `json:"cache_miss_tokens"`
	Recent           []model.AIUsage `json:"recent"`
}

// Service AI 服务。
type Service struct {
	store storage.SQLStore
	cfg   *config.Service
	box   *accounts.SecretBox
	log   *slog.Logger

	mu      sync.RWMutex
	history *chatlog.Service
	sender  actions.Sender
	errHook func(title, detail, botID string)

	allowLoopback bool                             // 仅测试用：允许本机地址
	newClient     func(time.Duration) *http.Client // 仅测试用

	deps ToolDeps // 能力工具依赖（发素材 / 群管理 / 数据表 / 定时消息）

	// sentMu / sentMedia 记录每个会话最近发送过的素材：
	// 素材清单据此标注「已发过」，避免模型每次挑同一条素材。
	sentMu    sync.Mutex
	sentMedia map[string][]string

	limiter *limiter

	// 长对话自动摘要缓存与会话最后活跃时间（主动搭话判断），按会话键隔离。
	stateMu   sync.Mutex
	summaries map[string]summaryState
	activeAt  map[string]time.Time
	proactive map[string]time.Time // 最近一次主动搭话时间

	// 后台助手会话（按管理员会话隔离，仅内存保存）。
	consoleMu       sync.Mutex
	consoleSessions map[string]*consoleSession
	consoleActions  map[string]*consoleAction     // 待管理员确认的写操作
	consoleFiles    map[string]*consoleFile       // 待发送的图片附件
	consoleCancels  map[string]context.CancelFunc // 正在执行的回合，可被「停止」取消
}

// summaryState 会话摘要缓存：记录摘要文本与生成时的指纹，避免重复摘要同一批消息。
type summaryState struct {
	Text   string
	Finger string
	At     time.Time
}

// New 创建 AI 服务并建用量表。
func New(store storage.SQLStore, cfg *config.Service, box *accounts.SecretBox, log *slog.Logger) (*Service, error) {
	if log == nil {
		log = slog.Default()
	}
	if store == nil {
		return nil, errors.New("ai: 存储未就绪")
	}
	if err := store.GORM().AutoMigrate(&model.AIUsage{}, &model.AIMemory{}, &model.AIContextReset{},
		&model.AgentSession{}, &model.AgentEvent{}, &model.AgentCheckpoint{}, &model.AgentArtifact{},
		&model.AgentSkill{}, &model.AgentRun{}); err != nil {
		return nil, fmt.Errorf("ai: 建表失败: %w", err)
	}
	svc := &Service{
		store: store, cfg: cfg, box: box, log: log, limiter: newLimiter(), newClient: defaultClient,
		summaries: make(map[string]summaryState), activeAt: make(map[string]time.Time), proactive: make(map[string]time.Time),
		consoleSessions: make(map[string]*consoleSession),
		consoleActions:  make(map[string]*consoleAction),
		consoleFiles:    make(map[string]*consoleFile),
		consoleCancels:  make(map[string]context.CancelFunc),
	}
	// 首次启动写入内置技能，保证技能索引开箱可用；已有数据时不覆盖。
	svc.seedConsoleSkills()
	return svc, nil
}

// SetHistory 注入聊天历史（上下文来源）。
func (s *Service) SetHistory(h *chatlog.Service) {
	s.mu.Lock()
	s.history = h
	s.mu.Unlock()
}

// SetSender 注入出站投递。
func (s *Service) SetSender(sender actions.Sender) {
	s.mu.Lock()
	s.sender = sender
	s.mu.Unlock()
}

// SetTools 注入能力工具依赖（素材库 / 群管理 / 数据表 / 推送）。
// 允许分多次注入：nil 字段保留已有依赖，便于在启动阶段先后装配。
func (s *Service) SetTools(deps ToolDeps) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if deps.GroupAdmin != nil {
		s.deps.GroupAdmin = deps.GroupAdmin
	}
	if deps.GroupManager != nil {
		s.deps.GroupManager = deps.GroupManager
	}
	if deps.GroupInfo != nil {
		s.deps.GroupInfo = deps.GroupInfo
	}
	if deps.Media != nil {
		s.deps.Media = deps.Media
	}
	if deps.PlatformImages != nil {
		s.deps.PlatformImages = deps.PlatformImages
	}
	if deps.MediaSave != nil {
		s.deps.MediaSave = deps.MediaSave
	}
	if deps.CanvasList != nil {
		s.deps.CanvasList = deps.CanvasList
	}
	if deps.CanvasRender != nil {
		s.deps.CanvasRender = deps.CanvasRender
	}
	if deps.KV != nil {
		s.deps.KV = deps.KV
	}
	if deps.Pusher != nil {
		s.deps.Pusher = deps.Pusher
	}
	if deps.ReloadTask != nil {
		s.deps.ReloadTask = deps.ReloadTask
	}
	if deps.ReloadRules != nil {
		s.deps.ReloadRules = deps.ReloadRules
	}
	if deps.BotInfo != nil {
		s.deps.BotInfo = deps.BotInfo
	}
	if deps.AdminCall != nil {
		s.deps.AdminCall = deps.AdminCall
	}
}

// toolDeps 取能力工具依赖快照。
func (s *Service) toolDeps() ToolDeps {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.deps
}

// SetErrorHook 注入错误通知（自动回复失败进通知中心）。
func (s *Service) SetErrorHook(fn func(title, detail, botID string)) {
	s.mu.Lock()
	s.errHook = fn
	s.mu.Unlock()
}

// SetAllowLoopback 允许本机地址（仅测试使用）。
func (s *Service) SetAllowLoopback(on bool) {
	s.allowLoopback = on
}

func (s *Service) senderRef() actions.Sender {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.sender
}

func (s *Service) notifyError(title, detail, botID string) {
	s.mu.RLock()
	fn := s.errHook
	s.mu.RUnlock()
	if fn != nil {
		fn(title, detail, botID)
	}
}

// Settings 读取当前配置（含解密后的 API Key）。
func (s *Service) Settings() (Settings, error) {
	st := Settings{
		BaseURL:          strings.TrimSpace(s.cfg.GetStrDef(config.GroupAI, config.KeyAIBaseURL, defaultBaseURL)),
		Model:            strings.TrimSpace(s.cfg.GetStrDef(config.GroupAI, config.KeyAIModel, "")),
		SystemPrompt:     s.cfg.GetStrDef(config.GroupAI, config.KeyAISystemPrompt, ""),
		BotPrompts:       parseBotPrompts(s.cfg.GetStrDef(config.GroupAI, config.KeyAIBotSystemPrompts, "")),
		Temperature:      defaultTemperature,
		MaxTokens:        int(s.cfg.GetIntDef(config.GroupAI, config.KeyAIMaxTokens, defaultMaxTokens)),
		HistoryTurns:     int(s.cfg.GetIntDef(config.GroupAI, config.KeyAIHistoryTurns, defaultHistory)),
		TriggerMode:      strings.TrimSpace(s.cfg.GetStrDef(config.GroupAI, config.KeyAITriggerMode, TriggerAt)),
		TriggerModeC2C:   strings.TrimSpace(s.cfg.GetStrDef(config.GroupAI, config.KeyAITriggerModeC2C, "")),
		TriggerModeGroup: strings.TrimSpace(s.cfg.GetStrDef(config.GroupAI, config.KeyAITriggerModeGroup, "")),
		TriggerPrefix:    strings.TrimSpace(s.cfg.GetStrDef(config.GroupAI, config.KeyAITriggerPrefix, "ai")),
		GroupWhitelist:   splitList(s.cfg.GetStrDef(config.GroupAI, config.KeyAIGroupWhitelist, "")),
		GroupBlacklist:   splitList(s.cfg.GetStrDef(config.GroupAI, config.KeyAIGroupBlacklist, "")),
		UserBlacklist:    splitList(s.cfg.GetStrDef(config.GroupAI, config.KeyAIUserBlacklist, "")),
		RateLimitPerMin:  int(s.cfg.GetIntDef(config.GroupAI, config.KeyAIRateLimit, defaultRateLimit)),
		ReplyMaxChars:    int(s.cfg.GetIntDef(config.GroupAI, config.KeyAIReplyMaxChars, defaultReplyChars)),
		TimeoutMS:        int(s.cfg.GetIntDef(config.GroupAI, config.KeyAITimeoutMS, defaultTimeoutMS)),
		StreamC2C:        s.cfg.GetBoolDef(config.GroupAI, config.KeyAIStreamC2C, true),
		Vision:           s.cfg.GetBoolDef(config.GroupAI, config.KeyAIVision, true),
		VisionMax:        int(s.cfg.GetIntDef(config.GroupAI, config.KeyAIVisionMax, defaultVisionMax)),
		Voice:            s.cfg.GetBoolDef(config.GroupAI, config.KeyAIVoice, true),
		ReplyMarkdown:    s.cfg.GetBoolDef(config.GroupAI, config.KeyAIReplyMarkdown, true),
		RichReply:        s.cfg.GetBoolDef(config.GroupAI, config.KeyAIRichReply, true),
		ReplyAtSender:    s.cfg.GetBoolDef(config.GroupAI, config.KeyAIReplyAtSender, false),
		QuoteMode:        loadQuoteMode(s.cfg),
		CommandPrefix:    s.cfg.GetStrDef(config.GroupAI, config.KeyAICommandPrefix, "/"),
		Commands:         ParseCommands(s.cfg.GetStrDef(config.GroupAI, config.KeyAICommands, "")),
		BotWhitelist:     splitList(s.cfg.GetStrDef(config.GroupAI, config.KeyAIBotWhitelist, "")),
		BotBlacklist:     splitList(s.cfg.GetStrDef(config.GroupAI, config.KeyAIBotBlacklist, "")),
		MemoryC2C:        s.cfg.GetBoolDef(config.GroupAI, config.KeyAIMemoryC2C, true),
		MemoryGroup:      s.cfg.GetBoolDef(config.GroupAI, config.KeyAIMemoryGroup, true),
		MemoryGroupUser:  s.cfg.GetBoolDef(config.GroupAI, config.KeyAIMemoryGroupMember, false),
		Thinking:         s.cfg.GetBoolDef(config.GroupAI, config.KeyAIThinking, false),
		ThinkingEffort:   strings.TrimSpace(s.cfg.GetStrDef(config.GroupAI, config.KeyAIThinkingEffort, "high")),
		Search:           s.cfg.GetBoolDef(config.GroupAI, config.KeyAISearch, false),
		SearchCount:      int(s.cfg.GetIntDef(config.GroupAI, config.KeyAISearchCount, 5)),
		LongMemory:       s.cfg.GetBoolDef(config.GroupAI, config.KeyAILongMemory, true),
		LongMemoryMax:    int(s.cfg.GetIntDef(config.GroupAI, config.KeyAILongMemoryMax, 50)),
		LongMemoryRecall: int(s.cfg.GetIntDef(config.GroupAI, config.KeyAILongMemoryRecall, 5)),
		Tools:            s.cfg.GetBoolDef(config.GroupAI, config.KeyAITools, true),
		AdminTools:       s.cfg.GetBoolDef(config.GroupAI, config.KeyAIAdminTools, false),
		Buttons:          s.cfg.GetBoolDef(config.GroupAI, config.KeyAIButtonReply, true),
		AdminUsers:       splitList(s.cfg.GetStrDef(config.GroupAI, config.KeyAIAdminUsers, "")),
		SelfCheck:        s.cfg.GetBoolDef(config.GroupAI, config.KeyAISelfCheck, true),
		ContextEnrich:    s.cfg.GetBoolDef(config.GroupAI, config.KeyAIContextEnrich, true),
		Knowledge:        s.cfg.GetBoolDef(config.GroupAI, config.KeyAIKnowledge, false),
		KnowledgeBase:    s.cfg.GetStrDef(config.GroupAI, config.KeyAIKnowledgeBase, ""),
		SceneTuning:      s.cfg.GetBoolDef(config.GroupAI, config.KeyAISceneTuning, false),
		ModelC2C:         strings.TrimSpace(s.cfg.GetStrDef(config.GroupAI, config.KeyAIModelC2C, "")),
		ModelGroup:       strings.TrimSpace(s.cfg.GetStrDef(config.GroupAI, config.KeyAIModelGroup, "")),
		ReplyStyle:       strings.TrimSpace(s.cfg.GetStrDef(config.GroupAI, config.KeyAIReplyStyle, "standard")),
		SafetyFilter:     s.cfg.GetBoolDef(config.GroupAI, config.KeyAISafetyFilter, true),
		BlockedWords:     splitList(s.cfg.GetStrDef(config.GroupAI, config.KeyAIBlockedWords, "")),
		AutoSummary:      s.cfg.GetBoolDef(config.GroupAI, config.KeyAIAutoSummary, false),
		Proactive:        s.cfg.GetBoolDef(config.GroupAI, config.KeyAIProactive, false),
		ProactiveMinutes: int(s.cfg.GetIntDef(config.GroupAI, config.KeyAIProactiveMinutes, 120)),
		ProactiveHours:   strings.TrimSpace(s.cfg.GetStrDef(config.GroupAI, config.KeyAIProactiveHours, "9-23")),
		ProactiveGroups:  splitList(s.cfg.GetStrDef(config.GroupAI, config.KeyAIProactiveGroups, "")),
		MemoryTools:      s.cfg.GetBoolDef(config.GroupAI, config.KeyAIMemoryTools, true),
		ImageEnabled:     s.cfg.GetBoolDef(config.GroupAI, config.KeyAIImageEnabled, false),
		ImageBaseURL:     strings.TrimSpace(s.cfg.GetStrDef(config.GroupAI, config.KeyAIImageBaseURL, "")),
		ImageModel:       strings.TrimSpace(s.cfg.GetStrDef(config.GroupAI, config.KeyAIImageModel, "")),
		ImageSize:        strings.TrimSpace(s.cfg.GetStrDef(config.GroupAI, config.KeyAIImageSize, "1024x1024")),
		ImageDailyMax:    int(s.cfg.GetIntDef(config.GroupAI, config.KeyAIImageDailyMax, 20)),
	}
	if st.ImageSize == "" {
		st.ImageSize = "1024x1024"
	}
	if st.ImageDailyMax <= 0 {
		st.ImageDailyMax = 20
	}
	if raw, err := s.cfg.GetStr(config.GroupAI, config.KeyAIImageAPIKey); err == nil && raw != "" {
		if s.box == nil {
			return st, errors.New("ai: 凭据密钥未初始化")
		}
		plain, derr := s.box.Decrypt(raw)
		if derr != nil {
			return st, fmt.Errorf("ai: 生图 API Key 解密失败: %w", derr)
		}
		st.ImageAPIKey = plain
	}
	st.Enabled = s.cfg.GetBoolDef(config.GroupAI, config.KeyAIEnabled, false)
	if v, err := s.cfg.GetStr(config.GroupAI, config.KeyAITemperature); err == nil && v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			st.Temperature = f
		}
	}
	if raw, err := s.cfg.GetStr(config.GroupAI, config.KeyAIAPIKey); err == nil && raw != "" {
		if s.box == nil {
			return st, errors.New("ai: 凭据密钥未初始化")
		}
		plain, derr := s.box.Decrypt(raw)
		if derr != nil {
			return st, fmt.Errorf("ai: API Key 解密失败: %w", derr)
		}
		st.APIKey = plain
	}
	return st, nil
}

// loadQuoteMode 读取引用回复模式；旧版布尔开关未迁移时按 always / off 自动兼容。
func loadQuoteMode(cfg *config.Service) string {
	if v, err := cfg.GetStr(config.GroupAI, config.KeyAIQuoteMode); err == nil {
		if mode := normalizeQuoteMode(v); mode != "" {
			return mode
		}
	}
	if cfg.GetBoolDef(config.GroupAI, config.KeyAIReplyQuote, false) {
		return QuoteModeAlways
	}
	return QuoteModeOff
}

// normalizeQuoteMode 校验引用模式，非法值返回空串。
func normalizeQuoteMode(raw string) string {
	mode := strings.ToLower(strings.TrimSpace(raw))
	switch mode {
	case QuoteModeOff, QuoteModeAlways, QuoteModeAuto:
		return mode
	}
	return ""
}

// AdminView 后台配置视图（API Key 只回显是否设置与掩码）。
func (s *Service) AdminView() (SettingsView, error) {
	st, err := s.Settings()
	if err != nil {
		return SettingsView{}, err
	}
	_, hasKey := s.cfg.GetStr(config.GroupAI, config.KeyAIAPIKey)
	v := SettingsView{
		Enabled: st.Enabled, BaseURL: st.BaseURL, Model: st.Model,
		SystemPrompt: st.SystemPrompt, Temperature: st.Temperature,
		MaxTokens: st.MaxTokens, HistoryTurns: st.HistoryTurns,
		TriggerMode: st.TriggerMode, TriggerModeC2C: st.TriggerModeC2C, TriggerModeGroup: st.TriggerModeGroup,
		TriggerPrefix: st.TriggerPrefix, BotPrompts: st.BotPrompts,
		GroupWhitelist: st.GroupWhitelist, GroupBlacklist: st.GroupBlacklist,
		UserBlacklist: st.UserBlacklist, RateLimitPerMin: st.RateLimitPerMin,
		ReplyMaxChars: st.ReplyMaxChars, TimeoutMS: st.TimeoutMS,
		StreamC2C: st.StreamC2C, Vision: st.Vision, VisionMax: st.VisionMax, Voice: st.Voice,
		ReplyMarkdown: st.ReplyMarkdown, RichReply: st.RichReply,
		ReplyAtSender: st.ReplyAtSender, QuoteMode: st.QuoteMode, CommandPrefix: st.CommandPrefix,
		Commands:     s.cfg.GetStrDef(config.GroupAI, config.KeyAICommands, ""),
		APIKeySet:    hasKey == nil && strings.TrimSpace(st.APIKey) != "",
		BotWhitelist: st.BotWhitelist, BotBlacklist: st.BotBlacklist,
		MemoryC2C: st.MemoryC2C, MemoryGroup: st.MemoryGroup, MemoryGroupUser: st.MemoryGroupUser,
		Thinking: st.Thinking, ThinkingEffort: st.ThinkingEffort,
		Search: st.Search, SearchCount: st.SearchCount,
		LongMemory: st.LongMemory, LongMemoryMax: st.LongMemoryMax, LongMemoryRecall: st.LongMemoryRecall,
		Tools: st.Tools, AdminTools: st.AdminTools, Buttons: st.Buttons,
		AdminUsers: st.AdminUsers,
		SelfCheck:  st.SelfCheck, ContextEnrich: st.ContextEnrich,
		Knowledge: st.Knowledge, KnowledgeBase: st.KnowledgeBase,
		SceneTuning: st.SceneTuning, ModelC2C: st.ModelC2C, ModelGroup: st.ModelGroup, ReplyStyle: st.ReplyStyle,
		SafetyFilter: st.SafetyFilter, BlockedWords: st.BlockedWords,
		AutoSummary:      st.AutoSummary,
		Proactive:        st.Proactive,
		ProactiveMinutes: st.ProactiveMinutes,
		ProactiveHours:   st.ProactiveHours,
		ProactiveGroups:  st.ProactiveGroups,
		MemoryTools:      st.MemoryTools,
		ImageEnabled:     st.ImageEnabled,
		ImageBaseURL:     st.ImageBaseURL,
		ImageModel:       st.ImageModel,
		ImageSize:        st.ImageSize,
		ImageDailyMax:    st.ImageDailyMax,
		ImageAPIKeySet:   strings.TrimSpace(st.ImageAPIKey) != "",
	}
	if v.ImageAPIKeySet {
		v.ImageAPIKeyMask = maskKey(st.ImageAPIKey)
	}
	if v.APIKeySet {
		v.APIKeyMask = maskKey(st.APIKey)
	}
	if v.GroupWhitelist == nil {
		v.GroupWhitelist = []string{}
	}
	if v.GroupBlacklist == nil {
		v.GroupBlacklist = []string{}
	}
	if v.UserBlacklist == nil {
		v.UserBlacklist = []string{}
	}
	if v.BotWhitelist == nil {
		v.BotWhitelist = []string{}
	}
	if v.BotBlacklist == nil {
		v.BotBlacklist = []string{}
	}
	if v.BotPrompts == nil {
		v.BotPrompts = map[string]string{}
	}
	if v.BlockedWords == nil {
		v.BlockedWords = []string{}
	}
	if v.ProactiveGroups == nil {
		v.ProactiveGroups = []string{}
	}
	if v.ReplyStyle == "" {
		v.ReplyStyle = "standard"
	}
	return v, nil
}

// parseBotPrompts 解析按机器人提示词配置（JSON），非法内容按空处理。
func parseBotPrompts(raw string) map[string]string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return map[string]string{}
	}
	var m map[string]string
	if err := json.Unmarshal([]byte(raw), &m); err != nil || m == nil {
		return map[string]string{}
	}
	return m
}

// formatBotPrompts 序列化按机器人提示词配置，过滤空值。
func formatBotPrompts(m map[string]string) string {
	out := make(map[string]string, len(m))
	for id, prompt := range m {
		id = strings.TrimSpace(id)
		prompt = strings.TrimSpace(prompt)
		if id == "" || prompt == "" {
			continue
		}
		out[id] = prompt
	}
	data, err := json.Marshal(out)
	if err != nil {
		return "{}"
	}
	return string(data)
}

// Save 保存配置（API Key 为空表示保持不变）。
func (s *Service) Save(in Settings) error {
	if s.cfg == nil {
		return errors.New("ai: 配置服务未就绪")
	}
	base := strings.TrimSpace(in.BaseURL)
	if base == "" {
		base = defaultBaseURL
	}
	if err := checkBaseURL(base); err != nil {
		return err
	}
	mode := strings.TrimSpace(in.TriggerMode)
	switch mode {
	case TriggerOff, TriggerAt, TriggerPrefix, TriggerAll:
	default:
		return errors.New("ai: 触发方式必须是 off / at / prefix / all")
	}
	modeC2C := strings.TrimSpace(in.TriggerModeC2C)
	modeGroup := strings.TrimSpace(in.TriggerModeGroup)
	for _, m := range []string{modeC2C, modeGroup} {
		switch m {
		case "", TriggerOff, TriggerAt, TriggerPrefix, TriggerAll:
		default:
			return errors.New("ai: 私聊 / 群聊触发方式必须是 off / at / prefix / all，或留空跟随统一设置")
		}
	}
	if len(in.BotPrompts) > 100 {
		return errors.New("ai: 按机器人提示词最多配置 100 个账号")
	}
	quoteMode := normalizeQuoteMode(in.QuoteMode)
	if quoteMode == "" {
		if strings.TrimSpace(in.QuoteMode) != "" {
			return errors.New("ai: 引用回复模式必须是 off / always / auto")
		}
		quoteMode = QuoteModeOff
	}
	prefix := strings.TrimSpace(in.TriggerPrefix)
	if prefix == "" {
		prefix = "ai"
	}
	if in.Temperature < 0 || in.Temperature > 2 {
		return errors.New("ai: 采样温度必须在 0-2 之间")
	}
	if in.MaxTokens < 1 || in.MaxTokens > 8192 {
		return errors.New("ai: 最大输出 Token 必须在 1-8192 之间")
	}
	if in.HistoryTurns < 0 || in.HistoryTurns > 50 {
		return errors.New("ai: 上下文轮数必须在 0-50 之间")
	}
	if in.RateLimitPerMin < 0 || in.RateLimitPerMin > 1000 {
		return errors.New("ai: 每分钟上限必须在 0-1000 之间")
	}
	if in.ReplyMaxChars < 100 || in.ReplyMaxChars > 10000 {
		return errors.New("ai: 单条回复字符上限必须在 100-10000 之间")
	}
	if in.TimeoutMS < 5000 || in.TimeoutMS > 180000 {
		return errors.New("ai: 请求超时必须在 5000-180000 毫秒之间")
	}
	if in.VisionMax < 1 || in.VisionMax > 9 {
		return errors.New("ai: 最多识别图片数必须在 1-9 之间")
	}
	if in.SearchCount == 0 {
		in.SearchCount = 5
	}
	if in.SearchCount < 1 || in.SearchCount > 20 {
		return errors.New("ai: 搜索结果条数必须在 1-20 之间")
	}
	effort := strings.ToLower(strings.TrimSpace(in.ThinkingEffort))
	switch effort {
	case "", "low", "medium", "high", "xhigh", "max":
	default:
		return errors.New("ai: 思考强度必须是 low / medium / high / xhigh / max")
	}
	if effort == "" {
		effort = "high"
	}
	if in.LongMemoryMax == 0 {
		in.LongMemoryMax = 50
	}
	if in.LongMemoryRecall == 0 {
		in.LongMemoryRecall = 5
	}
	if in.LongMemoryMax < 5 || in.LongMemoryMax > 200 {
		return errors.New("ai: 长期记忆条数上限必须在 5-200 之间")
	}
	if in.LongMemoryRecall < 1 || in.LongMemoryRecall > 20 {
		return errors.New("ai: 每次召回条数必须在 1-20 之间")
	}
	cmdPrefix := strings.TrimSpace(in.CommandPrefix)
	if cmdPrefix == "" {
		cmdPrefix = "/"
	}
	if len([]rune(cmdPrefix)) > 3 {
		return errors.New("ai: 指令前缀最多 3 个字符")
	}
	if in.Commands == nil {
		in.Commands = map[string]string{}
	}
	if len(in.Commands) > 50 {
		return errors.New("ai: 参数指令最多 50 条")
	}
	for name := range in.Commands {
		if strings.ContainsAny(name, " \t=/=") || name == "" {
			return fmt.Errorf("ai: 指令名「%s」不合法，不能包含空格或等号", name)
		}
	}
	style := strings.ToLower(strings.TrimSpace(in.ReplyStyle))
	switch style {
	case "":
		style = "standard"
	case "concise", "standard", "detailed":
	default:
		return errors.New("ai: 回复风格必须是 concise / standard / detailed")
	}
	if in.ProactiveMinutes == 0 {
		in.ProactiveMinutes = 120
	}
	if in.ProactiveMinutes < 10 || in.ProactiveMinutes > 1440 {
		return errors.New("ai: 主动搭话间隔必须在 10-1440 分钟之间")
	}
	hours := strings.TrimSpace(in.ProactiveHours)
	if hours == "" {
		hours = "9-23"
	}
	if _, _, ok := parseHourRange(hours); !ok {
		return errors.New("ai: 主动搭话时段格式应为 9-23 这样的小时区间")
	}

	items := map[string]string{
		config.KeyAIBaseURL:           base,
		config.KeyAIModel:             strings.TrimSpace(in.Model),
		config.KeyAISystemPrompt:      strings.TrimSpace(in.SystemPrompt),
		config.KeyAIBotSystemPrompts:  formatBotPrompts(in.BotPrompts),
		config.KeyAITemperature:       strconv.FormatFloat(in.Temperature, 'f', -1, 64),
		config.KeyAIMaxTokens:         strconv.Itoa(in.MaxTokens),
		config.KeyAIHistoryTurns:      strconv.Itoa(in.HistoryTurns),
		config.KeyAITriggerMode:       mode,
		config.KeyAITriggerModeC2C:    modeC2C,
		config.KeyAITriggerModeGroup:  modeGroup,
		config.KeyAITriggerPrefix:     prefix,
		config.KeyAIGroupWhitelist:    strings.Join(cleanList(in.GroupWhitelist), ","),
		config.KeyAIGroupBlacklist:    strings.Join(cleanList(in.GroupBlacklist), ","),
		config.KeyAIUserBlacklist:     strings.Join(cleanList(in.UserBlacklist), ","),
		config.KeyAIRateLimit:         strconv.Itoa(in.RateLimitPerMin),
		config.KeyAIReplyMaxChars:     strconv.Itoa(in.ReplyMaxChars),
		config.KeyAITimeoutMS:         strconv.Itoa(in.TimeoutMS),
		config.KeyAIEnabled:           strconv.FormatBool(in.Enabled),
		config.KeyAIStreamC2C:         strconv.FormatBool(in.StreamC2C),
		config.KeyAIVision:            strconv.FormatBool(in.Vision),
		config.KeyAIVisionMax:         strconv.Itoa(in.VisionMax),
		config.KeyAIVoice:             strconv.FormatBool(in.Voice),
		config.KeyAIReplyMarkdown:     strconv.FormatBool(in.ReplyMarkdown),
		config.KeyAIRichReply:         strconv.FormatBool(in.RichReply),
		config.KeyAIReplyAtSender:     strconv.FormatBool(in.ReplyAtSender),
		config.KeyAIReplyQuote:        strconv.FormatBool(quoteMode == QuoteModeAlways),
		config.KeyAIQuoteMode:         quoteMode,
		config.KeyAICommandPrefix:     cmdPrefix,
		config.KeyAICommands:          formatCommands(in.Commands),
		config.KeyAIBotWhitelist:      strings.Join(cleanList(in.BotWhitelist), ","),
		config.KeyAIBotBlacklist:      strings.Join(cleanList(in.BotBlacklist), ","),
		config.KeyAIMemoryC2C:         strconv.FormatBool(in.MemoryC2C),
		config.KeyAIMemoryGroup:       strconv.FormatBool(in.MemoryGroup),
		config.KeyAIMemoryGroupMember: strconv.FormatBool(in.MemoryGroupUser),
		config.KeyAIThinking:          strconv.FormatBool(in.Thinking),
		config.KeyAIThinkingEffort:    effort,
		config.KeyAISearch:            strconv.FormatBool(in.Search),
		config.KeyAISearchCount:       strconv.Itoa(in.SearchCount),
		config.KeyAILongMemory:        strconv.FormatBool(in.LongMemory),
		config.KeyAILongMemoryMax:     strconv.Itoa(in.LongMemoryMax),
		config.KeyAILongMemoryRecall:  strconv.Itoa(in.LongMemoryRecall),
		config.KeyAITools:             strconv.FormatBool(in.Tools),
		config.KeyAIAdminTools:        strconv.FormatBool(in.AdminTools),
		config.KeyAIButtonReply:       strconv.FormatBool(in.Buttons),
		config.KeyAIAdminUsers:        strings.Join(cleanList(in.AdminUsers), ","),
		config.KeyAISelfCheck:         strconv.FormatBool(in.SelfCheck),
		config.KeyAIContextEnrich:     strconv.FormatBool(in.ContextEnrich),
		config.KeyAIKnowledge:         strconv.FormatBool(in.Knowledge),
		config.KeyAIKnowledgeBase:     strings.TrimSpace(in.KnowledgeBase),
		config.KeyAISceneTuning:       strconv.FormatBool(in.SceneTuning),
		config.KeyAIModelC2C:          strings.TrimSpace(in.ModelC2C),
		config.KeyAIModelGroup:        strings.TrimSpace(in.ModelGroup),
		config.KeyAIReplyStyle:        style,
		config.KeyAISafetyFilter:      strconv.FormatBool(in.SafetyFilter),
		config.KeyAIBlockedWords:      strings.Join(cleanList(in.BlockedWords), ","),
		config.KeyAIAutoSummary:       strconv.FormatBool(in.AutoSummary),
		config.KeyAIProactive:         strconv.FormatBool(in.Proactive),
		config.KeyAIProactiveMinutes:  strconv.Itoa(in.ProactiveMinutes),
		config.KeyAIProactiveHours:    hours,
		config.KeyAIProactiveGroups:   strings.Join(cleanList(in.ProactiveGroups), ","),
		config.KeyAIMemoryTools:       strconv.FormatBool(in.MemoryTools),
		config.KeyAIImageEnabled:      strconv.FormatBool(in.ImageEnabled),
		config.KeyAIImageBaseURL:      strings.TrimSpace(in.ImageBaseURL),
		config.KeyAIImageModel:        strings.TrimSpace(in.ImageModel),
		config.KeyAIImageSize:         strings.TrimSpace(in.ImageSize),
		config.KeyAIImageDailyMax:     strconv.Itoa(in.ImageDailyMax),
	}
	if strings.TrimSpace(in.ImageSize) == "" {
		items[config.KeyAIImageSize] = "1024x1024"
	}
	if in.ImageDailyMax <= 0 {
		items[config.KeyAIImageDailyMax] = "20"
	}

	if base := strings.TrimSpace(in.ImageBaseURL); base != "" &&
		!strings.HasPrefix(base, "http://") && !strings.HasPrefix(base, "https://") {
		return errors.New("ai: 生图服务地址必须是 http/https")
	}
	if strings.TrimSpace(in.ImageAPIKey) != "" {
		if s.box == nil {
			return errors.New("ai: 凭据密钥未初始化")
		}
		enc, err := s.box.Encrypt(strings.TrimSpace(in.ImageAPIKey))
		if err != nil {
			return fmt.Errorf("ai: 生图 API Key 加密失败: %w", err)
		}
		items[config.KeyAIImageAPIKey] = enc
	}
	if strings.TrimSpace(in.APIKey) != "" {
		if s.box == nil {
			return errors.New("ai: 凭据密钥未初始化")
		}
		enc, err := s.box.Encrypt(strings.TrimSpace(in.APIKey))
		if err != nil {
			return fmt.Errorf("ai: API Key 加密失败: %w", err)
		}
		items[config.KeyAIAPIKey] = enc
	}
	for key, value := range items {
		if err := s.cfg.Set(config.GroupAI, key, value, "web"); err != nil {
			return fmt.Errorf("ai: 保存 %s 失败: %w", key, err)
		}
	}
	return nil
}

// Usage 用量汇总 + 最近记录。
func (s *Service) Usage(limit int) (UsageSummary, error) {
	var out UsageSummary
	db := s.store.GORM().Model(&model.AIUsage{})
	if err := db.Count(&out.TotalRequests).Error; err != nil {
		return out, fmt.Errorf("ai: 统计用量失败: %w", err)
	}
	var okCount int64
	if err := s.store.GORM().Model(&model.AIUsage{}).Where("ok = ?", true).Count(&okCount).Error; err != nil {
		return out, fmt.Errorf("ai: 统计用量失败: %w", err)
	}
	out.OK = okCount
	out.Failed = out.TotalRequests - okCount
	var sums struct {
		Prompt     int64
		Completion int64
		Total      int64
		CacheHit   int64
		CacheMiss  int64
	}
	if err := s.store.GORM().Model(&model.AIUsage{}).
		Select("COALESCE(SUM(prompt_tokens),0) AS prompt, COALESCE(SUM(completion_tokens),0) AS completion, COALESCE(SUM(total_tokens),0) AS total, COALESCE(SUM(cache_hit_tokens),0) AS cache_hit, COALESCE(SUM(cache_miss_tokens),0) AS cache_miss").
		Scan(&sums).Error; err != nil {
		return out, fmt.Errorf("ai: 统计 token 失败: %w", err)
	}
	out.PromptTokens, out.CompletionTokens, out.TotalTokens = sums.Prompt, sums.Completion, sums.Total
	out.CacheHitTokens, out.CacheMissTokens = sums.CacheHit, sums.CacheMiss
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	var recent []model.AIUsage
	if err := s.store.GORM().Order("id DESC").Limit(limit).Find(&recent).Error; err != nil {
		return out, fmt.Errorf("ai: 查询用量记录失败: %w", err)
	}
	out.Recent = recent
	return out, nil
}

// UsageRecords 分页查询全部调用记录（管理后台「查看全部」）。
func (s *Service) UsageRecords(page, size int) ([]model.AIUsage, int64, error) {
	if page < 1 {
		page = 1
	}
	if size <= 0 {
		size = 20
	}
	if size > 200 {
		size = 200
	}
	db := s.store.GORM().Model(&model.AIUsage{})
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("ai: 统计调用记录失败: %w", err)
	}
	rows := make([]model.AIUsage, 0, size)
	if err := db.Order("id DESC").Limit(size).Offset((page - 1) * size).Find(&rows).Error; err != nil {
		return nil, 0, fmt.Errorf("ai: 查询调用记录失败: %w", err)
	}
	return rows, total, nil
}

// modelUsage 组装一条用量记录（res 为 nil 表示调用失败）。
func modelUsage(snap snapshot, source, modelName string, res *ChatResult, err error) model.AIUsage {
	u := model.AIUsage{
		BotID: snap.BotID, Scene: snap.Scene, PeerID: snap.PeerID, UserID: snap.UserID,
		Source: source, Model: modelName,
	}
	if res != nil {
		u.Model = res.Model
		u.PromptTokens = res.PromptTokens
		u.CompletionTokens = res.CompletionTokens
		u.TotalTokens = res.TotalTokens
		u.CacheHitTokens = res.CacheHitTokens
		u.CacheMissTokens = res.CacheMissTokens
		u.LatencyMS = res.Latency.Milliseconds()
		u.OK = true
	}
	if err != nil {
		u.Error = err.Error()
	}
	return u
}

// recordUsage 异步无关地落一条用量（失败只记日志，不影响主流程）。
func (s *Service) recordUsage(u model.AIUsage) {
	if s.store == nil {
		return
	}
	u.CreatedAt = time.Now()
	if u.Error != "" && len(u.Error) > 300 {
		u.Error = u.Error[:300]
	}
	if err := s.store.GORM().Create(&u).Error; err != nil {
		s.log.Warn("写入 AI 用量失败", "err", err)
	}
}

// checkBaseURL 校验服务地址：仅 http/https，禁止携带查询串与片段。
func checkBaseURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("ai: 服务地址无效: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return errors.New("ai: 服务地址仅支持 http/https")
	}
	if u.Host == "" {
		return errors.New("ai: 服务地址缺少主机名")
	}
	if u.RawQuery != "" || u.Fragment != "" {
		return errors.New("ai: 服务地址不能携带查询参数或片段")
	}
	return nil
}

// maskKey API Key 掩码：保留头 4 位与末 4 位。
func maskKey(key string) string {
	key = strings.TrimSpace(key)
	if len(key) <= 8 {
		return "****"
	}
	return key[:4] + "****" + key[len(key)-4:]
}

// splitList 逗号/换行/空白分隔的名单拆分。
func splitList(raw string) []string {
	return cleanList(strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == '，' || r == '\n' || r == '\r' || r == '\t' || r == ' '
	}))
}

func cleanList(in []string) []string {
	out := make([]string, 0, len(in))
	for _, v := range in {
		v = strings.TrimSpace(v)
		if v != "" {
			out = append(out, v)
		}
	}
	return out
}
