package ai

import (
	"context"
	"fmt"
	"strings"
)

// consoleWebTools 后台助手的联网工具（仅在「联网能力」开关开启时注入）。
// 复用机器人侧的搜索 / 抓取接口与格式化逻辑，保持行为一致。
// 与 consoleTools 一致声明为 Service 方法，便于后续按账号/配置裁剪工具集。
func (s *Service) consoleWebTools() []Tool {
	return []Tool{
		{
			Type: "function",
			Function: ToolSchema{
				Name: toolWebSearch,
				Description: "联网搜索公开网页信息。用于：查询最新版本 / 官方文档 / 报错原因 / 社区经验，" +
					"以及你不确定或可能过时的事实。返回标题、链接与摘要，需要细节时再用 fetch_url 抓取正文。" +
					"回答时给出关键来源链接；不要编造搜索结果。",
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"query": map[string]any{
							"type":        "string",
							"description": "搜索关键词，可包含 site: 等搜索语法；查框架问题可加 LQBOT",
						},
						"limit": map[string]any{
							"type":        "integer",
							"description": "返回条数，1-8，默认 5",
						},
					},
					"required": []string{"query"},
				},
			},
		},
		{
			Type: "function",
			Function: ToolSchema{
				Name: toolFetchURL,
				Description: "抓取指定网页的完整正文（Markdown）。当搜索摘要不足、需要核对官方文档细节，" +
					"或管理员直接给出链接时调用。地址必须是 http/https；一次只抓一个页面，优先官方来源。",
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"url": map[string]any{
							"type":        "string",
							"description": "要抓取的网页地址（http/https）",
						},
					},
					"required": []string{"url"},
				},
			},
		},
	}
}

// runConsoleWebSearch 执行后台助手的联网搜索。
func (s *Service) runConsoleWebSearch(ctx context.Context, args string) string {
	var in struct {
		Query string `json:"query"`
		Limit int    `json:"limit"`
	}
	if err := decodeArgs(args, &in); err != nil {
		return "搜索失败：参数不是合法 JSON。"
	}
	query := strings.TrimSpace(in.Query)
	if query == "" {
		return "搜索失败：缺少 query 关键词。"
	}
	limit := in.Limit
	if limit <= 0 {
		limit = 5
	}
	if limit > 8 {
		limit = 8
	}
	results, err := s.Search(ctx, query, limit)
	if err != nil {
		return "搜索失败：" + err.Error() + "。可改用已知链接直接 fetch_url，或基于已有知识回答并说明未能联网核实。"
	}
	if len(results) == 0 {
		return "没有找到相关结果。可以换更具体的关键词，或直接抓取已知链接。"
	}
	return formatSearchResults(results)
}

// runConsoleWebFetch 执行后台助手的网页抓取。
func (s *Service) runConsoleWebFetch(ctx context.Context, args string) string {
	var in struct {
		URL string `json:"url"`
	}
	if err := decodeArgs(args, &in); err != nil {
		return "抓取失败：参数不是合法 JSON。"
	}
	rawURL := strings.TrimSpace(in.URL)
	if rawURL == "" {
		return "抓取失败：缺少 url。"
	}
	page, err := s.Fetch(ctx, rawURL)
	if err != nil {
		return fmt.Sprintf("抓取失败：%v。可以换一个来源链接，或直接用搜索摘要回答。", err)
	}
	return formatFetchResult(page)
}
