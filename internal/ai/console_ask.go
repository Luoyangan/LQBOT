package ai

import "strings"

// 交互工具：信息不足或需要用户决策时，直接向用户提问并给出选项。
const toolConsoleAsk = "ask_user"

func consoleAskTool() Tool {
	return Tool{Type: "function", Function: ToolSchema{
		Name: toolConsoleAsk,
		Description: "向用户提问并给出可点选的选项。仅当信息确实无法从系统查到、或需要用户在多个方案间做决定时使用；" +
			"能从后台查到的信息不要问。问题要具体，options 给 2-4 个互斥选项。调用后本轮结束，等待用户回答。",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"question": map[string]any{"type": "string", "description": "要问用户的问题"},
				"options": map[string]any{
					"type":        "array",
					"items":       map[string]any{"type": "string"},
					"description": "可选项，2-4 个，用户也可以自行输入",
				},
			},
			"required": []string{"question"},
		},
	}}
}

// parseConsoleQuestion 解析提问参数。
func parseConsoleQuestion(raw string) (*ConsoleQuestion, bool) {
	var in struct {
		Question string   `json:"question"`
		Options  []string `json:"options"`
	}
	if err := decodeArgs(raw, &in); err != nil {
		return nil, false
	}
	q := strings.TrimSpace(in.Question)
	if q == "" {
		return nil, false
	}
	out := &ConsoleQuestion{Question: q}
	for _, o := range in.Options {
		o = strings.TrimSpace(o)
		if o == "" {
			continue
		}
		out.Options = append(out.Options, o)
		if len(out.Options) >= 4 {
			break
		}
	}
	return out, true
}

// filterReadOnlyTools 只读模式：剔除所有写工具与通用写接口。
func filterReadOnlyTools(tools []Tool) []Tool {
	out := make([]Tool, 0, len(tools))
	for _, t := range tools {
		if isConsoleWrite(t.Function.Name) {
			continue
		}
		out = append(out, t)
	}
	return out
}
