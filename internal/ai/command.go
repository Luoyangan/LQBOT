package ai

import (
	"sort"
	"strings"
)

// ParseCommands 解析「指令=提示词模板」多行配置；空行与 # 开头的行忽略。
func ParseCommands(raw string) map[string]string {
	out := map[string]string{}
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(strings.TrimSuffix(line, "\r"))
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		idx := strings.IndexAny(line, "=＝")
		if idx <= 0 {
			continue
		}
		name := strings.TrimSpace(line[:idx])
		tpl := strings.TrimSpace(line[idx+1:])
		if name == "" || tpl == "" {
			continue
		}
		out[name] = tpl
	}
	return out
}

// formatCommands 把指令映射还原为多行配置（按键名排序，便于人工维护）。
func formatCommands(cmds map[string]string) string {
	if len(cmds) == 0 {
		return ""
	}
	names := make([]string, 0, len(cmds))
	for name := range cmds {
		names = append(names, name)
	}
	sort.Strings(names)
	lines := make([]string, 0, len(names))
	for _, name := range names {
		lines = append(lines, name+"="+cmds[name])
	}
	return strings.Join(lines, "\n")
}

// matchCommand 判定消息是否命中参数指令：前缀 + 指令名 + 参数。
// 命中时返回展开后的提问内容；未配置指令或未命中返回 false。
func matchCommand(st Settings, text string) (string, bool) {
	if len(st.Commands) == 0 {
		return "", false
	}
	prefix := strings.TrimSpace(st.CommandPrefix)
	if prefix == "" {
		prefix = "/"
	}
	if !strings.HasPrefix(text, prefix) {
		return "", false
	}
	rest := strings.TrimSpace(strings.TrimPrefix(text, prefix))
	if rest == "" {
		return "", false
	}
	name := rest
	args := ""
	if idx := strings.IndexAny(rest, " \t\n"); idx >= 0 {
		name = rest[:idx]
		args = strings.TrimSpace(rest[idx+1:])
	}
	tpl, ok := st.Commands[name]
	if !ok {
		return "", false
	}
	if strings.Contains(tpl, "{args}") {
		return strings.ReplaceAll(tpl, "{args}", args), true
	}
	if args == "" {
		return tpl, true
	}
	return tpl + "\n" + args, true
}
