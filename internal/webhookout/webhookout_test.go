// webhookout_test.go 出站 Webhook 服务单元测试：
// 覆盖事件名通配匹配（对齐规则引擎约定：模式形如 group_* / *_message_create，比对原始事件名、大小写不敏感）、
// 账号过滤、HMAC 签名头（httptest 假接收端验证）与失败重试的投递日志记录。
package webhookout

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"lqbot/internal/egress"
	"lqbot/internal/event"
	"lqbot/internal/model"
	"lqbot/internal/storage"
)

// newTestService 创建基于临时 SQLite 库的服务，
// 并把重试退避缩短为毫秒级，避免真实退避（1s/5s/...）拖慢用例。
func newTestService(t *testing.T) *Service {
	t.Helper()
	st, err := storage.NewSQL(storage.DriverSQLite, filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("打开 SQLite: %v", err)
	}
	t.Cleanup(func() { st.Close() })
	s, err := New(st, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatalf("创建 webhookout 服务: %v", err)
	}
	s.backoffs = []time.Duration{
		5 * time.Millisecond, 5 * time.Millisecond, 5 * time.Millisecond,
		5 * time.Millisecond, 5 * time.Millisecond,
	}
	// 测试接收端在 127.0.0.1：放行回环，并同步替换带重定向校验的客户端。
	s.allowLoopback = true
	s.client = egress.NewClient(10*time.Second, true)
	t.Cleanup(s.Close)
	return s
}

// waitFor 轮询等待条件成立，超时则用例失败。
func waitFor(t *testing.T, timeout time.Duration, cond func() bool, msg string) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal(msg)
}

// listDeliveries 查询端点全部投递记录（按 id 升序）。
func listDeliveries(t *testing.T, s *Service, endpointID uint64) []model.WebhookDelivery {
	t.Helper()
	var items []model.WebhookDelivery
	if err := s.gormDB.Where("endpoint_id = ?", endpointID).Order("id ASC").Find(&items).Error; err != nil {
		t.Fatalf("查询投递记录: %v", err)
	}
	return items
}

// TestMatchPattern 单个通配模式匹配（`*` 匹配任意字符序列，含空）。
func TestMatchPattern(t *testing.T) {
	cases := []struct {
		pattern string
		name    string
		want    bool
	}{
		{"*", "anything", true},
		{"*", "", true},
		{"group_*", "group_at_message_create", true},
		{"group_*", "c2c_message_create", false}, // 前缀不符
		{"group_*", "group", false},              // 尾部下划线缺失，裸 "group" 不命中
		{"*_message_create", "c2c_message_create", true},
		{"*_message_create", "c2c_msxage_create", false},
		{"a*b*c", "abc", true},  // 中段可为空
		{"a*b*c", "aXXbYYc", true},
		{"a*b*c", "ac", false},  // 缺中段
		{"a*b*c", "acb", false}, // 后缀不符
		{"GROUP_ADD", "GROUP_ADD", true}, // 无通配时精确匹配
		{"GROUP_ADD", "GROUP_DEL", false},
	}
	for _, c := range cases {
		if got := matchPattern(c.pattern, c.name); got != c.want {
			t.Errorf("matchPattern(%q, %q) = %v, want %v", c.pattern, c.name, got, c.want)
		}
	}
}

// TestMatchEvents 端点订阅匹配：空 = 全部、事件名大小写归一、多模式任一命中。
func TestMatchEvents(t *testing.T) {
	if !matchEvents(nil, "ANY_EVENT") {
		t.Error("patterns 为空应匹配全部事件")
	}
	if !matchEvents([]string{"group_*"}, "GROUP_AT_MESSAGE_CREATE") {
		t.Error("事件名应小写化后比对")
	}
	if matchEvents([]string{"group_*"}, "FRIEND_ADD") {
		t.Error("FRIEND_ADD 不应命中 group_*")
	}
	if !matchEvents([]string{"friend_add", "group_add_robot"}, "GROUP_ADD_ROBOT") {
		t.Error("多模式时任一命中即通过")
	}
	if matchEvents([]string{"*_message_create"}, "INTERACTION_CREATE") {
		t.Error("INTERACTION_CREATE 不应命中 *_message_create")
	}
}

// TestMatchBot 账号过滤：BotID 空 = 全部账号。
func TestMatchBot(t *testing.T) {
	if !matchBot(model.WebhookEndpoint{BotID: ""}, "bot1") {
		t.Error("BotID 为空应匹配全部账号")
	}
	if !matchBot(model.WebhookEndpoint{BotID: "bot1"}, "bot1") {
		t.Error("限定账号应精确匹配")
	}
	if matchBot(model.WebhookEndpoint{BotID: "bot1"}, "bot2") {
		t.Error("限定账号不应匹配其他账号")
	}
}

// TestParsePatterns 订阅事件名 JSON 解析：空/非法 = 全部，条目小写化并去空。
func TestParsePatterns(t *testing.T) {
	if got := parsePatterns(""); len(got) != 0 {
		t.Errorf("空串应返回空列表, got %v", got)
	}
	if got := parsePatterns("not-json"); len(got) != 0 {
		t.Errorf("非法 JSON 应视为全部事件（空列表）, got %v", got)
	}
	got := parsePatterns(`["GROUP_*", "  friend_add  ", ""]`)
	if len(got) != 2 || got[0] != "group_*" || got[1] != "friend_add" {
		t.Errorf("parsePatterns = %v, want [group_* friend_add]", got)
	}
}

// TestSendTestSignatureHeaders 用 httptest 假接收端验证 HMAC 签名与各请求头。
func TestSendTestSignatureHeaders(t *testing.T) {
	var mu sync.Mutex
	var gotHeader http.Header
	var gotBody []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		mu.Lock()
		gotHeader = r.Header.Clone()
		gotBody = body
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()

	s := newTestService(t)
	ep, err := s.Create(Spec{
		Name: "签名端点", URL: srv.URL, Secret: "top-secret",
		Events: []string{"*"}, Enabled: true,
	})
	if err != nil {
		t.Fatalf("创建端点: %v", err)
	}
	res, err := s.SendTest(ep.ID)
	if err != nil {
		t.Fatalf("SendTest: %v", err)
	}
	if !res.OK || res.StatusCode != http.StatusOK {
		t.Fatalf("SendTest 结果 = %+v, want OK 且 %d", res, http.StatusOK)
	}

	mu.Lock()
	header, body := gotHeader, gotBody
	mu.Unlock()

	// 签名 = sha256=hex(hmac_sha256(secret, body))
	mac := hmac.New(sha256.New, []byte("top-secret"))
	mac.Write(body)
	wantSig := "sha256=" + hex.EncodeToString(mac.Sum(nil))
	if got := header.Get("X-LQBOT-Signature"); got != wantSig {
		t.Errorf("签名头 = %q, want %q", got, wantSig)
	}
	if got := header.Get("X-LQBOT-Event"); got != testEventName {
		t.Errorf("事件头 = %q, want %q", got, testEventName)
	}
	deliveryID := header.Get("X-LQBOT-Delivery")
	if deliveryID == "" {
		t.Fatal("缺少 X-LQBOT-Delivery 头")
	}
	if header.Get("X-LQBOT-Timestamp") == "" {
		t.Error("缺少 X-LQBOT-Timestamp 头")
	}
	if got := header.Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", got)
	}

	// payload 结构：{id, event, bot:{id,name}, created_at, data}
	var payload struct {
		ID        string            `json:"id"`
		Event     string            `json:"event"`
		Bot       map[string]string `json:"bot"`
		CreatedAt string            `json:"created_at"`
		Data      struct {
			EventName string         `json:"event_name"`
			Raw       map[string]any `json:"raw"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		t.Fatalf("解析 payload: %v", err)
	}
	if payload.ID != deliveryID {
		t.Errorf("payload.id = %q 与 X-LQBOT-Delivery = %q 应一致", payload.ID, deliveryID)
	}
	if payload.Event != testEventName || payload.Data.EventName != testEventName {
		t.Errorf("payload 事件名 = %q / %q, want %q", payload.Event, payload.Data.EventName, testEventName)
	}
	if payload.CreatedAt == "" {
		t.Error("payload.created_at 为空")
	}
	if payload.Bot == nil {
		t.Error("payload.bot 缺失")
	}

	// 手动测试也落一条成功投递记录
	recs := listDeliveries(t, s, ep.ID)
	if len(recs) != 1 {
		t.Fatalf("投递记录数 = %d, want 1", len(recs))
	}
	if recs[0].Status != StatusSuccess || recs[0].Attempts != 1 || recs[0].EventName != testEventName {
		t.Errorf("投递记录 = status=%s attempts=%d event=%s, want success/1/%s",
			recs[0].Status, recs[0].Attempts, recs[0].EventName, testEventName)
	}
}

// TestDeliverRetryAndRecords 失败重试：首次 500、重试 200，
// 每次尝试各落一条记录，两次尝试共享同一投递 id，端点最近状态为成功。
func TestDeliverRetryAndRecords(t *testing.T) {
	var mu sync.Mutex
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		calls++
		n := calls
		mu.Unlock()
		if n == 1 { // 首次投递失败
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte("boom"))
			return
		}
		w.WriteHeader(http.StatusOK) // 重试成功
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()

	s := newTestService(t)
	ep, err := s.Create(Spec{
		Name: "重试端点", URL: srv.URL, Secret: "s3cret",
		Events: []string{"group_*"}, Enabled: true,
	})
	if err != nil {
		t.Fatalf("创建端点: %v", err)
	}
	s.HandleEvent(&event.Event{
		BotID:      "bot1",
		EventName:  "GROUP_ADD_ROBOT",
		Kind:       event.KindNotice,
		ReceivedAt: time.Now(),
		Raw:        map[string]any{"op": "add"},
	})

	// 等待第二次尝试成功且记录落为 success（此时首次记录必然已更新为 failed）
	waitFor(t, 5*time.Second, func() bool {
		recs := listDeliveries(t, s, ep.ID)
		return len(recs) == 2 && recs[1].Status == StatusSuccess
	}, "等待重试投递完成超时")

	recs := listDeliveries(t, s, ep.ID)
	if recs[0].Status != StatusFailed || recs[0].Attempts != 1 ||
		recs[0].ResponseCode != 500 || recs[0].Error == "" {
		t.Errorf("首次尝试记录不符: status=%s attempts=%d code=%d err=%q",
			recs[0].Status, recs[0].Attempts, recs[0].ResponseCode, recs[0].Error)
	}
	if recs[1].Status != StatusSuccess || recs[1].Attempts != 2 || recs[1].ResponseCode != 200 {
		t.Errorf("重试记录不符: status=%s attempts=%d code=%d",
			recs[1].Status, recs[1].Attempts, recs[1].ResponseCode)
	}

	// 两次尝试共享同一投递 id（重试不变，便于接收端幂等）
	var p1, p2 struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal([]byte(recs[0].Payload), &p1); err != nil {
		t.Fatalf("解析首次 payload: %v", err)
	}
	if err := json.Unmarshal([]byte(recs[1].Payload), &p2); err != nil {
		t.Fatalf("解析重试 payload: %v", err)
	}
	if p1.ID == "" || p1.ID != p2.ID {
		t.Errorf("两次尝试的投递 id 应一致: %q vs %q", p1.ID, p2.ID)
	}

	// 端点最近状态：最终成功，连续失败计数清零
	var latest model.WebhookEndpoint
	if err := s.gormDB.First(&latest, ep.ID).Error; err != nil {
		t.Fatalf("查询端点: %v", err)
	}
	if latest.LastStatus != StatusSuccess || latest.FailCount != 0 || latest.LastSentAt == nil {
		t.Errorf("端点最近状态不符: status=%s fail_count=%d last_sent_at=%v",
			latest.LastStatus, latest.FailCount, latest.LastSentAt)
	}
}

// TestHandleEventFiltering 事件分发过滤：事件名通配 + 账号限定 + 停用端点，
// 并校验 payload 的 bot.name 来自 SetBotBrief 注入器。
func TestHandleEventFiltering(t *testing.T) {
	var mu sync.Mutex
	bodies := []string{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		mu.Lock()
		bodies = append(bodies, string(body))
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	s := newTestService(t)
	// 注入账号名查询：bot1 → 测试账号
	s.SetBotBrief(func(botID string) (string, bool) {
		if botID == "bot1" {
			return "测试账号", true
		}
		return "", false
	})
	ep, err := s.Create(Spec{
		Name: "过滤端点", URL: srv.URL, Secret: "k",
		Events: []string{"*_message_create"}, BotID: "bot1", Enabled: true,
	})
	if err != nil {
		t.Fatalf("创建端点: %v", err)
	}

	// 事件名不匹配 → 不投递
	s.HandleEvent(&event.Event{
		BotID: "bot1", EventName: "FRIEND_ADD", Kind: event.KindNotice, ReceivedAt: time.Now(),
	})
	// 账号不匹配 → 不投递
	s.HandleEvent(&event.Event{
		BotID: "bot2", EventName: "AT_MESSAGE_CREATE", Kind: event.KindMessage, ReceivedAt: time.Now(),
	})
	// 均匹配 → 投递
	s.HandleEvent(&event.Event{
		BotID: "bot1", EventName: "AT_MESSAGE_CREATE", Kind: event.KindMessage,
		Content: "hi", ReceivedAt: time.Now(),
	})

	waitFor(t, 5*time.Second, func() bool {
		mu.Lock()
		defer mu.Unlock()
		return len(bodies) == 1
	}, "等待匹配事件投递超时")

	// 再观察一小段时间，确认不匹配事件始终未被投递
	time.Sleep(150 * time.Millisecond)
	mu.Lock()
	n, raw := len(bodies), bodies[0]
	mu.Unlock()
	if n != 1 {
		t.Fatalf("应只投递 1 次, 实际 %d 次", n)
	}

	// payload 校验：bot.name 来自注入器，data.content 为事件内容
	var payload struct {
		Bot map[string]string `json:"bot"`
		Data struct {
			EventName string `json:"event_name"`
			Content   string `json:"content"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(raw), &payload); err != nil {
		t.Fatalf("解析 payload: %v", err)
	}
	if payload.Bot["name"] != "测试账号" {
		t.Errorf("payload.bot.name = %q, want %q", payload.Bot["name"], "测试账号")
	}
	if payload.Data.EventName != "AT_MESSAGE_CREATE" || payload.Data.Content != "hi" {
		t.Errorf("payload.data 不符: event=%q content=%q", payload.Data.EventName, payload.Data.Content)
	}

	// 停用端点后不再投递
	if err := s.SetEnabled(ep.ID, false); err != nil {
		t.Fatalf("停用端点: %v", err)
	}
	s.HandleEvent(&event.Event{
		BotID: "bot1", EventName: "AT_MESSAGE_CREATE", Kind: event.KindMessage, ReceivedAt: time.Now(),
	})
	time.Sleep(150 * time.Millisecond)
	mu.Lock()
	n = len(bodies)
	mu.Unlock()
	if n != 1 {
		t.Errorf("停用后不应再投递, 实际 %d 次", n)
	}
}
