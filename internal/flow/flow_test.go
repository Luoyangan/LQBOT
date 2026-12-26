package flow

import (
	"log/slog"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"lqbot/internal/actions"
	"lqbot/internal/event"
	"lqbot/internal/storage"
	"lqbot/internal/vars"
)

// ---- 测试基建 ----

// recorder 捕获会话流程投递的消息。
type recorder struct {
	mu      sync.Mutex
	replies []*actions.Reply
}

func (r *recorder) Send(rep *actions.Reply) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.replies = append(r.replies, rep)
	return nil
}

func (r *recorder) count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.replies)
}

func (r *recorder) lastText() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.replies) == 0 {
		return ""
	}
	last := r.replies[len(r.replies)-1]
	if last.Text != "" {
		return last.Text
	}
	return last.Markdown
}

func (r *recorder) texts() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]string, 0, len(r.replies))
	for _, rep := range r.replies {
		if rep.Text != "" {
			out = append(out, rep.Text)
		} else {
			out = append(out, rep.Markdown)
		}
	}
	return out
}

// newStore 临时 SQLite 存储。
func newStore(t *testing.T) storage.SQLStore {
	t.Helper()
	ss, err := storage.NewSQL(storage.DriverSQLite, filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("打开 SQLite: %v", err)
	}
	t.Cleanup(func() { ss.Close() })
	return ss
}

// newService 测试服务（注入 Sender、停掉后台清理协程，超时用例走惰性 / 手动清理）。
func newService(t *testing.T) (*Service, *recorder) {
	t.Helper()
	svc, err := New(newStore(t), slog.Default())
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	svc.Close()
	rec := &recorder{}
	svc.SetSender(rec)
	return svc, rec
}

// mustFlow 创建启用流程。
func mustFlow(t *testing.T, svc *Service, steps []Step) *FlowDef {
	t.Helper()
	f, err := svc.CreateFlow(FlowInput{
		Name: "问卷", Enabled: true, TimeoutSec: 300,
		CancelReply: "已取消", TimeoutReply: "超时啦",
		Steps: steps,
	})
	if err != nil {
		t.Fatalf("CreateFlow: %v", err)
	}
	return f
}

// c2cEv 单聊消息事件。
func c2cEv(bot, user, content string) *event.Event {
	return &event.Event{
		BotID: bot, Bot: &event.BotBrief{ID: bot},
		EventName: "C2C_MESSAGE_CREATE", Kind: event.KindMessage, Scene: event.SceneC2C,
		UserID: user, Content: content, MsgID: "msg_" + content,
	}
}

// enterFlow 通过 wait_reply 动作进入会话（返回动作执行结果）。
func enterFlow(t *testing.T, svc *Service, params map[string]any, ev *event.Event) actions.Result {
	t.Helper()
	reg := actions.NewRegistry()
	svc.RegisterActions(reg)
	ctx := &actions.Context{
		Vars: vars.NewEngine(), Scope: vars.Scope{},
		EV:  ev, Log: slog.Default(), Reg: reg,
	}
	res, err := actions.Runner(reg, ctx, []actions.Spec{{Type: "wait_reply", Params: params}})
	if err != nil {
		t.Fatalf("wait_reply 执行失败: %v", err)
	}
	return res
}

// waitingSession 取唯一等待中的会话。
func waitingSession(t *testing.T, svc *Service) *Session {
	t.Helper()
	var sess Session
	if err := svc.db.Where("status = ?", StatusWaiting).First(&sess).Error; err != nil {
		t.Fatalf("无等待中的会话: %v", err)
	}
	return &sess
}

// sessionByID 按 id 取会话。
func sessionByID(t *testing.T, svc *Service, id uint64) *Session {
	t.Helper()
	var sess Session
	if err := svc.db.First(&sess, id).Error; err != nil {
		t.Fatalf("会话不存在: %v", err)
	}
	return &sess
}

// ---- 进入与推进 ----

func TestWaitReplyEnterAndAdvance(t *testing.T) {
	svc, rec := newService(t)
	mustFlow(t, svc, []Step{
		{Text: "问1：你的名字？", WaitReply: true},
		{Text: "收到，继续。", WaitReply: false}, // 通知性步骤：发完不停留
		{Text: "问2：{session.answer1} 的年龄？", WaitReply: true, VarName: "age"},
	})

	// 进入：wait_reply 创建会话并发送第一步
	ev := c2cEv("bot_1", "U1", "开始问卷")
	res := enterFlow(t, svc, map[string]any{"flow": "问卷"}, ev)
	if !res.Stop {
		t.Fatal("wait_reply 应返回 Stop 终止规则链")
	}
	if got := rec.count(); got != 1 || rec.lastText() != "问1：你的名字？" {
		t.Fatalf("进入后应只发第一步消息，got %v", rec.texts())
	}
	sess := waitingSession(t, svc)
	if sess.FlowName != "问卷" || sess.BotID != "bot_1" || sess.UserID != "U1" || sess.Scene != "c2c" {
		t.Fatalf("会话归属错误: %+v", sess)
	}

	// 回复第一条：存入变量 answer1，通知步骤与下一步消息一并发出
	svc.HandleEvent(c2cEv("bot_1", "U1", "张三"))
	sess = waitingSession(t, svc)
	if v, _ := sess.VarMap()["answer1"]; v != "张三" {
		t.Fatalf("answer1 = %v, want 张三", v)
	}
	if got := rec.lastText(); got != "问2：张三 的年龄？" {
		t.Fatalf("下一步消息未展开会话变量: %q", got)
	}
	if rec.count() != 3 {
		t.Fatalf("应累计发出 3 条消息（问1/通知/问2），got %d: %v", rec.count(), rec.texts())
	}
	if sess.StepIndex != 2 {
		t.Fatalf("应停在步骤 3（下标 2），got %d", sess.StepIndex)
	}

	// 回复第二条：走完流程
	svc.HandleEvent(c2cEv("bot_1", "U1", "28"))
	sess = sessionByID(t, svc, sess.ID)
	if sess.Status != StatusCompleted {
		t.Fatalf("流程应完成，got %s", sess.Status)
	}
	if v, _ := sess.VarMap()["age"]; v != "28" {
		t.Fatalf("age = %v, want 28", v)
	}

	// 完成后不再拦截
	ev2 := c2cEv("bot_1", "U1", "随便聊聊")
	svc.HandleEvent(ev2)
	if ev2.Blocked {
		t.Fatal("会话结束后不应再拦截消息")
	}
	if rec.count() != 3 {
		t.Fatalf("完成后不应再发消息，got %d", rec.count())
	}
}

// ---- Blocked 语义：等待中的会话消费消息（规则引擎对 Blocked 事件整体跳过）----

func TestSessionBlocksWhileWaiting(t *testing.T) {
	svc, _ := newService(t)
	mustFlow(t, svc, []Step{{Text: "问1", WaitReply: true}})
	enterFlow(t, svc, map[string]any{"flow": "问卷"}, c2cEv("bot_1", "U1", ""))

	ev := c2cEv("bot_1", "U1", "张三")
	svc.HandleEvent(ev)
	if !ev.Blocked {
		t.Fatal("等待中的会话应拦截（Blocked）该消息，阻止规则引擎处理")
	}
}

// ---- 取消 ----

func TestSessionCancelByUser(t *testing.T) {
	svc, rec := newService(t)
	mustFlow(t, svc, []Step{{Text: "问1", WaitReply: true}})
	enterFlow(t, svc, map[string]any{"flow": "问卷"}, c2cEv("bot_1", "U1", ""))
	sess := waitingSession(t, svc)

	// 取消词（默认「取消」）终止会话并发确认文案
	ev := c2cEv("bot_1", "U1", "取消")
	svc.HandleEvent(ev)
	if !ev.Blocked {
		t.Fatal("取消消息应被会话消费")
	}
	sess = sessionByID(t, svc, sess.ID)
	if sess.Status != StatusCanceled {
		t.Fatalf("状态应为 canceled，got %s", sess.Status)
	}
	if rec.lastText() != "已取消" {
		t.Fatalf("应发送取消确认文案，got %q", rec.lastText())
	}

	// 取消后消息放行
	ev2 := c2cEv("bot_1", "U1", "你好")
	svc.HandleEvent(ev2)
	if ev2.Blocked {
		t.Fatal("取消后不应再拦截")
	}
}

// ---- 超时：惰性结算 + 后台扫描 ----

func TestSessionTimeoutLazy(t *testing.T) {
	svc, rec := newService(t)
	f := mustFlow(t, svc, []Step{{Text: "问1", WaitReply: true}})
	// 覆盖流程默认超时为 1 秒便于测试
	f.TimeoutSec = 1
	if err := svc.db.Model(&FlowDef{}).Where("id = ?", f.ID).Update("timeout_sec", 1).Error; err != nil {
		t.Fatalf("更新超时: %v", err)
	}
	enterFlow(t, svc, map[string]any{"flow": f.Name}, c2cEv("bot_1", "U1", ""))
	sess := waitingSession(t, svc)

	// 时钟前进 2 小时：下一条消息触发惰性超时结算（不拦截、发超时提示）
	base := time.Now()
	svc.nowFn = func() time.Time { return base.Add(2 * time.Hour) }
	ev := c2cEv("bot_1", "U1", "我现在才回答")
	svc.HandleEvent(ev)
	if ev.Blocked {
		t.Fatal("超时后的消息不应被拦截")
	}
	sess = sessionByID(t, svc, sess.ID)
	if sess.Status != StatusExpired {
		t.Fatalf("状态应为 expired，got %s", sess.Status)
	}
	if rec.lastText() != "超时啦" {
		t.Fatalf("应发送超时提示，got %q", rec.lastText())
	}
}

func TestSessionTimeoutSweep(t *testing.T) {
	svc, rec := newService(t)
	f := mustFlow(t, svc, []Step{{Text: "问1", WaitReply: true}})
	if err := svc.db.Model(&FlowDef{}).Where("id = ?", f.ID).Update("timeout_sec", 1).Error; err != nil {
		t.Fatalf("更新超时: %v", err)
	}
	enterFlow(t, svc, map[string]any{"flow": f.Name}, c2cEv("bot_1", "U1", ""))
	sess := waitingSession(t, svc)

	base := time.Now()
	svc.nowFn = func() time.Time { return base.Add(2 * time.Hour) }
	svc.SweepExpired() // 后台清理协程同路径
	sess = sessionByID(t, svc, sess.ID)
	if sess.Status != StatusExpired {
		t.Fatalf("状态应为 expired，got %s", sess.Status)
	}
	if rec.lastText() != "超时啦" {
		t.Fatalf("扫描应发送超时提示，got %q", rec.lastText())
	}
	// 幂等：重复扫描不再重复结算 / 重复发送
	n := rec.count()
	svc.SweepExpired()
	if rec.count() != n {
		t.Fatal("重复扫描不应重复发送超时提示")
	}
}

// ---- 跨账号隔离 ----

func TestCrossBotIsolation(t *testing.T) {
	svc, rec := newService(t)
	mustFlow(t, svc, []Step{{Text: "问1", WaitReply: true}})
	enterFlow(t, svc, map[string]any{"flow": "问卷"}, c2cEv("bot_1", "U1", ""))
	sess := waitingSession(t, svc)

	// bot_2 上同用户的消息不属于 bot_1 的会话：不拦截、不推进、不回复
	ev := c2cEv("bot_2", "U1", "张三")
	svc.HandleEvent(ev)
	if ev.Blocked {
		t.Fatal("其他账号的消息不应被拦截（会话键含 bot_id）")
	}
	if rec.count() != 1 {
		t.Fatalf("跨账号消息不应触发流程回复，got %v", rec.texts())
	}
	sess = sessionByID(t, svc, sess.ID)
	if v, _ := sess.VarMap()["answer1"]; v == "张三" {
		t.Fatal("跨账号消息不应推进会话变量")
	}
	// 原账号仍正常推进
	ev2 := c2cEv("bot_1", "U1", "张三")
	svc.HandleEvent(ev2)
	if !ev2.Blocked {
		t.Fatal("本账号消息应被拦截推进")
	}
	sess = sessionByID(t, svc, sess.ID)
	if v, _ := sess.VarMap()["answer1"]; v != "张三" {
		t.Fatalf("answer1 = %v, want 张三", v)
	}
}

// ---- 跳步 ----

func TestSessionSkipStep(t *testing.T) {
	svc, rec := newService(t)
	mustFlow(t, svc, []Step{
		{Text: "问1（可跳过）", WaitReply: true, SkipWords: "跳过,skip"},
		{Text: "问2", WaitReply: true},
	})
	enterFlow(t, svc, map[string]any{"flow": "问卷"}, c2cEv("bot_1", "U1", ""))

	// 跳步词：不保存回答直接进入下一步
	svc.HandleEvent(c2cEv("bot_1", "U1", "跳过"))
	sess := waitingSession(t, svc)
	if sess.StepIndex != 1 {
		t.Fatalf("应推进到步骤 2（下标 1），got %d", sess.StepIndex)
	}
	if _, ok := sess.VarMap()["answer1"]; ok {
		t.Fatal("跳步不应保存回答变量")
	}
	if rec.lastText() != "问2" {
		t.Fatalf("应发出下一步消息，got %q", rec.lastText())
	}
	// 正常回答进入完成
	svc.HandleEvent(c2cEv("bot_1", "U1", "正常回答"))
	sess = sessionByID(t, svc, sess.ID)
	if sess.Status != StatusCompleted || sess.VarMap()["answer2"] != "正常回答" {
		t.Fatalf("跳步后应正常推进完成: %s %v", sess.Status, sess.VarMap())
	}
	if !strings.Contains(strings.Join(rec.texts(), "|"), "问2") {
		t.Fatal("消息序列缺少问2")
	}
}

// ---- 内联单步会话 ----

func TestInlineWaitReply(t *testing.T) {
	svc, rec := newService(t)
	enterFlow(t, svc, map[string]any{
		"prompt": "请输入昵称：", "var": "nick", "timeout_sec": 60, "timeout_text": "太久啦",
	}, c2cEv("bot_1", "U1", "绑定"))
	sess := waitingSession(t, svc)
	if rec.count() != 1 || rec.lastText() != "请输入昵称：" {
		t.Fatalf("内联应发送提示消息，got %v", rec.texts())
	}

	svc.HandleEvent(c2cEv("bot_1", "U1", "小明"))
	sess = sessionByID(t, svc, sess.ID)
	if sess.Status != StatusCompleted {
		t.Fatalf("单步会话回答后应完成，got %s", sess.Status)
	}
	if v, _ := sess.VarMap()["nick"]; v != "小明" {
		t.Fatalf("nick = %v, want 小明", v)
	}
}

// ---- 管理端：列表 / 取消 ----

func TestAdminListAndCancelSession(t *testing.T) {
	svc, _ := newService(t)
	mustFlow(t, svc, []Step{{Text: "问1", WaitReply: true}})
	enterFlow(t, svc, map[string]any{"flow": "问卷"}, c2cEv("bot_1", "U1", ""))
	sess := waitingSession(t, svc)

	flows, err := svc.ListFlows()
	if err != nil || len(flows) != 1 || flows[0].StepCount != 1 {
		t.Fatalf("ListFlows = %v, %v", flows, err)
	}
	items, total, err := svc.ListSessions(StatusWaiting, 10, 0)
	if err != nil || total != 1 || len(items) != 1 || items[0].Vars["answer1"] != nil {
		t.Fatalf("ListSessions = %v, %d, %v", items, total, err)
	}
	if err := svc.CancelSession(sess.ID); err != nil {
		t.Fatalf("CancelSession: %v", err)
	}
	sess = sessionByID(t, svc, sess.ID)
	if sess.Status != StatusCanceled {
		t.Fatalf("状态应为 canceled，got %s", sess.Status)
	}
	if err := svc.CancelSession(sess.ID); err == nil {
		t.Fatal("非等待中的会话不可重复取消")
	}
}

// ---- 流程校验 ----

func TestFlowValidation(t *testing.T) {
	svc, _ := newService(t)
	if _, err := svc.CreateFlow(FlowInput{Name: "", Enabled: true, Steps: []Step{{Text: "a"}}}); err == nil {
		t.Fatal("名称为空应报错")
	}
	if _, err := svc.CreateFlow(FlowInput{Name: "x", Enabled: true}); err == nil {
		t.Fatal("无步骤应报错")
	}
	if _, err := svc.CreateFlow(FlowInput{Name: "x", Enabled: true, Steps: []Step{{Text: "  "}}}); err == nil {
		t.Fatal("步骤文本为空应报错")
	}
	// 删除流程后其等待中的会话被静默取消
	f := mustFlow(t, svc, []Step{{Text: "问1", WaitReply: true}})
	enterFlow(t, svc, map[string]any{"flow": "问卷"}, c2cEv("bot_1", "U1", ""))
	if err := svc.DeleteFlow(f.ID); err != nil {
		t.Fatalf("DeleteFlow: %v", err)
	}
	if _, _, err := svc.ListSessions(StatusWaiting, 10, 0); err != nil {
		t.Fatalf("ListSessions: %v", err)
	}
	items, total, _ := svc.ListSessions("", 10, 0)
	if total != 1 || items[0].Status != StatusCanceled {
		t.Fatalf("删除流程后等待会话应被取消: %+v", items)
	}
}
