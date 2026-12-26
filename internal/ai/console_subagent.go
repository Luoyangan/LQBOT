package ai

import (
	"context"
	"strings"
	"time"
)

// 子 Agent：把可独立完成、上下文较重的子任务交给隔离的循环执行，只回传结论，
// 避免中间过程污染主对话上下文。子 Agent 只允许只读工具，不能写库、不能再派生。
const (
	toolConsoleSpawn      = "spawn_task"
	consoleSubMaxCalls    = 10
	consoleSubTokenBudget = 30000
	consoleSubWallClock   = 90 * time.Second
	consoleSubResultMax   = 4000
)

// consoleSpawnTool 子 Agent 派发工具声明。
func consoleSpawnTool() Tool {
	return Tool{Type: "function", Function: ToolSchema{
		Name: toolConsoleSpawn,
		Description: "派发一个独立的子任务：子 Agent 使用自己的上下文完成查询与分析，只把结论回传给你。" +
			"适合需要大量检索、比对、逐条核对且中间结果不必保留的环节。子 Agent 不能执行写操作。" +
			"派发时把目标写清楚（对象、范围、要回答的问题），不要让它再问你问题。",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"goal":   map[string]any{"type": "string", "description": "子任务目标与要产出的结论"},
				"budget": map[string]any{"type": "integer", "description": "最多工具调用轮数，默认 6，上限 10"},
			},
			"required": []string{"goal"},
		},
	}}
}

// consoleSubTools 子 Agent 可用工具：只读集合，排除待办、写操作、产物与派生。
func (s *Service) consoleSubTools() []Tool {
	out := make([]Tool, 0, 16)
	for _, t := range s.consoleTools() {
		name := t.Function.Name
		if isConsoleWrite(name) || name == toolConsoleTodo || name == toolConsoleAsk ||
			name == toolConsoleSpawn || name == toolConsoleArtifact {
			continue
		}
		out = append(out, t)
	}
	return out
}

// runConsoleSubAgent 执行子任务循环，返回压缩后的结论。
func (s *Service) runConsoleSubAgent(ctx context.Context, parentSession, args string) string {
	var in struct {
		Goal   string `json:"goal"`
		Budget int    `json:"budget"`
	}
	if err := decodeArgs(args, &in); err != nil {
		return "子任务未启动：参数不是合法 JSON。"
	}
	goal := strings.TrimSpace(in.Goal)
	if goal == "" {
		return "子任务未启动：缺少 goal。"
	}
	st, err := s.ConsoleSettings()
	if err != nil || st.Model == "" {
		return "子任务未启动：模型未配置。"
	}
	maxCalls := in.Budget
	if maxCalls <= 0 {
		maxCalls = 6
	}
	if maxCalls > consoleSubMaxCalls {
		maxCalls = consoleSubMaxCalls
	}
	subCtx, cancel := context.WithTimeout(ctx, consoleSubWallClock)
	defer cancel()

	msgs := []Message{
		{Role: "system", Content: "你是后台助手的子 Agent，独立完成派发的子任务。要求：1) 只使用只读工具查询，" +
			"不要执行任何写入；2) 完成后用中文给出结论与依据，保留关键 id、名称与数字；3) 不复述查询过程，不超过 800 字。"},
		{Role: "user", Content: goal},
	}
	tools := s.consoleSubTools()
	total := 0
	for i := 0; i < maxCalls; i++ {
		consoleStripAnchors(msgs)
		res, cerr := s.Chat(subCtx, ChatRequest{
			Model: st.Model, Messages: msgs, Tools: tools,
			Temperature: 0.2, MaxTokens: 900, DisableThinking: true,
		})
		if cerr != nil {
			return "子任务失败：" + cerr.Error()
		}
		total += res.TotalTokens
		s.recordUsage(modelUsage(snapshot{BotID: "console", Scene: SourceConsole}, SourceConsole, st.Model, res, nil))
		if len(res.ToolCalls) == 0 {
			return "子任务结论：\n" + clip(strings.TrimSpace(res.Content), consoleSubResultMax)
		}
		msgs = append(msgs, Message{Role: "assistant", Content: res.Content, ToolCalls: res.ToolCalls})
		for _, call := range res.ToolCalls {
			out := s.runConsoleToolWithTimeout(subCtx, call, parentSession)
			msgs = append(msgs, Message{Role: "tool", ToolCallID: call.ID, Content: out})
		}
		// 进度锚点：让子 Agent 在有限轮次内始终记得原始目标与剩余轮数。
		if len(res.ToolCalls) > 0 {
			anchor := consoleProgressAnchor(goal, nil, i+1, maxCalls-i-1, false)
			for j := len(msgs) - 1; j >= 0; j-- {
				if msgs[j].Role != "tool" {
					continue
				}
				if text, ok := msgs[j].Content.(string); ok {
					msgs[j].Content = text + anchor
				}
				break
			}
		}
		if total >= consoleSubTokenBudget {
			break
		}
	}
	// 收尾：关闭工具，要求仅基于已有信息给结论。
	final, ferr := s.Chat(subCtx, ChatRequest{
		Model: st.Model, Messages: append(msgs, Message{
			Role: "user", Content: "请停止查询，基于以上信息直接给出子任务结论。",
		}),
		Temperature: 0.2, MaxTokens: 800, DisableThinking: true,
	})
	if ferr != nil {
		return "子任务已终止：达到轮次上限，且未能生成结论。"
	}
	s.recordUsage(modelUsage(snapshot{BotID: "console", Scene: SourceConsole}, SourceConsole, st.Model, final, nil))
	return "子任务结论：\n" + clip(strings.TrimSpace(final.Content), consoleSubResultMax)
}
