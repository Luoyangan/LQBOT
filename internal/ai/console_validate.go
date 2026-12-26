package ai

import (
	"encoding/json"
	"fmt"
	"strings"
)

// normalizeToolCallArgs 在工具真正执行前统一处理参数：
//  1. 模型常把嵌套 JSON 的花括号数量写错，先尝试补齐 / 去掉多余的括号；
//  2. 兼容模型把参数包成 {"arguments":"{...}"} 的情况；
//  3. 工具必须存在，必填字段必须非空。
//
// 返回规范化后的 JSON 字符串，调用方应回写后再执行工具。
func normalizeToolCallArgs(tools []Tool, name, args string) (string, error) {
	var schema *ToolSchema
	for i := range tools {
		if tools[i].Function.Name == name {
			schema = &tools[i].Function
			break
		}
	}
	if schema == nil {
		return "", fmt.Errorf("工具 %s 不存在", name)
	}
	raw := normalizeJSONText(args)
	raw = unwrapNestedArguments(raw)

	var obj map[string]any
	if err := json.Unmarshal([]byte(raw), &obj); err != nil {
		return "", fmt.Errorf("参数不是完整的合法 JSON（可能被长度上限截断），请精简参数或分步提交")
	}
	params, _ := schema.Parameters.(map[string]any)
	var missing []string
	for _, key := range schemaRequired(params["required"]) {
		v, ok := obj[key]
		if !ok || isEmptyToolArg(v) {
			missing = append(missing, key)
		}
	}
	if len(missing) > 0 {
		return "", fmt.Errorf("缺少必填字段 %s", strings.Join(missing, "、"))
	}
	return raw, nil
}

// normalizeJSONText 尽量把模型输出的参数修成合法 JSON：
// 先补缺失的闭括号，再逐字符去掉尾部多余闭括号。
func normalizeJSONText(args string) string {
	s := strings.TrimSpace(args)
	if s == "" {
		return "{}"
	}
	if json.Valid([]byte(s)) {
		return s
	}
	if fixed := closeJSONBrackets(s); fixed != "" && json.Valid([]byte(fixed)) {
		return fixed
	}
	t := s
	for i := 0; i < 16 && t != ""; i++ {
		t = strings.TrimRight(t[:len(t)-1], " \t\r\n")
		if json.Valid([]byte(t)) {
			return t
		}
	}
	return s
}

// closeJSONBrackets 按未闭合的 { [ 依次补齐闭括号；字符串未闭合时先补引号。
func closeJSONBrackets(s string) string {
	stack := make([]byte, 0, 8)
	inStr, esc := false, false
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if inStr {
			if esc {
				esc = false
			} else if ch == '\\' {
				esc = true
			} else if ch == '"' {
				inStr = false
			}
			continue
		}
		switch ch {
		case '"':
			inStr = true
		case '{', '[':
			stack = append(stack, ch)
		case '}', ']':
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
		}
	}
	if len(stack) == 0 && !inStr {
		return ""
	}
	var b strings.Builder
	b.WriteString(s)
	if inStr {
		b.WriteByte('"')
	}
	for i := len(stack) - 1; i >= 0; i-- {
		if stack[i] == '{' {
			b.WriteByte('}')
		} else {
			b.WriteByte(']')
		}
	}
	return b.String()
}

// unwrapNestedArguments 兼容 {"arguments":"{...}"} 这种多包一层的参数。
func unwrapNestedArguments(raw string) string {
	var top map[string]any
	if json.Unmarshal([]byte(raw), &top) != nil || len(top) != 1 {
		return raw
	}
	inner, ok := top["arguments"].(string)
	if !ok {
		return raw
	}
	fixed := normalizeJSONText(inner)
	if json.Valid([]byte(fixed)) {
		return fixed
	}
	return raw
}

// schemaRequired 兼容 []string 与 []any 两种 required 写法。
func schemaRequired(v any) []string {
	switch list := v.(type) {
	case []string:
		return list
	case []any:
		out := make([]string, 0, len(list))
		for _, it := range list {
			if s, ok := it.(string); ok && strings.TrimSpace(s) != "" {
				out = append(out, s)
			}
		}
		return out
	}
	return nil
}

// isEmptyToolArg 判断必填参数是否为空（空字符串、nil、空数组/对象都算缺失）。
func isEmptyToolArg(v any) bool {
	switch val := v.(type) {
	case nil:
		return true
	case string:
		return strings.TrimSpace(val) == ""
	case []any:
		return len(val) == 0
	case map[string]any:
		return len(val) == 0
	}
	return false
}
