// Package profile 用户/群/成员/频道自动建档：
// 收到消息事件时 upsert 各档案（按账号隔离），累计消息数与最近活跃时间。
// 事件分发管道中挂在规则引擎之前，失败仅记录日志不阻断事件流。
package profile

import (
	"fmt"
	"log/slog"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"lqbot/internal/event"
	"lqbot/internal/model"
	"lqbot/internal/storage"
)

// Recorder 建档记录器。
type Recorder struct {
	store storage.SQLStore
	log   *slog.Logger
}

// New 创建记录器并注册模型（自动建表）。
func New(store storage.SQLStore, log *slog.Logger) (*Recorder, error) {
	if log == nil {
		log = slog.Default()
	}
	if err := store.Register(
		&model.User{}, &model.GroupProfile{}, &model.GroupMember{}, &model.Channel{},
	); err != nil {
		return nil, fmt.Errorf("profile: 注册模型失败: %w", err)
	}
	return &Recorder{store: store, log: log}, nil
}

// Upsert 从事件建档：消息事件建用户档案（群场景额外建群与群成员档案，频道场景建频道档案）；
// 通知事件用于维护频道删除等状态。
func (r *Recorder) Upsert(ev *event.Event) {
	if ev == nil || ev.BotID == "" {
		return
	}
	at := ev.ReceivedAt
	if at.IsZero() {
		at = time.Now()
	}
	switch ev.Kind {
	case event.KindMessage:
		if ev.UserID == "" {
			return
		}
		r.upsertUser(ev, at)
		switch ev.Scene {
		case event.SceneGroup:
			if ev.GroupID != "" {
				r.upsertGroup(ev, at)
				r.upsertMember(ev, at)
			}
		case event.SceneChannel:
			// 仅频道消息建立频道档案（SceneGuild 为频道私信，不建立频道档案）
			if ev.ChannelKey() != "" {
				r.upsertChannel(ev, at)
			}
		}
	case event.KindNotice:
		// 子频道删除：标记档案（保留历史消息计数）
		if ev.EventName == "CHANNEL_DELETE" {
			r.markChannelRemoved(ev, at)
		}
	}
}

// upsertUser 用户档案 upsert：首见建档，再见累计计数并刷新最近活跃。
func (r *Recorder) upsertUser(ev *event.Event, at time.Time) {
	name, avatar, role := userBrief(ev)
	// 频道场景记录来源 guild（普通频道消息为所在频道，频道私信为私信会话 guild），
	// 频道用户主动推送需要它向平台换取私信会话。
	var guildID string
	if ev.Scene == event.SceneChannel || ev.Scene == event.SceneGuild {
		guildID = ev.GuildID
	}
	u := model.User{
		BotID: ev.BotID, Scene: ev.SceneKey(), UserID: ev.UserID,
		GuildID: guildID,
		Name:    name, Avatar: avatar, Role: role,
		MsgCount: 1, FirstSeenAt: at, LastSeenAt: at,
	}
	assignments := map[string]any{
		"msg_count":    gorm.Expr("msg_count + 1"),
		"last_seen_at": at,
	}
	if u.Scene != "" {
		assignments["scene"] = u.Scene // 场景未知时不覆盖已有归属
	}
	if guildID != "" {
		assignments["guild_id"] = guildID
	}
	if name != "" {
		assignments["name"] = name // 昵称变化时跟随更新
	}
	if avatar != "" {
		assignments["avatar"] = avatar
	}
	if role != "" {
		assignments["role"] = role
	}
	err := r.store.GORM().Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "bot_id"}, {Name: "user_id"}},
		DoUpdates: clause.Assignments(assignments),
	}).Create(&u).Error
	if err != nil {
		r.log.Warn("用户建档失败", "bot", ev.BotID, "user", ev.UserID, "err", err)
	}
}

// upsertGroup 群档案 upsert（群名等由平台接口单独同步，此处只累计活跃）。
func (r *Recorder) upsertGroup(ev *event.Event, at time.Time) {
	g := model.GroupProfile{
		BotID: ev.BotID, GroupID: ev.GroupID,
		MsgCount: 1, FirstSeenAt: at, LastSeenAt: at,
	}
	err := r.store.GORM().Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "bot_id"}, {Name: "group_id"}},
		DoUpdates: clause.Assignments(map[string]any{
			"msg_count":    gorm.Expr("msg_count + 1"),
			"last_seen_at": at,
		}),
	}).Create(&g).Error
	if err != nil {
		r.log.Warn("群建档失败", "bot", ev.BotID, "group", ev.GroupID, "err", err)
	}
}

// upsertMember 群成员档案 upsert。
func (r *Recorder) upsertMember(ev *event.Event, at time.Time) {
	name, _, role := userBrief(ev)
	m := model.GroupMember{
		BotID: ev.BotID, GroupID: ev.GroupID, UserID: ev.UserID,
		Name: name, Role: role, MsgCount: 1, FirstSeenAt: at, LastSeenAt: at,
	}
	assignments := map[string]any{
		"msg_count":    gorm.Expr("msg_count + 1"),
		"last_seen_at": at,
	}
	if name != "" {
		assignments["name"] = name
	}
	if role != "" {
		assignments["role"] = role
	}
	err := r.store.GORM().Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "bot_id"}, {Name: "group_id"}, {Name: "user_id"}},
		DoUpdates: clause.Assignments(assignments),
	}).Create(&m).Error
	if err != nil {
		r.log.Warn("群成员建档失败", "bot", ev.BotID, "group", ev.GroupID, "user", ev.UserID, "err", err)
	}
}

// upsertChannel 频道档案 upsert。
func (r *Recorder) upsertChannel(ev *event.Event, at time.Time) {
	c := model.Channel{
		BotID: ev.BotID, ChannelID: ev.ChannelKey(), GuildID: ev.GuildID,
		MsgCount: 1, FirstSeenAt: at, LastSeenAt: at,
	}
	err := r.store.GORM().Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "bot_id"}, {Name: "channel_id"}},
		DoUpdates: clause.Assignments(map[string]any{
			"msg_count":    gorm.Expr("msg_count + 1"),
			"last_seen_at": at,
			"removed":      false,
		}),
	}).Create(&c).Error
	if err != nil {
		r.log.Warn("频道建档失败", "bot", ev.BotID, "channel", ev.ChannelKey(), "err", err)
	}
}

// markChannelRemoved 子频道删除事件：标记 removed（不新建档案）。
func (r *Recorder) markChannelRemoved(ev *event.Event, at time.Time) {
	key := ev.ChannelKey()
	if key == "" {
		return
	}
	err := r.store.GORM().Model(&model.Channel{}).
		Where("bot_id = ? AND channel_id = ?", ev.BotID, key).
		Updates(map[string]any{"removed": true, "last_seen_at": at}).Error
	if err != nil {
		r.log.Warn("标记频道删除失败", "bot", ev.BotID, "channel", key, "err", err)
	}
}

// Nickname 按档案补齐用户昵称：优先群成员档案，回落全局用户档案。
// 入群 / 退群等通知事件平台不提供昵称，用历史建档补上；查不到返回空串，
// 由模板的 {user.nickname|默认值} 回落默认值。
func (r *Recorder) Nickname(botID, groupID, userID string) string {
	if r == nil || botID == "" || userID == "" {
		return ""
	}
	if groupID != "" {
		var m model.GroupMember
		err := r.store.GORM().Select("name").
			Where("bot_id = ? AND group_id = ? AND user_id = ?", botID, groupID, userID).
			First(&m).Error
		if err == nil && m.Name != "" {
			return m.Name
		}
	}
	var u model.User
	if err := r.store.GORM().Select("name").
		Where("bot_id = ? AND user_id = ?", botID, userID).
		First(&u).Error; err == nil {
		return u.Name
	}
	return ""
}

// userBrief 从事件读取用户昵称/头像/角色。
func userBrief(ev *event.Event) (name, avatar, role string) {
	if ev.User == nil {
		return "", "", ""
	}
	return ev.User.Nickname, ev.User.Avatar, ev.User.Role
}
