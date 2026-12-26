package ai

import (
	"context"
	"strings"
	"sync"
	"time"

	"lqbot/internal/config"
	"lqbot/internal/model"
)

// Hooks 生命周期：在工具执行前后与异常、停止时触发，用于审计、脱敏和限流扩展。
// 内置审计钩子由配置 console_hooks_audit 控制；外部可注册处理器做定制逻辑。
const (
	consoleHookBeforeTool = "before_tool"
	consoleHookAfterTool  = "after_tool"
	consoleHookOnError    = "on_error"
	consoleHookOnStop     = "on_stop"
)

// ConsoleHookEvent 一次钩子事件。
type ConsoleHookEvent struct {
	Name      string
	SessionID string
	Tool      string
	Args      string
	Result    string
	Err       string
	At        time.Time
}

// ConsoleHook 钩子处理器。
type ConsoleHook func(ctx context.Context, ev ConsoleHookEvent)

var (
	consoleHookMu sync.RWMutex
	consoleHooks  []ConsoleHook
)

// AddConsoleHook 注册一个生命周期钩子（进程内扩展点）。
func (s *Service) AddConsoleHook(h ConsoleHook) {
	if h == nil {
		return
	}
	consoleHookMu.Lock()
	consoleHooks = append(consoleHooks, h)
	consoleHookMu.Unlock()
}

// emitConsoleHook 触发钩子，并执行内置审计（开启时）。
func (s *Service) emitConsoleHook(ctx context.Context, name string, ev ConsoleHookEvent) {
	ev.Name, ev.At = name, time.Now()
	consoleHookMu.RLock()
	hooks := append([]ConsoleHook(nil), consoleHooks...)
	consoleHookMu.RUnlock()
	for _, h := range hooks {
		h(ctx, ev)
	}
	// 内置审计：记录工具参数与结果摘要，便于追溯。
	if s.cfg == nil || s.store == nil || !s.cfg.GetBoolDef(config.GroupAI, config.KeyAIConsoleHooksAudit, false) {
		return
	}
	detail := ev.Args
	if ev.Result != "" {
		detail = ev.Args + " => " + clip(ev.Result, 200)
	}
	if ev.Err != "" {
		detail = ev.Args + " !! " + ev.Err
	}
	_ = s.store.GORM().Create(&model.AuditLog{
		Group:     consoleWriteAuditGrp,
		Key:       strings.TrimSpace(ev.Tool),
		Action:    "hook_" + name,
		NewValue:  clip(detail, 600),
		Source:    SourceConsole,
		CreatedAt: time.Now(),
	}).Error
}
