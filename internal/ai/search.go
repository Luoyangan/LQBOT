package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"lqbot/internal/egress"
)

const (
	searchTimeout = 30 * time.Second
	fetchTimeout  = 60 * time.Second
)

// SearchResult 单条网页搜索结果。
type SearchResult struct {
	Title     string  `json:"title"`
	URL       string  `json:"url"`
	Snippet   string  `json:"snippet"`
	Summary   string  `json:"summary"`
	SiteName  string  `json:"site_name"`
	Date      string  `json:"date"`
	Authority int     `json:"authority"`
	Score     float64 `json:"rerank_score"`
}

// Search 调用 DeepSeek 网页搜索接口（/v1/tools/search），按成功请求计费。
func (s *Service) Search(ctx context.Context, query string, count int) ([]SearchResult, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, fmt.Errorf("ai: 搜索关键词为空")
	}
	if count <= 0 {
		count = 5
	}
	if count > 50 {
		count = 50
	}
	st, err := s.Settings()
	if err != nil {
		return nil, err
	}
	endpoint, err := apiEndpoint(st.BaseURL, "/v1/tools/search")
	if err != nil {
		return nil, err
	}
	if _, err := egress.CheckURL(endpoint, s.allowLoopback); err != nil {
		return nil, fmt.Errorf("ai: %w", err)
	}
	payload, err := json.Marshal(map[string]any{"query": query, "count": count, "need_content": false})
	if err != nil {
		return nil, fmt.Errorf("ai: 序列化搜索请求失败: %w", err)
	}
	if err := egress.Acquire(ctx); err != nil {
		return nil, fmt.Errorf("ai: 等待出站并发名额失败: %w", err)
	}
	defer egress.Release()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("ai: 构造搜索请求失败: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	if st.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+st.APIKey)
	}
	resp, err := s.client(searchTimeout).Do(req)
	if err != nil {
		return nil, fmt.Errorf("ai: 搜索请求失败: %w", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, fmt.Errorf("ai: 读取搜索响应失败: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		msg := strings.TrimSpace(string(raw))
		if len(msg) > 200 {
			msg = msg[:200]
		}
		return nil, fmt.Errorf("ai: 搜索接口返回 %d: %s", resp.StatusCode, msg)
	}
	var out struct {
		Results []SearchResult `json:"results"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("ai: 解析搜索响应失败: %w", err)
	}
	return out.Results, nil
}

// FetchResult 网页抓取结果。
type FetchResult struct {
	Title   string `json:"title"`
	Content string `json:"content"`
}

// Fetch 调用 DeepSeek 网页抓取接口（/v1/tools/fetch），返回页面标题与 Markdown 正文，按成功请求计费。
func (s *Service) Fetch(ctx context.Context, rawURL string) (*FetchResult, error) {
	target, err := normalizeFetchURL(rawURL)
	if err != nil {
		return nil, err
	}
	st, err := s.Settings()
	if err != nil {
		return nil, err
	}
	endpoint, err := apiEndpoint(st.BaseURL, "/v1/tools/fetch")
	if err != nil {
		return nil, err
	}
	if _, err := egress.CheckURL(endpoint, s.allowLoopback); err != nil {
		return nil, fmt.Errorf("ai: %w", err)
	}
	payload, err := json.Marshal(map[string]any{"url": target})
	if err != nil {
		return nil, fmt.Errorf("ai: 序列化抓取请求失败: %w", err)
	}
	if err := egress.Acquire(ctx); err != nil {
		return nil, fmt.Errorf("ai: 等待出站并发名额失败: %w", err)
	}
	defer egress.Release()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("ai: 构造抓取请求失败: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	if st.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+st.APIKey)
	}
	resp, err := s.client(fetchTimeout).Do(req)
	if err != nil {
		return nil, fmt.Errorf("ai: 抓取请求失败: %w", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, fmt.Errorf("ai: 读取抓取响应失败: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		msg := strings.TrimSpace(string(raw))
		if len(msg) > 200 {
			msg = msg[:200]
		}
		return nil, fmt.Errorf("ai: 抓取接口返回 %d: %s", resp.StatusCode, msg)
	}
	var out FetchResult
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("ai: 解析抓取响应失败: %w", err)
	}
	return &out, nil
}

// normalizeFetchURL 校验待抓取地址：仅 http/https、必须带 host、不允许携带账号密码，长度不超过接口上限。
func normalizeFetchURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", fmt.Errorf("抓取失败：缺少网页地址")
	}
	if len(raw) > 8192 {
		return "", fmt.Errorf("抓取失败：网页地址过长")
	}
	u, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("抓取失败：网页地址无效")
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", fmt.Errorf("抓取失败：仅支持 http/https 地址")
	}
	if u.Host == "" {
		return "", fmt.Errorf("抓取失败：网页地址缺少域名")
	}
	if u.User != nil {
		return "", fmt.Errorf("抓取失败：网页地址不能包含用户名或密码")
	}
	return u.String(), nil
}
