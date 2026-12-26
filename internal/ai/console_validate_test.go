package ai

import (
	"strings"
	"testing"
)

// TestValidateToolCallArgs 校验统一参数前置检查。
func TestValidateToolCallArgs(t *testing.T) {
	tools := []Tool{{Type: "function", Function: ToolSchema{
		Name: "demo_tool",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"id":   map[string]any{"type": "integer"},
				"name": map[string]any{"type": "string"},
			},
			"required": []string{"id", "name"},
		},
	}}}

	if _, err := normalizeToolCallArgs(tools, "missing_tool", `{}`); err == nil {
		t.Fatal("不存在的工具应被拒绝")
	}
	if _, err := normalizeToolCallArgs(tools, "demo_tool", `{"id":`); err == nil {
		t.Fatal("无法修复的 JSON 应被拒绝")
	}
	if _, err := normalizeToolCallArgs(tools, "demo_tool", `{"id":1}`); err == nil {
		t.Fatal("缺少必填字段应被拒绝")
	}
	if _, err := normalizeToolCallArgs(tools, "demo_tool", `{"id":1,"name":"  "}`); err == nil {
		t.Fatal("必填字符串为空应被拒绝")
	}
	if _, err := normalizeToolCallArgs(tools, "demo_tool", `{"id":1,"name":"签到"}`); err != nil {
		t.Fatalf("合法参数不应被拒绝: %v", err)
	}
	// 模型少写闭括号：应自动补齐并继续执行。
	fixed, err := normalizeToolCallArgs(tools, "demo_tool", `{"id":1,"name":"签到"`)
	if err != nil || !strings.Contains(fixed, "签到") {
		t.Fatalf("缺失闭括号应自动修复: %q %v", fixed, err)
	}
	// 多包一层 arguments：应解包。
	fixed, err = normalizeToolCallArgs(tools, "demo_tool", `{"arguments":"{\"id\":2,\"name\":\"修复\"}"}`)
	if err != nil || !strings.Contains(fixed, "修复") {
		t.Fatalf("嵌套 arguments 应解包: %q %v", fixed, err)
	}
	// 多写一个闭括号：应去掉多余部分。
	if _, err = normalizeToolCallArgs(tools, "demo_tool", `{"id":3,"name":"签到"}}`); err != nil {
		t.Fatalf("多余闭括号应自动修复: %v", err)
	}
}
