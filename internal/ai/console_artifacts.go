package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"lqbot/internal/model"
)

// 产物层：助手生成的报告 / 表格 / 图片以文件形式入库，前端展示卡片并可下载。
const (
	toolConsoleArtifact = "artifact_write"
	consoleArtifactMax  = 8 << 20 // 单产物 8MB 上限（容纳生图结果）
)

// ConsoleArtifact 产物元信息（不含正文）。
type ConsoleArtifact struct {
	ID        uint64    `json:"id"`
	Kind      string    `json:"kind"`
	Title     string    `json:"title"`
	MIME      string    `json:"mime"`
	Size      int       `json:"size"`
	URL       string    `json:"url"`
	CreatedAt time.Time `json:"created_at"`
}

// consoleArtifactTool 产物写入工具声明。
func consoleArtifactTool() Tool {
	return Tool{Type: "function", Function: ToolSchema{
		Name: toolConsoleArtifact,
		Description: "生成一个可下载的产物文件并展示给管理员。适用于：生成报告（markdown）、导出表格（csv）、" +
			"输出配置/数据（json）、或保存图片（image + url）。正文直接给完整内容，不要只给摘要。",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"kind":    map[string]any{"type": "string", "enum": []string{"markdown", "csv", "json", "text", "image"}},
				"title":   map[string]any{"type": "string", "description": "显示名称，含扩展名更直观，如 巡检报告.md"},
				"content": map[string]any{"type": "string", "description": "文本类产物的完整内容（markdown/csv/json/text）"},
				"url":     map[string]any{"type": "string", "description": "图片产物的来源 URL（kind=image 时必填，支持 http/https）"},
			},
			"required": []string{"kind", "title"},
		},
	}}
}

// runConsoleArtifact 生成产物并落库，返回给模型的工具结果。
func (s *Service) runConsoleArtifact(ctx context.Context, sessionID, args string) string {
	var in struct {
		Kind    string `json:"kind"`
		Title   string `json:"title"`
		Content string `json:"content"`
		URL     string `json:"url"`
	}
	if err := decodeArgs(args, &in); err != nil {
		return "生成失败：参数不是合法 JSON。"
	}
	art, err := s.saveConsoleArtifact(ctx, sessionID, strings.TrimSpace(in.Kind), strings.TrimSpace(in.Title), in.Content, strings.TrimSpace(in.URL))
	if err != nil {
		return "生成失败：" + err.Error()
	}
	return fmt.Sprintf("已生成产物《%s》（%s，%d 字节），下载链接：%s", art.Title, art.Kind, art.Size, art.URL)
}

// consoleArtifactMu 串行化产物写入，避免并发只读工具同时写库冲突。
var consoleArtifactMu sync.Mutex

// saveConsoleArtifact 校验并保存产物。
func (s *Service) saveConsoleArtifact(ctx context.Context, sessionID, kind, title, content, rawURL string) (*ConsoleArtifact, error) {
	consoleArtifactMu.Lock()
	defer consoleArtifactMu.Unlock()
	if s.store == nil {
		return nil, errors.New("存储未就绪")
	}
	if title == "" {
		title = "产物"
	}
	if r := []rune(title); len(r) > 120 {
		title = string(r[:120])
	}
	mime := "text/plain"
	var data []byte
	switch kind {
	case "markdown", "md":
		kind, mime, data = "markdown", "text/markdown; charset=utf-8", []byte(content)
	case "csv":
		mime, data = "text/csv; charset=utf-8", []byte(content)
	case "json":
		mime, data = "application/json; charset=utf-8", []byte(content)
	case "text", "txt", "":
		kind, mime, data = "text", "text/plain; charset=utf-8", []byte(content)
	case "image":
		img, ct, err := fetchConsoleImage(ctx, rawURL)
		if err != nil {
			return nil, err
		}
		mime, data = ct, img
	default:
		return nil, fmt.Errorf("不支持的产物类型 %s", kind)
	}
	if len(data) == 0 {
		return nil, errors.New("产物内容为空")
	}
	if len(data) > consoleArtifactMax {
		return nil, fmt.Errorf("产物超过 %d KB 上限", consoleArtifactMax/1024)
	}
	if kind != "image" && !utf8.Valid(data) {
		return nil, errors.New("文本产物必须是 UTF-8 编码")
	}
	row := model.AgentArtifact{
		SessionID: strings.TrimSpace(sessionID), Kind: kind, Title: title,
		MIME: mime, Size: len(data), Content: string(data), CreatedAt: time.Now(),
	}
	if err := s.store.GORM().Create(&row).Error; err != nil {
		return nil, err
	}
	art := ConsoleArtifact{
		ID: row.ID, Kind: row.Kind, Title: row.Title, MIME: row.MIME,
		Size: row.Size, URL: fmt.Sprintf("/admin/api/ai/console/artifacts/%d/download", row.ID),
		CreatedAt: row.CreatedAt,
	}
	s.agentAppendEvent(sessionID, agentEventArtifact, art, 0)
	return &art, nil
}

// saveConsoleImageData 直接保存生图接口返回的图片字节，生成图片产物。
func (s *Service) saveConsoleImageData(sessionID, title string, data []byte, mime string) (*ConsoleArtifact, error) {
	consoleArtifactMu.Lock()
	defer consoleArtifactMu.Unlock()
	if s.store == nil {
		return nil, errors.New("存储未就绪")
	}
	if len(data) == 0 {
		return nil, errors.New("产物内容为空")
	}
	if len(data) > consoleArtifactMax {
		return nil, fmt.Errorf("产物超过 %d KB 上限", consoleArtifactMax/1024)
	}
	if title == "" {
		title = "生成图片"
	}
	if mime == "" {
		mime = "image/png"
	}
	row := model.AgentArtifact{
		SessionID: strings.TrimSpace(sessionID), Kind: "image", Title: title,
		MIME: mime, Size: len(data), Content: string(data), CreatedAt: time.Now(),
	}
	if err := s.store.GORM().Create(&row).Error; err != nil {
		return nil, err
	}
	art := ConsoleArtifact{
		ID: row.ID, Kind: row.Kind, Title: row.Title, MIME: row.MIME,
		Size: row.Size, URL: fmt.Sprintf("/admin/api/ai/console/artifacts/%d/download", row.ID),
		CreatedAt: row.CreatedAt,
	}
	s.agentAppendEvent(sessionID, agentEventArtifact, art, 0)
	return &art, nil
}

// fetchConsoleImage 拉取图片产物（限制大小与协议）。
func fetchConsoleImage(ctx context.Context, rawURL string) ([]byte, string, error) {
	if !strings.HasPrefix(rawURL, "http://") && !strings.HasPrefix(rawURL, "https://") {
		return nil, "", errors.New("图片地址必须是 http/https")
	}
	reqCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, "", err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("下载图片失败：%v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, "", fmt.Errorf("下载图片失败：HTTP %d", resp.StatusCode)
	}
	ct := resp.Header.Get("Content-Type")
	if !strings.HasPrefix(ct, "image/") {
		return nil, "", fmt.Errorf("该地址不是图片（%s）", ct)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, consoleArtifactMax+1))
	if err != nil {
		return nil, "", err
	}
	if len(data) > consoleArtifactMax {
		return nil, "", errors.New("图片超过大小上限")
	}
	return data, ct, nil
}

// agentMaxArtifactID 返回会话当前最大产物 ID，用于识别本轮新增产物。
func (s *Service) agentMaxArtifactID(sessionID string) uint64 {
	if s.store == nil {
		return 0
	}
	var id uint64
	s.store.GORM().Model(&model.AgentArtifact{}).
		Where("session_id = ?", strings.TrimSpace(sessionID)).
		Select("COALESCE(MAX(id), 0)").Scan(&id)
	return id
}

// agentArtifactsSince 返回 ID 大于 since 的产物，转为对前端友好的结构。
func (s *Service) agentArtifactsSince(sessionID string, since uint64) []ConsoleArtifact {
	if s.store == nil {
		return nil
	}
	var rows []model.AgentArtifact
	s.store.GORM().Where("session_id = ? AND id > ?", strings.TrimSpace(sessionID), since).
		Order("id ASC").Limit(20).Find(&rows)
	out := make([]ConsoleArtifact, 0, len(rows))
	for _, r := range rows {
		out = append(out, ConsoleArtifact{
			ID: r.ID, Kind: r.Kind, Title: r.Title, MIME: r.MIME, Size: r.Size,
			URL:       fmt.Sprintf("/admin/api/ai/console/artifacts/%d/download", r.ID),
			CreatedAt: r.CreatedAt,
		})
	}
	return out
}

// ConsoleArtifacts 列出会话产物。
func (s *Service) ConsoleArtifacts(sessionID string, limit int) []ConsoleArtifact {
	if s.store == nil {
		return nil
	}
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	var rows []model.AgentArtifact
	s.store.GORM().Where("session_id = ?", strings.TrimSpace(sessionID)).
		Order("id DESC").Limit(limit).Find(&rows)
	out := make([]ConsoleArtifact, 0, len(rows))
	for _, r := range rows {
		out = append(out, ConsoleArtifact{
			ID: r.ID, Kind: r.Kind, Title: r.Title, MIME: r.MIME, Size: r.Size,
			URL:       fmt.Sprintf("/admin/api/ai/console/artifacts/%d/download", r.ID),
			CreatedAt: r.CreatedAt,
		})
	}
	return out
}

// ConsoleArtifactContent 读取产物正文（供下载接口）。
func (s *Service) ConsoleArtifactContent(id uint64) (*model.AgentArtifact, error) {
	if s.store == nil {
		return nil, errors.New("ai: 存储未就绪")
	}
	var row model.AgentArtifact
	if err := s.store.GORM().First(&row, "id = ?", id).Error; err != nil {
		return nil, errors.New("产物不存在")
	}
	return &row, nil
}

// artifactOfEvent 解析产物事件（预留给回放）。
func artifactOfEvent(payload string) (*ConsoleArtifact, bool) {
	var art ConsoleArtifact
	if json.Unmarshal([]byte(payload), &art) != nil {
		return nil, false
	}
	return &art, true
}
