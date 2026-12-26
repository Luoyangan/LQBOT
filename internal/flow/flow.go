// Package flow 多轮会话流程（Phase 8 / §3.2.13）：
// 管理员定义多步骤引导流程（问卷 / 登记等），机器人按步骤发消息并等待用户回复，
// 用户回复推进到下一步直至完成。规则动作序列中的 wait_reply 动作负责进入会话等待；
// 本包 HandleEvent 挂在事件分发管道（规则引擎之前）：命中等待中会话时消费该消息
// （置 ev.Blocked = true，规则引擎对 Blocked 事件整体跳过），否则直接放行不拦截。
//
// 会话键为 (BotID, UserID, Scene)——BotID 参与键保证多账号之间互不串话。
// 状态机：进入 → 等待 →（回复推进 / 超时 expired / 取消词 canceled）→ 完成 completed。
package flow

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"lqbot/internal/actions"
	"lqbot/internal/event"
	"lqbot/internal/storage"
	"lqbot/internal/vars"

	"gorm.io/gorm"
)

// 会话状态。
const (
	StatusWaiting   = "waiting"   // 等待用户回复
	StatusCompleted = "completed" // 流程走完
	StatusExpired   = "expired"   // 等待超时
	StatusCanceled  = "canceled"  // 用户取消词 / 管理端取消
)

// 默认配置。
const (
	DefaultCancelWord = "取消" // 流程未配置取消词时的兜底
	DefaultTimeoutSec = 300   // 流程 / 步骤均未配置超时时的兜底（秒）
	MaxSteps          = 64    // 单流程步骤数上限
	MaxAnswerLen      = 2000  // 单条回答长度上限（超出截断，保护存储）
	sweepInterval     = 30 * time.Second
)

// Step 流程步骤：机器人发出 Text（支持 {变量}）后，按 WaitReply 决定是否等待回复。
type Step struct {
	Text        string `json:"text"`         // 本步骤消息文本（支持 {session.xxx} / {user.nickname} 等变量）
	Markdown    bool   `json:"markdown"`     // 按 Markdown 投递
	WaitReply   bool   `json:"wait_reply"`   // 是否等待用户回复（false = 通知性步骤，发完立即走下一步）
	VarName     string `json:"var_name"`     // 回答存入的会话变量名（{session.<var_name>}），空自动 answer{n}
	TimeoutSec  int    `json:"timeout_sec"`  // 本步骤等待超时秒数（0 = 用流程默认）
	TimeoutText string `json:"timeout_text"` // 本步骤超时提示（空 = 用流程默认）
	SkipWords   string `json:"skip_words"`   // 跳步词（逗号/换行分隔）：命中则跳过本步骤（不保存回答）
}

// timeoutSec 步骤生效超时秒数（步骤未配置回落流程默认，再回落全局默认）。
func (st Step) timeoutSec(def int) int {
	if st.TimeoutSec > 0 {
		return st.TimeoutSec
	}
	if def > 0 {
		return def
	}
	return DefaultTimeoutSec
}

// timeoutText 步骤生效超时提示（步骤未配置回落流程默认）。
func (st Step) timeoutText(def string) string {
	if strings.TrimSpace(st.TimeoutText) != "" {
		return st.TimeoutText
	}
	return def
}

// varNameOf 本步骤回答的变量名（空则自动 answer{n}，n 为 1 起的步骤序号）。
func (st Step) varNameOf(index int) string {
	name := strings.TrimSpace(st.VarName)
	if name == "" {
		return fmt.Sprintf("answer%d", index+1)
	}
	return name
}

// skipWords 解析跳步词列表。
func (st Step) skipWords() []string { return splitWords(st.SkipWords) }

// FlowDef 会话流程定义（session_flows 表）。
type FlowDef struct {
	ID           uint64    `gorm:"primaryKey" json:"id"`
	Name         string    `gorm:"size:128" json:"name"`
	Remark       string    `gorm:"size:255" json:"remark"`
	CancelWords  string    `gorm:"size:255" json:"cancel_words"`  // 取消词（逗号/换行分隔，空 = 默认「取消」）
	CancelReply  string    `gorm:"size:255" json:"cancel_reply"`  // 取消确认文案（空 = 不回复）
	TimeoutSec   int       `json:"timeout_sec"`                   // 默认步骤超时秒数（0 = 全局默认）
	TimeoutReply string    `gorm:"size:255" json:"timeout_reply"` // 默认超时提示文案（空 = 超时不提示）
	Steps        string    `gorm:"type:text" json:"steps"`        // []Step JSON
	Enabled      bool      `json:"enabled"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// TableName 表名。
func (FlowDef) TableName() string { return "session_flows" }

// StepList 解析步骤列表。
func (f *FlowDef) StepList() []Step {
	var steps []Step
	if strings.TrimSpace(f.Steps) != "" {
		_ = json.Unmarshal([]byte(f.Steps), &steps)
	}
	return steps
}

// cancelWords 解析取消词列表（未配置时回落默认「取消」）。
func (f *FlowDef) cancelWords() []string {
	words := splitWords(f.CancelWords)
	if len(words) == 0 {
		words = []string{DefaultCancelWord}
	}
	return words
}

// Session 会话实例（flow_sessions 表）：key = (BotID, UserID, Scene)，BotID 参与键杜绝跨账号串话。
type Session struct {
	ID         uint64     `gorm:"primaryKey" json:"id"`
	BotID      string     `gorm:"size:32;index:idx_flow_sess_key,priority:1" json:"bot_id"`
	UserID     string     `gorm:"size:64;index:idx_flow_sess_key,priority:2" json:"user_id"`
	Scene      string     `gorm:"size:16;index:idx_flow_sess_key,priority:3" json:"scene"` // 场景域（guild 归一为 channel）
	PeerID     string     `gorm:"size:64" json:"peer_id"`                                  // 回复目标（群 openid / 用户 openid / 频道 id）
	GroupID    string     `gorm:"size:64" json:"group_id"`
	FlowID     uint64     `gorm:"index" json:"flow_id"`
	FlowName   string     `gorm:"size:128" json:"flow_name"` // 快照（流程删除后仍可展示）
	StepIndex  int        `json:"step_index"`                // 当前等待的步骤下标
	Status     string     `gorm:"size:16;index" json:"status"`
	Vars       string     `gorm:"type:text" json:"vars"` // JSON：{answer1: "...", ...}
	LastMsg    string     `gorm:"type:text" json:"last_msg"`
	ExpireAt   time.Time  `json:"expire_at"` // 当前等待的截止时刻
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
	FinishedAt *time.Time `json:"finished_at"`
}

// TableName 表名。
func (Session) TableName() string { return "flow_sessions" }

// VarMap 解析会话变量。
func (sess *Session) VarMap() map[string]any {
	out := map[string]any{}
	if strings.TrimSpace(sess.Vars) != "" {
		_ = json.Unmarshal([]byte(sess.Vars), &out)
	}
	return out
}

// Service 会话流程服务。
type Service struct {
	store  storage.SQLStore
	db     *gorm.DB
	log    *slog.Logger
	varsE  *vars.Engine
	sender actions.Sender

	mu       sync.RWMutex
	flows    map[uint64]*FlowDef // 已启用流程（Reload 时加载）
	inline   map[uint64]*FlowDef // 内联单步流程（wait_reply 动作创建，随会话存在）
	nowFn    func() time.Time    // 可注入时钟（测试用）
	stopCh   chan struct{}       // 后台超时清理协程停止信号
	stopOnce sync.Once
}

// New 创建服务并注册模型（自动建表）、加载启用流程、启动后台超时清理。
func New(store storage.SQLStore, log *slog.Logger) (*Service, error) {
	if log == nil {
		log = slog.Default()
	}
	if err := store.Register(&FlowDef{}, &Session{}); err != nil {
		return nil, fmt.Errorf("flow: 注册模型失败: %w", err)
	}
	s := &Service{
		store:  store,
		db:     store.GORM(),
		log:    log,
		varsE:  vars.NewEngine(),
		flows:  map[uint64]*FlowDef{},
		inline: map[uint64]*FlowDef{},
		nowFn:  time.Now,
		stopCh: make(chan struct{}),
	}
	if err := s.Reload(); err != nil {
		return nil, err
	}
	go s.sweepLoop()
	return s, nil
}

// Reload 重新加载启用中的流程定义。
func (s *Service) Reload() error {
	var list []FlowDef
	if err := s.db.Where("enabled = ?", true).Find(&list).Error; err != nil {
		return fmt.Errorf("flow: 加载流程失败: %w", err)
	}
	flows := make(map[uint64]*FlowDef, len(list))
	for i := range list {
		flows[list[i].ID] = &list[i]
	}
	s.mu.Lock()
	s.flows = flows
	s.mu.Unlock()
	s.log.Info("会话流程已加载", "count", len(flows))
	return nil
}

// SetSender 注入回复投递通道（主程序装配时接线，与规则引擎同一 Sender）。
func (s *Service) SetSender(sender actions.Sender) { s.sender = sender }

// Close 停止后台清理协程（进程优雅停机时调用）。
func (s *Service) Close() {
	s.stopOnce.Do(func() { close(s.stopCh) })
}

// flowByID 取启用流程（内存快照；不存在返回 nil）。
func (s *Service) flowByID(id uint64) *FlowDef {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.flows[id]
}

// findFlow 按 id（数字）或名称查找启用流程（wait_reply 动作引用用）。
func (s *Service) findFlow(ref string) *FlowDef {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return nil
	}
	var id uint64
	if _, err := fmt.Sscanf(ref, "%d", &id); err == nil && id > 0 {
		if f := s.flowByID(id); f != nil {
			return f
		}
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, f := range s.flows {
		if f.Name == ref {
			return f
		}
	}
	return nil
}

// flowFor 取会话对应的流程定义：内联流程优先，其次启用流程；都没有返回 nil。
func (s *Service) flowFor(sess *Session) *FlowDef {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if f, ok := s.inline[sess.ID]; ok {
		return f
	}
	return s.flows[sess.FlowID]
}

// setInlineFlow 登记内联流程定义（会话创建后调用）。
func (s *Service) setInlineFlow(sessID uint64, f *FlowDef) {
	s.mu.Lock()
	s.inline[sessID] = f
	s.mu.Unlock()
}

// dropInlineFlow 会话结束时清理内联流程。
func (s *Service) dropInlineFlow(sessID uint64) {
	s.mu.Lock()
	delete(s.inline, sessID)
	s.mu.Unlock()
}

// splitWords 拆分词组：英文/中文逗号、分号、换行分隔，去空白与空项。
func splitWords(s string) []string {
	parts := strings.FieldsFunc(s, func(r rune) bool {
		return r == ',' || r == '，' || r == '\n' || r == '\r' || r == ';'
	})
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// matchWords 判断文本是否命中词组（去除首尾空白后精确比较，忽略大小写）。
func matchWords(text string, words []string) bool {
	text = strings.TrimSpace(text)
	if text == "" {
		return false
	}
	for _, w := range words {
		if strings.EqualFold(text, w) {
			return true
		}
	}
	return false
}

// peerOf 事件回复目标（与规则引擎投递语义一致：频道私信取 guild_id，子频道取子频道 id）。
func peerOf(ev *event.Event) (scene, peer string) {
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
