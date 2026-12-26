package flow

import (
	"encoding/json"
	"strings"
	"time"

	"lqbot/internal/actions"
	"lqbot/internal/event"
	"lqbot/internal/vars"
)

// HandleEvent 消息拦截入口（挂在规则引擎之前的分发管道）：
// 若该 (BotID, UserID, Scene) 存在等待中的会话，则把回复内容按当前步骤规则推进
// （回答存入会话变量，下一步提示发出），并置 ev.Blocked = true 阻止规则引擎再处理；
// 无活跃会话时直接返回，不拦截。超时会话在此惰性结算（发超时提示、不拦截本条消息）。
func (s *Service) HandleEvent(ev *event.Event) {
	if ev == nil || ev.Kind != event.KindMessage || ev.Blocked {
		return
	}
	sess := s.activeSession(ev)
	if sess == nil {
		return
	}
	flowDef := s.flowFor(sess)
	if flowDef == nil {
		// 流程已被删除 / 停用（或进程重启后内联流程丢失）：静默终止会话，消息放行
		s.finishSession(sess, StatusCanceled, "")
		s.log.Info("流程已不存在，会话终止", "session", sess.ID, "flow", sess.FlowName)
		return
	}

	text := strings.TrimSpace(ev.Content)
	steps := flowDef.StepList()
	if sess.StepIndex < 0 || sess.StepIndex >= len(steps) {
		s.finishSession(sess, StatusCanceled, "")
		return
	}
	step := steps[sess.StepIndex]

	// 取消词：终止会话（可发取消确认文案），消息被消费
	if matchWords(text, flowDef.cancelWords()) {
		if s.finishSession(sess, StatusCanceled, text) {
			if reply := strings.TrimSpace(flowDef.CancelReply); reply != "" {
				s.sendText(reply, flowDef, nil, sess, nil, true)
			}
			s.log.Info("用户取消会话", "session", sess.ID, "flow", flowDef.Name, "user", sess.UserID)
		}
		ev.Blocked = true
		return
	}

	// 跳步词：跳过本步骤（不保存回答）直接进入下一步
	if matchWords(text, step.skipWords()) {
		s.log.Info("用户跳过步骤", "session", sess.ID, "step", sess.StepIndex+1)
	} else {
		varsMap := sess.VarMap()
		answer := text
		if len([]rune(answer)) > MaxAnswerLen {
			answer = string([]rune(answer)[:MaxAnswerLen])
		}
		varsMap[step.varNameOf(sess.StepIndex)] = answer
		varsMap["last"] = answer
		sess.Vars = marshalVars(varsMap)
		sess.LastMsg = answer
	}

	// 推进到下一步（含发送下一步消息）；本条回复消息被会话消费
	s.advance(sess, flowDef, ev, sess.StepIndex+1)
	ev.Blocked = true
}

// activeSession 查 (BotID, UserID, SceneKey) 上等待中的会话；已过期的会话在此惰性结算。
func (s *Service) activeSession(ev *event.Event) *Session {
	var sess Session
	err := s.db.Where("bot_id = ? AND user_id = ? AND scene = ? AND status = ?",
		ev.BotID, ev.UserID, ev.SceneKey(), StatusWaiting).Order("id DESC").First(&sess).Error
	if err != nil {
		return nil
	}
	if s.nowFn().After(sess.ExpireAt) {
		// 等待超时：结算会话（发超时提示），本条消息不拦截，交给规则引擎
		if s.finishSession(&sess, StatusExpired, "") {
			s.sendTimeoutReply(&sess)
			s.log.Info("会话等待超时（惰性）", "session", sess.ID, "flow", sess.FlowName, "user", sess.UserID)
		}
		return nil
	}
	return &sess
}

// advance 从 from 步开始走流程：逐步发送消息；遇到等待回复的步骤则挂起等待，走完则完成。
func (s *Service) advance(sess *Session, flowDef *FlowDef, ev *event.Event, from int) {
	steps := flowDef.StepList()
	for i := from; i < len(steps); i++ {
		step := steps[i]
		// 发送本步骤消息（文本按事件变量 + 会话变量展开）
		s.sendText(step.Text, flowDef, &step, sess, ev, false)

		if !step.WaitReply {
			continue // 通知性步骤：发完立即走下一步
		}
		// 等待回复：记录当前步骤与超时时刻
		now := s.nowFn()
		sess.StepIndex = i
		sess.Status = StatusWaiting
		sess.ExpireAt = now.Add(time.Duration(step.timeoutSec(flowDef.TimeoutSec)) * time.Second)
		sess.UpdatedAt = now
		if err := s.db.Model(&Session{}).Where("id = ?", sess.ID).Updates(map[string]any{
			"step_index": sess.StepIndex,
			"status":     sess.Status,
			"vars":       sess.Vars,
			"last_msg":   sess.LastMsg,
			"expire_at":  sess.ExpireAt,
			"updated_at": sess.UpdatedAt,
		}).Error; err != nil {
			s.log.Error("会话推进保存失败", "session", sess.ID, "err", err)
		}
		return
	}
	// 所有步骤走完：先保存最终会话变量，再置为完成
	now := s.nowFn()
	if err := s.db.Model(&Session{}).Where("id = ?", sess.ID).Updates(map[string]any{
		"vars":       sess.Vars,
		"last_msg":   sess.LastMsg,
		"updated_at": now,
	}).Error; err != nil {
		s.log.Error("会话完成保存失败", "session", sess.ID, "err", err)
	}
	s.finishSession(sess, StatusCompleted, "")
}

// finishSession 终止会话（CAS：仅 waiting 状态可迁移，防并发重复结算）。
// 返回是否由本次调用完成迁移。
func (s *Service) finishSession(sess *Session, status, lastMsg string) bool {
	now := s.nowFn()
	updates := map[string]any{
		"status":      status,
		"finished_at": now,
		"updated_at":  now,
	}
	if lastMsg != "" {
		updates["last_msg"] = lastMsg
	}
	res := s.db.Model(&Session{}).
		Where("id = ? AND status = ?", sess.ID, StatusWaiting).
		Updates(updates)
	if res.Error != nil {
		s.log.Error("会话状态迁移失败", "session", sess.ID, "status", status, "err", res.Error)
		return false
	}
	if res.RowsAffected == 0 {
		return false
	}
	sess.Status = status
	sess.FinishedAt = &now
	s.dropInlineFlow(sess.ID)
	return true
}

// finishSessionAny 终止任何状态的会话（用于清理旧会话创建新会话）。
// 与 finishSession 不同，这个方法不检查状态，直接更新，用于清理所有状态的旧会话。
func (s *Service) finishSessionAny(sess *Session, status, lastMsg string) bool {
	now := s.nowFn()
	updates := map[string]any{
		"status":      status,
		"finished_at": now,
		"updated_at":  now,
	}
	if lastMsg != "" {
		updates["last_msg"] = lastMsg
	}
	res := s.db.Model(&Session{}).
		Where("id = ?", sess.ID).
		Updates(updates)
	if res.Error != nil {
		s.log.Error("会话状态迁移失败", "session", sess.ID, "status", status, "err", res.Error)
		return false
	}
	sess.Status = status
	sess.FinishedAt = &now
	s.dropInlineFlow(sess.ID)
	return true
}

// sendTimeoutReply 结算超时后按当前步骤配置发送超时提示（无配置则不发）。
func (s *Service) sendTimeoutReply(sess *Session) {
	flowDef := s.flowFor(sess)
	if flowDef == nil {
		return
	}
	steps := flowDef.StepList()
	if sess.StepIndex < 0 || sess.StepIndex >= len(steps) {
		return
	}
	if reply := strings.TrimSpace(steps[sess.StepIndex].timeoutText(flowDef.TimeoutReply)); reply != "" {
		s.sendText(reply, flowDef, nil, sess, nil, true)
	}
}

// sendText 发送一条流程消息：tpl 按事件变量 + {session.xxx} 会话变量展开。
// ev 非空时按当前事件被动回复（带 MsgID，平台按被动消息计费）；
// ev 为空（超时清理等后台路径）按会话归属主动投递。step 决定是否按 Markdown 投递。
func (s *Service) sendText(tpl string, flowDef *FlowDef, step *Step, sess *Session, ev *event.Event, confirm bool) {
	if strings.TrimSpace(tpl) == "" {
		return
	}
	scope := s.varsE.BuildScope(ev, vars.Scope{"session": sess.VarMap()})
	text := s.varsE.ExpandScope(tpl, scope)
	if strings.TrimSpace(text) == "" {
		return
	}
	if s.sender == nil {
		s.log.Warn("会话流程 Sender 未注入，消息未发送", "session", sess.ID, "text", text)
		return
	}
	r := &actions.Reply{}
	if ev != nil {
		r.BotID = ev.BotID
		r.Scene, r.PeerID = peerOf(ev)
		if ev.Kind == event.KindMessage {
			r.MsgID = ev.MsgID // 被动回复
		}
	} else {
		r.BotID = sess.BotID
		r.Scene = sess.Scene
		r.PeerID = sess.PeerID
	}
	if step != nil && step.Markdown {
		r.Markdown = text
	} else {
		r.Text = text
	}
	if confirm {
		s.log.Debug("会话流程提示消息", "session", sess.ID, "text", text)
	}
	if err := s.sender.Send(r); err != nil {
		s.log.Error("会话流程消息发送失败", "session", sess.ID, "err", err)
	}
}

// marshalVars 会话变量序列化（失败回落空对象）。
func marshalVars(m map[string]any) string {
	data, err := json.Marshal(m)
	if err != nil {
		return "{}"
	}
	return string(data)
}

// sweepLoop 后台超时清理：周期扫描过期会话并结算（发超时提示）。
func (s *Service) sweepLoop() {
	ticker := time.NewTicker(sweepInterval)
	defer ticker.Stop()
	for {
		select {
		case <-s.stopCh:
			return
		case <-ticker.C:
			s.SweepExpired()
		}
	}
}

// SweepExpired 扫描并结算全部过期会话（后台协程与惰性检查共用；亦供测试直接调用）。
func (s *Service) SweepExpired() {
	var expired []Session
	if err := s.db.Where("status = ? AND expire_at <= ?", StatusWaiting, s.nowFn()).
		Limit(200).Find(&expired).Error; err != nil {
		s.log.Error("扫描过期会话失败", "err", err)
		return
	}
	for i := range expired {
		sess := &expired[i]
		if !s.finishSession(sess, StatusExpired, "") {
			continue
		}
		s.sendTimeoutReply(sess)
		s.log.Info("会话等待超时", "session", sess.ID, "flow", sess.FlowName, "user", sess.UserID)
	}
}
