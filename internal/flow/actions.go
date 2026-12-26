package flow

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"lqbot/internal/actions"
	"lqbot/internal/event"
)

// waitReplyAction 规则动作 wait_reply：进入会话等待。
// 参数 flow 引用已定义流程（id 或名称）；flow 为空时可用 prompt 内联单步提示。
// 动作返回 Stop：规则链在 wait_reply 后终止本轮，等待由本包 HandleEvent 在后续消息上推进。
type waitReplyAction struct{ svc *Service }

// Name 动作名。
func (a *waitReplyAction) Name() string { return "wait_reply" }

// Schema 自描述字段（后台 SchemaForm 渲染）。
func (a *waitReplyAction) Schema() []actions.FieldSchema {
	return []actions.FieldSchema{
		{Name: "flow", Label: "引用流程", Type: "string",
			Placeholder: "流程 ID 或名称", Help: "「会话流程」中定义的流程；填写后内联参数忽略"},
		{Name: "prompt", Label: "内联提示", Type: "text",
			Placeholder: "请输入你的名字：", Help: "引用流程留空时使用：发送该提示并等待一条回复（单步会话）"},
		{Name: "var", Label: "回答变量名", Type: "string",
			Placeholder: "answer", Help: "内联会话的回答存入 {session.变量名}；默认 answer"},
		{Name: "timeout_sec", Label: "超时秒数", Type: "int", Default: 300,
			Help: "内联会话等待超时；0 用默认 300 秒"},
		{Name: "timeout_text", Label: "超时提示", Type: "text",
			Help: "内联会话超时后发送的提示；留空不提示"},
	}
}

// Run 执行：创建会话并发送第一步（或内联提示），返回 Stop 终止规则链。
func (a *waitReplyAction) Run(ctx *actions.Context, params map[string]any) (actions.Result, error) {
	if a.svc == nil || ctx == nil || ctx.EV == nil {
		return actions.Result{}, fmt.Errorf("actions: wait_reply 缺少运行上下文")
	}
	ev := ctx.EV
	// 引用流程优先；无引用时按内联参数构造单步流程
	flowRef := expandStr(ctx, params, "flow")
	var flowDef *FlowDef
	if strings.TrimSpace(flowRef) != "" {
		flowDef = a.svc.findFlow(flowRef)
		if flowDef == nil {
			return actions.Result{}, fmt.Errorf("actions: wait_reply 流程 %q 不存在或未启用", flowRef)
		}
	} else {
		prompt := expandStr(ctx, params, "prompt")
		if strings.TrimSpace(prompt) == "" {
			return actions.Result{}, fmt.Errorf("actions: wait_reply 需要指定流程（flow）或内联提示（prompt）")
		}
		timeoutSec := int(paramInt(params, "timeout_sec", DefaultTimeoutSec))
		timeoutText := expandStr(ctx, params, "timeout_text")
		flowDef = &FlowDef{
			Name:         "内联会话",
			TimeoutSec:   timeoutSec,
			TimeoutReply: timeoutText,
			Steps: marshalSteps([]Step{{
				Text:        prompt,
				WaitReply:   true,
				VarName:     strings.TrimSpace(expandStr(ctx, params, "var")),
				TimeoutSec:  timeoutSec,
				TimeoutText: timeoutText,
			}}),
		}
	}

	// 影子 / 静默：只留痕不发送、不建会话
	if ctx.Shadow || ctx.Silent != "" {
		ctx.Log.Info("动作留痕（未发送）", "shadow", ctx.Shadow, "silent", ctx.Silent,
			"kind", "wait_reply", "bot", ev.BotID, "flow", flowDef.Name)
		return actions.Result{Stop: true}, nil
	}

	// 同一会话键上已有会话：删除旧会话再进入新流程（不论等待、完成、过期还是取消状态）
	if old := a.svc.anySessionQuiet(ev); old != nil {
		if err := a.svc.db.Delete(old).Error; err != nil {
			a.svc.log.Error("删除旧会话失败", "session", old.ID, "err", err)
		}
	}

	scene, peer := peerOf(ev)
	sess := &Session{
		BotID:    ev.BotID,
		UserID:   ev.UserID,
		Scene:    scene,
		PeerID:   peer,
		GroupID:  ev.GroupID,
		FlowID:   flowDef.ID,
		FlowName: flowDef.Name,
		Status:   StatusWaiting,
		Vars:     "{}",
		// 占位过期时刻：advance 走到等待步骤时按步骤 / 流程配置覆盖
		ExpireAt: a.svc.nowFn().Add(time.Duration(DefaultTimeoutSec) * time.Second),
	}
	if err := a.svc.db.Create(sess).Error; err != nil {
		return actions.Result{}, fmt.Errorf("actions: wait_reply 创建会话失败: %w", err)
	}
	if flowDef.ID == 0 {
		a.svc.setInlineFlow(sess.ID, flowDef)
	}
	a.svc.advance(sess, flowDef, ev, 0)
	a.svc.log.Info("进入会话流程", "session", sess.ID, "flow", flowDef.Name,
		"bot", ev.BotID, "user", ev.UserID, "scene", scene)
	// 终止本轮规则链：等待中的消息由 flow.HandleEvent 在分发管道前置处理
	return actions.Result{Stop: true}, nil
}

// expandStr 取字符串参数并做变量展开。
func expandStr(ctx *actions.Context, params map[string]any, key string) string {
	v, ok := params[key]
	if !ok || v == nil {
		return ""
	}
	s, ok := v.(string)
	if !ok {
		s = fmt.Sprintf("%v", v)
	}
	if ctx.Vars == nil {
		return s
	}
	return ctx.Vars.ExpandScope(s, ctx.Scope)
}

// paramInt 取整数参数。
func paramInt(params map[string]any, key string, def int64) int64 {
	switch v := params[key].(type) {
	case float64:
		return int64(v)
	case int64:
		return v
	case int:
		return int64(v)
	case string:
		var n int64
		if _, err := fmt.Sscanf(strings.TrimSpace(v), "%d", &n); err == nil {
			return n
		}
	}
	return def
}

// marshalSteps 步骤列表序列化（失败回落空数组）。
func marshalSteps(steps []Step) string {
	data, err := json.Marshal(steps)
	if err != nil {
		return "[]"
	}
	return string(data)
}

// RegisterActions 把 wait_reply 动作注册进动作注册表（主程序装配时调用）。
func (s *Service) RegisterActions(reg *actions.Registry) {
	if reg == nil {
		return
	}
	reg.Register(&waitReplyAction{svc: s})
}

// activeSessionQuiet 查等待中的会话但不做超时结算（wait_reply 建新会话前清理旧会话用）。
func (s *Service) activeSessionQuiet(ev *event.Event) *Session {
	var sess Session
	err := s.db.Where("bot_id = ? AND user_id = ? AND scene = ? AND status = ?",
		ev.BotID, ev.UserID, ev.SceneKey(), StatusWaiting).Order("id DESC").First(&sess).Error
	if err != nil {
		return nil
	}
	return &sess
}

// anySessionQuiet 查任何状态的会话但不做超时结算（wait_reply 建新会话前清理所有状态的旧会话用）。
func (s *Service) anySessionQuiet(ev *event.Event) *Session {
	var sess Session
	err := s.db.Where("bot_id = ? AND user_id = ? AND scene = ?",
		ev.BotID, ev.UserID, ev.SceneKey()).Order("id DESC").First(&sess).Error
	if err != nil {
		return nil
	}
	return &sess
}
