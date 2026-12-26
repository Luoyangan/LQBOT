// Package webhookout 出站 Webhook（Phase 8）：
// 把机器人收到的事件按端点订阅规则（事件名通配 + 账号过滤）异步推送到外部 URL。
// 请求签名：X-LQBOT-Signature: sha256=hex(hmac_sha256(secret, body))；
// 另附 X-LQBOT-Timestamp / X-LQBOT-Event / X-LQBOT-Delivery 三个头。
package webhookout

import (
	"bytes"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"gorm.io/gorm"

	"lqbot/internal/egress"
	"lqbot/internal/event"
	"lqbot/internal/model"
	"lqbot/internal/storage"
)

// 投递状态取值。
const (
	StatusPending = "pending"
	StatusSuccess = "success"
	StatusFailed  = "failed"
)

// 投递参数：最多尝试 6 次（首次 + 5 次重试），退避 1s/5s/30s/60s/300s。
const (
	maxAttempts   = 6
	queueCapacity = 256
	maxRespBody   = 2 * 1024  // 响应体落库截断上限
	testEventName = "test"    // 手动测试使用的事件名
)

// defaultBackoffs 每次重试前的等待时长（下标 = 已失败次数 - 1）。
var defaultBackoffs = []time.Duration{time.Second, 5 * time.Second, 30 * time.Second, time.Minute, 5 * time.Minute}

// 业务错误。
var (
	ErrEndpointNotFound = errors.New("webhookout: 端点不存在")
	ErrInvalidEndpoint  = errors.New("webhookout: 端点参数无效")
)

// Spec 端点创建/更新入参。
type Spec struct {
	Name    string   // 名称（必填）
	URL     string   // 接收地址（必填，http/https）
	Secret  string   // 签名密钥（可空）
	Events  []string // 订阅事件名，支持通配（如 group_*、*_message_create），空 = 全部
	BotID   string   // 限定账号，空 = 全部账号
	Headers string   // 自定义请求头 JSON 对象文本，空 = 无
	Enabled bool
	Remark  string
}

// TestResult 手动测试结果。
type TestResult struct {
	OK         bool   `json:"ok"`
	StatusCode int    `json:"status_code"`
	DurationMS int64  `json:"duration_ms"`
	Error      string `json:"error,omitempty"`
}

// endpointCache 缓存的启用端点（事件名通配已预解析，避免每条事件重复解析 JSON）。
type endpointCache struct {
	ep      model.WebhookEndpoint
	patterns []string // 小写化后的模式；空 = 全部事件
}

// deliveryTask 一次投递任务（重试共享同一份 payload 与投递 ID）。
type deliveryTask struct {
	endpoint   model.WebhookEndpoint
	deliveryID string // 投递唯一 id（X-LQBOT-Delivery 与 payload.id）
	eventName  string
	botID      string
	body       []byte // JSON 请求体
}

// Service 出站 Webhook 服务。
type Service struct {
	store  storage.SQLStore
	gormDB *gorm.DB
	log    *slog.Logger
	client *http.Client

	// allowLoopback 放行回环地址（仅测试场景；生产保持 false 以启用 SSRF 防护）。
	allowLoopback bool

	backoffs []time.Duration // 重试退避（Close 前可被测试覆盖）

	mu    sync.RWMutex
	cache []endpointCache

	briefMu   sync.RWMutex
	botBrief  func(botID string) (name string, ok bool) // main 注入：botID → 账号备注名

	queue chan *deliveryTask
	done  chan struct{}
	close sync.Once
	wg    sync.WaitGroup
}

// New 创建服务：注册数据模型、加载端点缓存并启动投递 worker 与后台清理。
func New(store storage.SQLStore, log *slog.Logger) (*Service, error) {
	if store == nil {
		return nil, errors.New("webhookout: store 不能为空")
	}
	if log == nil {
		log = slog.Default()
	}
	if err := store.Register(&model.WebhookEndpoint{}, &model.WebhookDelivery{}); err != nil {
		return nil, fmt.Errorf("webhookout: 注册模型失败: %w", err)
	}
	s := &Service{
		store:    store,
		gormDB:   store.GORM(),
		log:      log,
		client:   egress.NewClient(10*time.Second, false),
		backoffs: defaultBackoffs,
		queue:    make(chan *deliveryTask, queueCapacity),
		done:     make(chan struct{}),
	}
	s.reload()
	s.wg.Add(2)
	go s.worker()
	go s.cleanupLoop()
	return s, nil
}

// SetBotBrief 注入 botID → 账号名 查询函数（main 在账号系统就绪后调用）。
func (s *Service) SetBotBrief(fn func(botID string) (name string, ok bool)) {
	s.briefMu.Lock()
	s.botBrief = fn
	s.briefMu.Unlock()
}

// botName 查询账号名：优先注入器，回落事件自带档案。
func (s *Service) botName(botID string, ev *event.Event) string {
	s.briefMu.RLock()
	fn := s.botBrief
	s.briefMu.RUnlock()
	if fn != nil {
		if name, ok := fn(botID); ok && name != "" {
			return name
		}
	}
	if ev != nil && ev.Bot != nil && ev.Bot.ID == botID {
		return ev.Bot.Name
	}
	return ""
}

// reload 重建启用端点缓存（CRUD 与启停后调用）。
func (s *Service) reload() {
	var eps []model.WebhookEndpoint
	if err := s.gormDB.Where("enabled = ?", true).Find(&eps).Error; err != nil {
		s.log.Warn("加载出站 Webhook 端点失败", "err", err)
		return
	}
	cache := make([]endpointCache, 0, len(eps))
	for _, ep := range eps {
		cache = append(cache, endpointCache{ep: ep, patterns: parsePatterns(ep.Events)})
	}
	s.mu.Lock()
	s.cache = cache
	s.mu.Unlock()
}

// parsePatterns 解析端点的订阅事件名（JSON 数组），小写化并去空；解析失败视为全部事件。
func parsePatterns(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	var items []string
	if err := json.Unmarshal([]byte(raw), &items); err != nil {
		return nil
	}
	out := make([]string, 0, len(items))
	for _, it := range items {
		if it = strings.ToLower(strings.TrimSpace(it)); it != "" {
			out = append(out, it)
		}
	}
	return out
}

// matchPattern 单个通配模式匹配事件名：`*` 匹配任意字符序列（如 group_* / *_message_create / 全部 *）。
func matchPattern(pattern, name string) bool {
	if pattern == "*" {
		return true
	}
	parts := strings.Split(pattern, "*")
	if len(parts) == 1 {
		return pattern == name
	}
	if !strings.HasPrefix(name, parts[0]) {
		return false
	}
	rest := name[len(parts[0]):]
	for _, mid := range parts[1 : len(parts)-1] {
		idx := strings.Index(rest, mid)
		if idx < 0 {
			return false
		}
		rest = rest[idx+len(mid):]
	}
	return strings.HasSuffix(rest, parts[len(parts)-1])
}

// matchEvents 判断事件名是否命中端点订阅（patterns 空 = 全部）。
func matchEvents(patterns []string, eventName string) bool {
	if len(patterns) == 0 {
		return true
	}
	name := strings.ToLower(eventName)
	for _, p := range patterns {
		if matchPattern(p, name) {
			return true
		}
	}
	return false
}

// matchBot 判断事件账号是否命中端点限定（ep.BotID 空 = 全部账号）。
func matchBot(ep model.WebhookEndpoint, botID string) bool {
	return ep.BotID == "" || ep.BotID == botID
}

// HandleEvent 处理事件：按端点过滤后异步入队（队列满时丢弃并记日志，不阻塞事件管道）。
func (s *Service) HandleEvent(ev *event.Event) {
	if ev == nil {
		return
	}
	s.mu.RLock()
	cache := make([]endpointCache, len(s.cache))
	copy(cache, s.cache)
	s.mu.RUnlock()
	if len(cache) == 0 {
		return
	}
	for _, c := range cache {
		if !matchBot(c.ep, ev.BotID) || !matchEvents(c.patterns, ev.EventName) {
			continue
		}
		id := newID()
		body, err := buildPayload(ev, s.botName(ev.BotID, ev), id)
		if err != nil {
			s.log.Warn("构建出站 Webhook payload 失败", "event", ev.EventName, "err", err)
			continue
		}
		task := &deliveryTask{
			endpoint:   c.ep,
			deliveryID: id,
			eventName:  ev.EventName,
			botID:      ev.BotID,
			body:       body,
		}
		select {
		case s.queue <- task:
		default:
			s.log.Warn("出站 Webhook 队列已满，丢弃投递",
				"endpoint", c.ep.Name, "event", ev.EventName)
		}
	}
}

// worker 后台投递 goroutine：顺序消费队列，Close 时退出。
func (s *Service) worker() {
	defer s.wg.Done()
	for {
		select {
		case t := <-s.queue:
			s.deliver(t)
		case <-s.done:
			return
		}
	}
}

// deliver 执行一次投递任务：每次尝试写一条 delivery 记录，失败按退避重试。
func (s *Service) deliver(t *deliveryTask) {
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		rec := &model.WebhookDelivery{
			EndpointID: t.endpoint.ID,
			EventName:  t.eventName,
			BotID:      t.botID,
			Payload:    string(t.body),
			Status:     StatusPending,
			Attempts:   attempt,
			CreatedAt:  time.Now(),
		}
		if err := s.gormDB.Create(rec).Error; err != nil {
			s.log.Warn("写出站 Webhook 投递记录失败", "endpoint", t.endpoint.Name, "err", err)
		}

		start := time.Now()
		code, respBody, err := s.post(t)
		duration := time.Since(start).Milliseconds()

		// 尝试结果落库：更新当前 pending 记录 + 端点最近状态。
		now := time.Now()
		status := StatusFailed
		if err == nil {
			status = StatusSuccess
		}
		fails := map[string]any{
			"status": status, "response_code": code,
			"response_body": truncate(respBody, maxRespBody),
			"duration_ms":   duration,
		}
		if err != nil {
			fails["error"] = truncate(err.Error(), 512)
		}
		if rec.ID != 0 {
			if uerr := s.gormDB.Model(&model.WebhookDelivery{}).Where("id = ?", rec.ID).Updates(fails).Error; uerr != nil {
				s.log.Warn("更新出站 Webhook 投递记录失败", "id", rec.ID, "err", uerr)
			}
		}
		s.markResult(t.endpoint.ID, status, now)
		if err == nil {
			return
		}
		s.log.Info("出站 Webhook 投递失败",
			"endpoint", t.endpoint.Name, "event", t.eventName,
			"attempt", attempt, "code", code, "err", err)
		if attempt < maxAttempts {
			select {
			case <-time.After(s.backoffs[attempt-1]):
			case <-s.done: // 服务关闭时不再重试
				return
			}
		}
	}
}

// post 发送 HTTP POST 并返回（响应码, 响应体, 错误）；2xx 视为成功。
func (s *Service) post(t *deliveryTask) (int, string, error) {
	// 投递前再次校验目标（防 DNS 重绑定 / 保存后解析变化）
	if err := s.checkURL(t.endpoint.URL); err != nil {
		return 0, "", err
	}
	req, err := http.NewRequest(http.MethodPost, t.endpoint.URL, bytes.NewReader(t.body))
	if err != nil {
		return 0, "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-LQBOT-Signature", signBody(t.endpoint.Secret, t.body))
	req.Header.Set("X-LQBOT-Timestamp", strconv.FormatInt(time.Now().Unix(), 10))
	req.Header.Set("X-LQBOT-Event", t.eventName)
	req.Header.Set("X-LQBOT-Delivery", t.deliveryID)
	// 自定义请求头（JSON 对象 {"K":"V"}），可覆盖默认头。
	if h := strings.TrimSpace(t.endpoint.Headers); h != "" {
		var custom map[string]string
		if json.Unmarshal([]byte(h), &custom) == nil {
			for k, v := range custom {
				if k != "" {
					req.Header.Set(k, v)
				}
			}
		}
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return 0, "", err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 8*1024))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return resp.StatusCode, string(data), fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return resp.StatusCode, string(data), nil
}

// markResult 更新端点最近投递状态：成功清零连续失败计数，失败累加。
func (s *Service) markResult(endpointID uint64, status string, at time.Time) {
	updates := map[string]any{"last_status": status, "last_sent_at": at}
	if status == StatusSuccess {
		updates["fail_count"] = 0
	} else {
		updates["fail_count"] = gorm.Expr("fail_count + 1")
	}
	if err := s.gormDB.Model(&model.WebhookEndpoint{}).Where("id = ?", endpointID).Updates(updates).Error; err != nil {
		s.log.Warn("更新出站 Webhook 端点状态失败", "id", endpointID, "err", err)
	}
}

// cleanupLoop 后台清理：投递日志只保留最近 7 天，每小时执行一次（启动时先执行一次）。
func (s *Service) cleanupLoop() {
	defer s.wg.Done()
	s.cleanupOnce()
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			s.cleanupOnce()
		case <-s.done:
			return
		}
	}
}

func (s *Service) cleanupOnce() {
	if err := s.gormDB.Where("created_at < ?", time.Now().AddDate(0, 0, -7)).Delete(&model.WebhookDelivery{}).Error; err != nil {
		s.log.Warn("清理过期出站 Webhook 投递日志失败", "err", err)
	}
}

// ---- 端点 CRUD ----

// ListEndpoints 返回全部端点（含停用）。
func (s *Service) ListEndpoints() ([]model.WebhookEndpoint, error) {
	var eps []model.WebhookEndpoint
	err := s.gormDB.Order("id ASC").Find(&eps).Error
	return eps, err
}

// GetEndpoint 按 id 查询端点。
func (s *Service) GetEndpoint(id uint64) (*model.WebhookEndpoint, error) {
	var ep model.WebhookEndpoint
	if err := s.gormDB.First(&ep, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrEndpointNotFound
		}
		return nil, err
	}
	return &ep, nil
}

// checkURL 出站 SSRF 校验：仅 http/https，拒绝内网/回环，命中域名白名单。
func (s *Service) checkURL(raw string) error {
	if _, err := egress.CheckURL(raw, s.allowLoopback); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidEndpoint, err)
	}
	return nil
}

// validate 校验并归一端点入参。
func (spec *Spec) validate() error {
	spec.Name = strings.TrimSpace(spec.Name)
	spec.URL = strings.TrimSpace(spec.URL)
	if spec.Name == "" {
		return fmt.Errorf("%w: 名称不能为空", ErrInvalidEndpoint)
	}
	if len(spec.Name) > 128 {
		return fmt.Errorf("%w: 名称过长", ErrInvalidEndpoint)
	}
	if !strings.HasPrefix(spec.URL, "http://") && !strings.HasPrefix(spec.URL, "https://") {
		return fmt.Errorf("%w: URL 必须以 http:// 或 https:// 开头", ErrInvalidEndpoint)
	}
	if len(spec.URL) > 512 {
		return fmt.Errorf("%w: URL 过长", ErrInvalidEndpoint)
	}
	if h := strings.TrimSpace(spec.Headers); h != "" {
		var obj map[string]string
		if err := json.Unmarshal([]byte(h), &obj); err != nil {
			return fmt.Errorf("%w: 请求头必须是 JSON 对象（{\"K\":\"V\"}）", ErrInvalidEndpoint)
		}
		spec.Headers = h
	} else {
		spec.Headers = ""
	}
	events := make([]string, 0, len(spec.Events))
	for _, e := range spec.Events {
		if e = strings.TrimSpace(e); e != "" {
			events = append(events, e)
		}
	}
	spec.Events = events
	return nil
}

// Create 创建端点。
func (s *Service) Create(spec Spec) (*model.WebhookEndpoint, error) {
	if err := spec.validate(); err != nil {
		return nil, err
	}
	if err := s.checkURL(spec.URL); err != nil {
		return nil, err
	}
	eventsJSON := ""
	if len(spec.Events) > 0 {
		data, err := json.Marshal(spec.Events)
		if err != nil {
			return nil, err
		}
		eventsJSON = string(data)
	}
	ep := &model.WebhookEndpoint{
		Name: spec.Name, URL: spec.URL, Secret: spec.Secret,
		Events: eventsJSON, BotID: spec.BotID, Headers: spec.Headers,
		Enabled: spec.Enabled, Remark: spec.Remark,
	}
	if err := s.gormDB.Create(ep).Error; err != nil {
		return nil, err
	}
	s.reload()
	return ep, nil
}

// Update 更新端点（整体覆盖可编辑字段）。
func (s *Service) Update(id uint64, spec Spec) (*model.WebhookEndpoint, error) {
	if err := spec.validate(); err != nil {
		return nil, err
	}
	if err := s.checkURL(spec.URL); err != nil {
		return nil, err
	}
	ep, err := s.GetEndpoint(id)
	if err != nil {
		return nil, err
	}
	eventsJSON := ""
	if len(spec.Events) > 0 {
		data, err := json.Marshal(spec.Events)
		if err != nil {
			return nil, err
		}
		eventsJSON = string(data)
	}
	updates := map[string]any{
		"name": spec.Name, "url": spec.URL, "secret": spec.Secret,
		"events": eventsJSON, "bot_id": spec.BotID, "headers": spec.Headers,
		"enabled": spec.Enabled, "remark": spec.Remark,
	}
	if err := s.gormDB.Model(ep).Updates(updates).Error; err != nil {
		return nil, err
	}
	s.reload()
	return ep, nil
}

// Delete 删除端点并清理其投递日志。
func (s *Service) Delete(id uint64) error {
	res := s.gormDB.Delete(&model.WebhookEndpoint{}, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrEndpointNotFound
	}
	if err := s.gormDB.Where("endpoint_id = ?", id).Delete(&model.WebhookDelivery{}).Error; err != nil {
		s.log.Warn("清理出站 Webhook 投递日志失败", "id", id, "err", err)
	}
	s.reload()
	return nil
}

// SetEnabled 启用/停用端点。
func (s *Service) SetEnabled(id uint64, enabled bool) error {
	res := s.gormDB.Model(&model.WebhookEndpoint{}).Where("id = ?", id).Update("enabled", enabled)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrEndpointNotFound
	}
	s.reload()
	return nil
}

// ---- 投递日志 ----

// ListDeliveries 返回端点的投递日志（按时间倒序，limit 限定条数）。
func (s *Service) ListDeliveries(endpointID uint64, limit int) ([]model.WebhookDelivery, int64, error) {
	if limit <= 0 || limit > 500 {
		limit = 50
	}
	var total int64
	if err := s.gormDB.Model(&model.WebhookDelivery{}).Where("endpoint_id = ?", endpointID).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var items []model.WebhookDelivery
	err := s.gormDB.Where("endpoint_id = ?", endpointID).Order("id DESC").Limit(limit).Find(&items).Error
	return items, total, err
}

// ClearDeliveries 清空端点的投递日志，返回删除条数。
func (s *Service) ClearDeliveries(endpointID uint64) (int64, error) {
	res := s.gormDB.Where("endpoint_id = ?", endpointID).Delete(&model.WebhookDelivery{})
	return res.RowsAffected, res.Error
}

// SendTest 向端点手动发送一条测试事件（同步执行，返回本次尝试结果）。
func (s *Service) SendTest(endpointID uint64) (*TestResult, error) {
	ep, err := s.GetEndpoint(endpointID)
	if err != nil {
		return nil, err
	}
	// 测试 payload 与正式投递同构，事件名固定为 test。
	id := newID()
	body, err := buildPayload(&event.Event{
		EventName:  testEventName,
		Kind:       "test",
		ReceivedAt: time.Now(),
		Raw:        map[string]any{"manual": true},
	}, s.botName(ep.BotID, nil), id)
	if err != nil {
		return nil, err
	}
	t := &deliveryTask{
		endpoint:   *ep,
		deliveryID: id,
		eventName:  testEventName,
		botID:      ep.BotID,
		body:       body,
	}
	rec := &model.WebhookDelivery{
		EndpointID: ep.ID, EventName: testEventName, BotID: ep.BotID,
		Payload: string(body), Status: StatusPending, Attempts: 1, CreatedAt: time.Now(),
	}
	if err := s.gormDB.Create(rec).Error; err != nil {
		s.log.Warn("写出站 Webhook 测试记录失败", "id", ep.ID, "err", err)
	}
	start := time.Now()
	code, respBody, perr := s.post(t)
	duration := time.Since(start).Milliseconds()
	status := StatusFailed
	if perr == nil {
		status = StatusSuccess
	}
	fails := map[string]any{
		"status": status, "response_code": code,
		"response_body": truncate(respBody, maxRespBody),
		"duration_ms":   duration,
	}
	if perr != nil {
		fails["error"] = truncate(perr.Error(), 512)
	}
	if rec.ID != 0 {
		_ = s.gormDB.Model(&model.WebhookDelivery{}).Where("id = ?", rec.ID).Updates(fails).Error
	}
	s.markResult(ep.ID, status, time.Now())
	res := &TestResult{OK: perr == nil, StatusCode: code, DurationMS: duration}
	if perr != nil {
		res.Error = perr.Error()
	}
	return res, nil
}

// Close 停止投递 worker 与后台清理（重复调用安全）。
func (s *Service) Close() {
	s.close.Do(func() { close(s.done) })
	s.wg.Wait()
}

// ---- 小工具 ----

// signBody 计算请求签名：sha256=hex(hmac_sha256(secret, body))。
func signBody(secret string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

// newID 生成随机投递 id（16 字节 hex）。
func newID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return strconv.FormatInt(time.Now().UnixNano(), 16)
	}
	return hex.EncodeToString(b)
}

// truncate 截断字符串至 max 字节内（响应体落库上限），回退到 UTF-8 字符边界避免截出半个字符。
func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	cut := s[:max]
	for len(cut) > 0 && !utf8.ValidString(cut) {
		cut = cut[:len(cut)-1]
	}
	return cut
}

// eventPayloadData 手动构造的事件 JSON（event.Event 结构体无 json tag，不能直接序列化）。
type eventPayloadData struct {
	Platform  string `json:"platform,omitempty"`
	EventID   string `json:"event_id,omitempty"`
	MsgID     string `json:"msg_id,omitempty"`
	EventName string `json:"event_name"`
	Op        int    `json:"op,omitempty"`
	Seq       int64  `json:"seq,omitempty"`
	Intent    int64  `json:"intent,omitempty"`
	Kind      string `json:"kind,omitempty"`
	Scene     string `json:"scene,omitempty"`
	GroupID   string `json:"group_id,omitempty"`
	GuildID   string `json:"guild_id,omitempty"`
	ChannelID string `json:"channel_id,omitempty"`
	UserID    string `json:"user_id,omitempty"`
	User      *event.UserBrief `json:"user,omitempty"`
	AtList    []string         `json:"at_list,omitempty"`
	IsAtMe    bool             `json:"is_at_me,omitempty"`
	Content   string           `json:"content,omitempty"`
	Segments  []event.Segment  `json:"segments,omitempty"`
	Replied   string           `json:"replied,omitempty"`
	Raw       map[string]any   `json:"raw,omitempty"`
	Blocked   bool             `json:"blocked,omitempty"`
	ButtonID    string `json:"button_id,omitempty"`
	ButtonValue string `json:"button_value,omitempty"`
}

// buildPayload 构造推送 JSON 请求体：
// {id, event, bot:{id,name}, created_at, data:事件 JSON}；
// id 为投递唯一 id（与 X-LQBOT-Delivery 头一致，重试时保持不变，便于接收端幂等）。
func buildPayload(ev *event.Event, botName, deliveryID string) ([]byte, error) {
	at := ev.ReceivedAt
	if at.IsZero() {
		at = time.Now()
	}
	data := eventPayloadData{
		Platform: ev.Platform, EventID: ev.EventID, MsgID: ev.MsgID,
		EventName: ev.EventName, Op: ev.Op, Seq: ev.Seq, Intent: ev.Intent,
		Kind: ev.Kind, Scene: ev.Scene,
		GroupID: ev.GroupID, GuildID: ev.GuildID, ChannelID: ev.ChannelID,
		UserID: ev.UserID, User: ev.User, AtList: ev.AtList, IsAtMe: ev.IsAtMe,
		Content: ev.Content, Segments: ev.Segments, Replied: ev.Replied, Raw: ev.Raw,
		Blocked: ev.Blocked,
		ButtonID: ev.ButtonID, ButtonValue: ev.ButtonValue,
	}
	payload := map[string]any{
		"id":         deliveryID,
		"event":      ev.EventName,
		"bot":        map[string]string{"id": ev.BotID, "name": botName},
		"created_at": at.UTC().Format(time.RFC3339),
		"data":       data,
	}
	return json.Marshal(payload)
}
