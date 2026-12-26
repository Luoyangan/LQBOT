// Package script 双语言脚本沙箱（Lua + JavaScript）：
// 仅开放基础库（禁 os/io/debug/package/网络），强制执行超时中断；
// env 作为脚本可读写的全局表，执行完毕后回读作为结果；
// 宿主可通过 HostFunc 向脚本注入能力函数（如发送消息、调用动作）。
package script

import (
	"fmt"
	"time"
)

// 超时限制。
// DefaultTimeout 为调用方未指定超时时的默认值（需覆盖正常脚本解释开销，避免慢机器误判超时）。
const (
	DefaultTimeout = time.Second
	MaxTimeout     = 5 * time.Second
)

// HostFunc 宿主能力函数：脚本调用时参数已转换为 Go 原生类型
//（bool / float64 / string / []any / map[string]any）。
// 返回值为 Go 原生类型，执行框架会转换为脚本值；返回 error 时以脚本异常抛回，
// 可被 Lua 的 pcall / JS 的 try-catch 捕获。
type HostFunc func(args ...any) (any, error)

// Run 在沙箱中执行脚本：
//   - language：lua / js
//   - env：注入脚本的全局 env 表（脚本可读可写）
//
// 返回执行后的 env 快照；脚本执行错误（含语法错误与超时）返回 error。
func Run(language, code string, env map[string]any, timeout time.Duration) (map[string]any, error) {
	return RunWithHost(language, code, env, timeout, nil)
}

// RunWithHost 与 Run 相同，并额外向脚本注入宿主能力函数：
// Lua 中注册为全局函数，JS 中注册为全局函数；函数名由 host 的 key 决定。
func RunWithHost(language, code string, env map[string]any, timeout time.Duration, host map[string]HostFunc) (map[string]any, error) {
	if code == "" {
		return nil, fmt.Errorf("script: 脚本内容为空")
	}
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	if timeout > MaxTimeout {
		timeout = MaxTimeout
	}
	switch language {
	case "lua":
		return runLua(code, env, timeout, host)
	case "js":
		return runJS(code, env, timeout, host)
	default:
		return nil, fmt.Errorf("script: 未知语言 %q（支持 lua/js）", language)
	}
}

// ArgString 取宿主函数第 i 个参数并转为字符串（越界或 nil 返回空串）。
func ArgString(args []any, i int) string {
	if i < 0 || i >= len(args) || args[i] == nil {
		return ""
	}
	if s, ok := args[i].(string); ok {
		return s
	}
	return fmt.Sprintf("%v", args[i])
}

// ArgMap 取宿主函数第 i 个参数为字符串键 map（越界或非 map 时返回空 map）。
func ArgMap(args []any, i int) map[string]any {
	out := map[string]any{}
	if i < 0 || i >= len(args) {
		return out
	}
	if m, ok := args[i].(map[string]any); ok && m != nil {
		for k, v := range m {
			out[k] = v
		}
	}
	return out
}

// normalizeOut 保证返回非 nil map（脚本未改动 env 时返回输入快照）。
func normalizeOut(env map[string]any) map[string]any {
	out := make(map[string]any, len(env)+4)
	for k, v := range env {
		out[k] = v
	}
	return out
}
