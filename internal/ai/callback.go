package ai

import (
	"strings"
	"sync"
	"time"

	"lqbot/internal/event"
)

// callbackTTL 回调幂等窗口：平台可能重试同一次点击，窗口内只处理一次，避免重复扣费。
const callbackTTL = 5 * time.Minute

// callbackSeen 已处理回调的幂等表（容量上限 2000，超出整体清空）。
var callbackSeen = struct {
	sync.Mutex
	items map[string]time.Time
}{items: make(map[string]time.Time)}

// firstCallback 标记回调是否首次出现；重复回调返回 false。
func firstCallback(key string) bool {
	if key == "" {
		return true
	}
	now := time.Now()
	callbackSeen.Lock()
	defer callbackSeen.Unlock()
	if exp, ok := callbackSeen.items[key]; ok && now.Before(exp) {
		return false
	}
	if len(callbackSeen.items) >= 2000 {
		callbackSeen.items = make(map[string]time.Time)
	}
	callbackSeen.items[key] = now.Add(callbackTTL)
	return true
}

// isAIButton 判断事件是否为 AI 负责的回调按钮（标识以 ai: 开头）。
func isAIButton(ev *event.Event) bool {
	if ev == nil {
		return false
	}
	if ev.Kind != event.KindButton && !(ev.Kind == event.KindInteraction && ev.InteractionType == 11) {
		return false
	}
	return strings.HasPrefix(strings.ToLower(strings.TrimSpace(ev.ButtonID)), aiButtonPrefix)
}

// handleButton 把按钮回调转成一次继续对话：合成简短提问后复用自动回复流程。
// 被动回复沿用 event_id，历史消息来自会话记录，因此无需额外存储按钮上下文。
func (s *Service) handleButton(ev *event.Event, st Settings, scene, peer, userID string) {
	buttonID := strings.TrimSpace(ev.ButtonID)
	key := ev.BotID + "|" + strings.TrimSpace(ev.EventID)
	if id := strings.TrimSpace(ev.InteractionID); id != "" {
		key = ev.BotID + "|" + id
	}
	if !firstCallback(key) {
		s.log.Info("忽略重复按钮回调", "bot", ev.BotID, "button", buttonID)
		return
	}
	limitKey := ev.BotID + "|" + userID
	if userID == "" {
		limitKey = ev.BotID + "|" + peer
	}
	if !s.limiter.allow(limitKey, st.RateLimitPerMin, time.Now()) {
		s.log.Info("AI 按钮回调超出限频", "bot", ev.BotID, "peer", peer)
		return
	}
	value := strings.TrimSpace(ev.ButtonValue)
	if value == "" {
		value = "无"
	}
	// 明确写出点击者：不同场景（群聊 / 单聊 / 频道）回调字段位置不同，
	// 且群按钮不一定是「上一位发言人」点的；不标注身份时模型会把点击者当成当前对话用户，回答时张冠李戴。
	clicker := strings.TrimSpace(userNickname(ev))
	clickerID := strings.TrimSpace(ev.UserID)
	sceneLabel := "群聊"
	switch scene {
	case event.SceneC2C:
		sceneLabel = "单聊"
	case event.SceneChannel, event.SceneGuild:
		sceneLabel = "频道"
	}
	var identity string
	if clickerID != "" {
		if clicker == "" {
			clicker = "未提供昵称"
		}
		identity = "点击者：" + clicker + "（ID:" + clickerID + "，场景：" + sceneLabel + "）"
	} else {
		identity = "点击者身份未知（平台本次回调未返回用户 ID，场景：" + sceneLabel + "）"
	}
	suffix := "。请以此点击者身份回应，不要把它当成历史里的其他成员；" +
		"结合上文继续，不要重复整段上文；如果需要继续互动，可以再给出 ai: 开头的回调按钮。）"
	if clickerID == "" {
		suffix = "。由于无法确认是谁点击，回复时不要把这个按钮归到历史中任何一位成员名下，也不要编造点击者身份；" +
			"可以正常回答按钮对应的内容或询问是哪位成员点击的；如果需要继续互动，可以再给出 ai: 开头的回调按钮。）"
	}
	query := "（" + identity + "点击了你上一条回复中的按钮「" + buttonID +
		"」，回调数据：" + value + suffix
	snap := snapshot{
		BotID: ev.BotID, Kind: ev.Kind, Scene: scene, PeerID: peer, UserID: clickerID,
		MsgID: ev.MsgID, MsgIdx: ev.MsgIdx, EventID: ev.EventID,
		Replied: strings.TrimSpace(ev.Replied), UserName: userNickname(ev), Role: eventUserRole(ev),
	}
	s.log.Info("AI 接管按钮回调", "bot", ev.BotID, "scene", scene, "peer", peer, "button", buttonID)
	go s.autoReply(snap, st, query, nil, "", "")
}
