package profile

import (
	"path/filepath"
	"testing"
	"time"

	"lqbot/internal/event"
	"lqbot/internal/model"
	"lqbot/internal/storage"
)

func newStore(t *testing.T) storage.SQLStore {
	t.Helper()
	dsn := filepath.Join(t.TempDir(), "test.db")
	ss, err := storage.NewSQL(storage.DriverSQLite, dsn)
	if err != nil {
		t.Fatalf("打开 SQLite: %v", err)
	}
	t.Cleanup(func() { ss.Close() })
	return ss
}

func msgEvent(botID, userID, groupID string) *event.Event {
	return &event.Event{
		BotID: botID, Bot: &event.BotBrief{ID: botID},
		Kind: event.KindMessage, Scene: event.SceneGroup,
		GroupID: groupID, UserID: userID,
		User:       &event.UserBrief{OpenID: userID, Nickname: "用户" + userID},
		Content:    "hello",
		ReceivedAt: time.Date(2026, 9, 14, 10, 0, 0, 0, time.Local),
	}
}

func TestUpsertCreatesAndAccumulates(t *testing.T) {
	ss := newStore(t)
	rec, err := New(ss, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	ev := msgEvent("bot_1", "U1", "G1")
	rec.Upsert(ev)
	rec.Upsert(ev) // 同一用户/群再来一条 → 计数 2

	var u model.User
	if err := ss.GORM().Where("bot_id = ? AND user_id = ?", "bot_1", "U1").First(&u).Error; err != nil {
		t.Fatalf("查询用户: %v", err)
	}
	if u.MsgCount != 2 {
		t.Fatalf("用户计数 = %d, want 2", u.MsgCount)
	}
	if u.Name != "用户U1" {
		t.Fatalf("昵称 = %q", u.Name)
	}
	if u.FirstSeenAt.IsZero() || u.LastSeenAt.IsZero() {
		t.Fatal("首见/最近时间不应为零值")
	}

	var g model.GroupProfile
	if err := ss.GORM().Where("bot_id = ? AND group_id = ?", "bot_1", "G1").First(&g).Error; err != nil {
		t.Fatalf("查询群: %v", err)
	}
	if g.MsgCount != 2 {
		t.Fatalf("群计数 = %d, want 2", g.MsgCount)
	}
}

func TestAccountIsolation(t *testing.T) {
	ss := newStore(t)
	rec, _ := New(ss, nil)

	rec.Upsert(msgEvent("bot_1", "U1", "G1"))
	rec.Upsert(msgEvent("bot_2", "U1", "G1")) // 同 openid 不同账号 → 独立档案

	var users []model.User
	ss.GORM().Where("user_id = ?", "U1").Find(&users)
	if len(users) != 2 {
		t.Fatalf("应有 2 条独立用户档案, got %d", len(users))
	}
	var groups []model.GroupProfile
	ss.GORM().Where("group_id = ?", "G1").Find(&groups)
	if len(groups) != 2 {
		t.Fatalf("应有 2 条独立群档案, got %d", len(groups))
	}
	// 各档案计数独立 = 1
	for _, u := range users {
		if u.MsgCount != 1 {
			t.Fatalf("bot %s 计数 = %d, want 1", u.BotID, u.MsgCount)
		}
	}
}

func TestC2cNoGroupProfile(t *testing.T) {
	ss := newStore(t)
	rec, _ := New(ss, nil)

	ev := msgEvent("bot_1", "U1", "")
	ev.Scene = event.SceneC2C
	rec.Upsert(ev)

	var cnt int64
	ss.GORM().Model(&model.GroupProfile{}).Count(&cnt)
	if cnt != 0 {
		t.Fatalf("c2c 不应建群档案, got %d", cnt)
	}
}

func TestUserSceneRecorded(t *testing.T) {
	ss := newStore(t)
	rec, _ := New(ss, nil)

	// 三类场景的平台 id 体系互不相同，建档时须记录来源场景。
	cases := []struct {
		scene  string
		userID string
		want   string
	}{
		{event.SceneC2C, "u_openid", event.SceneC2C},
		{event.SceneGroup, "m_openid", event.SceneGroup},
		{event.SceneChannel, "12345", event.SceneChannel},
		// MESSAGE_CREATE（频道全量消息）归一为 guild，建档须归并到 channel
		{event.SceneGuild, "67890", event.SceneChannel},
	}
	for _, c := range cases {
		ev := msgEvent("bot_1", c.userID, "")
		ev.Scene = c.scene
		rec.Upsert(ev)
	}

	for _, c := range cases {
		var u model.User
		if err := ss.GORM().Where("bot_id = ? AND user_id = ?", "bot_1", c.userID).First(&u).Error; err != nil {
			t.Fatalf("查询用户 %s: %v", c.userID, err)
		}
		if u.Scene != c.want {
			t.Fatalf("用户 %s 场景 = %q, want %q", c.userID, u.Scene, c.want)
		}
	}

	// 场景未知（空）时不应覆盖已有归属。
	ev := msgEvent("bot_1", "u_openid", "")
	ev.Scene = ""
	rec.Upsert(ev)
	var u model.User
	if err := ss.GORM().Where("bot_id = ? AND user_id = ?", "bot_1", "u_openid").First(&u).Error; err != nil {
		t.Fatalf("查询用户: %v", err)
	}
	if u.Scene != event.SceneC2C {
		t.Fatalf("空场景不应覆盖已有归属, got %q", u.Scene)
	}
}

func TestNonMessageIgnored(t *testing.T) {
	ss := newStore(t)
	rec, _ := New(ss, nil)

	ev := msgEvent("bot_1", "U1", "G1")
	ev.Kind = event.KindNotice
	rec.Upsert(ev)
	rec.Upsert(nil) // 不应 panic

	var cnt int64
	ss.GORM().Model(&model.User{}).Count(&cnt)
	if cnt != 0 {
		t.Fatalf("非消息事件不应建档, got %d", cnt)
	}
}
