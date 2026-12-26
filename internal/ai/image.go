package ai

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/png"
	"io"
	"math"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"

	"lqbot/internal/config"
	"lqbot/internal/egress"
)

const (
	// toolImageGenerate 文生图工具名。
	toolImageGenerate = "image_generate"
	// imageGenTimeout 生图接口通常比文本慢得多，单独放宽超时。
	imageGenTimeout = 120 * time.Second
	// imageMaxBytes 单张图片最大字节数。
	imageMaxBytes = 20 << 20
	// svgMaxBytes 模型输出的 SVG 源码上限。
	svgMaxBytes = 600 << 10
)

// markdownImageRe 匹配 Markdown 图片里的 data URL / http 地址。
var markdownImageRe = regexp.MustCompile(`!\[[^\]]*\]\((data:image/[^)\s]+|https?://[^)\s]+)\)`)

// ImageSettings 生图配置：独立配置优先，留空回落到统一 AI 配置。
type ImageSettings struct {
	Enabled    bool
	BaseURL    string
	APIKey     string
	Model      string
	Size       string
	DailyLimit int
}

// imageSettings 读取生图配置。
func (s *Service) imageSettings() ImageSettings {
	if s.cfg == nil {
		return ImageSettings{Size: "1024x1024", DailyLimit: 20}
	}
	base, _ := s.Settings()
	out := ImageSettings{
		Enabled:    s.cfg.GetBoolDef(config.GroupAI, config.KeyAIImageEnabled, false),
		BaseURL:    strings.TrimSpace(s.cfg.GetStrDef(config.GroupAI, config.KeyAIImageBaseURL, "")),
		Model:      strings.TrimSpace(s.cfg.GetStrDef(config.GroupAI, config.KeyAIImageModel, "")),
		Size:       strings.TrimSpace(s.cfg.GetStrDef(config.GroupAI, config.KeyAIImageSize, "")),
		DailyLimit: int(s.cfg.GetIntDef(config.GroupAI, config.KeyAIImageDailyMax, 20)),
	}
	if raw := strings.TrimSpace(s.cfg.GetStrDef(config.GroupAI, config.KeyAIImageAPIKey, "")); raw != "" {
		if s.box != nil {
			if plain, err := s.box.Decrypt(raw); err == nil {
				out.APIKey = plain
			}
		}
	}
	if out.BaseURL == "" {
		out.BaseURL = base.BaseURL
	}
	if out.APIKey == "" {
		out.APIKey = base.APIKey
	}
	if out.Size == "" {
		out.Size = "1024x1024"
	}
	if out.DailyLimit <= 0 {
		out.DailyLimit = 20
	}
	return out
}

// imageQuota 进程内按自然日计数，重启后重置。
var (
	imageQuotaMu  sync.Mutex
	imageQuotaDay string
	imageQuotaN   int
)

// takeImageQuota 占用一次生图额度。
func (s *Service) takeImageQuota(limit int) error {
	day := time.Now().Format("2006-01-02")
	imageQuotaMu.Lock()
	defer imageQuotaMu.Unlock()
	if imageQuotaDay != day {
		imageQuotaDay, imageQuotaN = day, 0
	}
	if imageQuotaN >= limit {
		return fmt.Errorf("今日生图次数已达上限 %d 次，请明天再试或调整上限", limit)
	}
	imageQuotaN++
	return nil
}

// imageGenerateTool 文生图工具声明（聊天回复与后台助手共用同一套参数）。
func imageGenerateTool() Tool {
	return Tool{Type: "function", Function: ToolSchema{
		Name: toolImageGenerate,
		Description: "生成或修改图标 / 矢量插画。模型输出 SVG 矢量代码，框架渲染成图片后随回复发送。" +
			"用户要求画图标、Logo、徽章、扁平插画、改配色/换样式时调用。" +
			"prompt 写清图标主题、风格、配色与构图；改图时把修改要求写清楚。" +
			"reference 填要参考的原图地址；用户刚发过图时可留空，会自动复用该图。" +
			"一次只生成一张，避免重复调用。生成成功后图片会随本次回复发送；不要再用文字假装图片已发送。",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"prompt":    map[string]any{"type": "string", "description": "图标主题或修改要求：主题、风格、配色、构图等"},
				"size":      map[string]any{"type": "string", "description": "可选尺寸，如 1024x1024、1024x1792；留空使用默认尺寸"},
				"reference": map[string]any{"type": "string", "description": "可选：要修改的原图（http/https 或 data:image）；用户刚发图时留空即可"},
			},
			"required": []string{"prompt"},
		},
	}}
}

// generateImage 生成或编辑图片：始终由文本/多模态模型以文本输出图片（modalities=text,image），
// 不使用独立生图接口；「生图模型」只用于指定专门出图的多模态模型，留空跟随主对话模型。
func (s *Service) generateImage(ctx context.Context, prompt, size, reference string) ([]byte, string, error) {
	is := s.imageSettings()
	if !is.Enabled {
		return nil, "", errors.New("生图能力未开启，请先在后台设置中启用生图")
	}
	if err := s.takeImageQuota(is.DailyLimit); err != nil {
		return nil, "", err
	}
	return s.generateImageViaChat(ctx, prompt, size, reference, is)
}

// downloadImage 下载生图结果并校验类型与大小。
func (s *Service) downloadImage(ctx context.Context, url string) ([]byte, string, error) {
	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		return nil, "", errors.New("生图结果地址必须是 http/https")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, "", err
	}
	resp, err := (&http.Client{Timeout: imageGenTimeout}).Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("下载生成图失败：%w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, "", fmt.Errorf("下载生成图失败：HTTP %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, imageMaxBytes+1))
	if err != nil {
		return nil, "", fmt.Errorf("下载生成图失败：%w", err)
	}
	if len(data) == 0 || len(data) > imageMaxBytes {
		return nil, "", errors.New("生成图大小异常")
	}
	mime := resp.Header.Get("Content-Type")
	if mime == "" || !strings.HasPrefix(mime, "image/") {
		mime = http.DetectContentType(data)
	}
	if !strings.HasPrefix(mime, "image/") {
		return nil, "", errors.New("生图结果不是图片")
	}
	return data, mime, nil
}

// generateImageViaChat 由文本模型输出 SVG 图标代码，再渲染成 PNG（不调用任何生图接口/生图模型）。
// 「文生图模型 / 地址 / Key」只用于指定专门写 SVG 的模型，留空回落主对话模型；与对话回复完全独立。
func (s *Service) generateImageViaChat(ctx context.Context, prompt, size, reference string, is ImageSettings) ([]byte, string, error) {
	base, err := s.Settings()
	if err != nil {
		return nil, "", err
	}
	model := strings.TrimSpace(is.Model)
	if model == "" {
		model = strings.TrimSpace(base.Model)
	}
	if model == "" {
		return nil, "", errors.New("未配置模型：请填写文生图模型，或先配置主对话模型")
	}
	endpoint := strings.TrimRight(pickNonEmpty(is.BaseURL, base.BaseURL), "/")
	if endpoint == "" {
		return nil, "", errors.New("生图服务地址未配置")
	}
	if !strings.HasSuffix(endpoint, "/chat/completions") {
		endpoint += "/chat/completions"
	}
	if _, verr := egress.CheckURL(endpoint, s.allowLoopback); verr != nil {
		return nil, "", fmt.Errorf("生图服务地址不可用：%w", verr)
	}

	text := strings.TrimSpace(prompt)
	if text == "" {
		return nil, "", errors.New("画面描述不能为空")
	}
	if r := []rune(text); len(r) > 2000 {
		text = string(r[:2000])
	}
	// 纯文本请求用字符串内容，兼容不支持分片数组的模型；带参考图时才用分片。
	var userContent any = text
	if ref := strings.TrimSpace(reference); ref != "" {
		parts := []ContentPart{{Type: "text", Text: text}}
		parts = append(parts, s.loadImages(ctx, base, model, []string{ref})...)
		userContent = parts
	}
	body, err := json.Marshal(map[string]any{
		"model": model,
		"messages": []Message{
			{Role: "system", Content: imageSVGSystemPrompt},
			{Role: "user", Content: userContent},
		},
	})
	if err != nil {
		return nil, "", err
	}
	reqCtx, cancel := context.WithTimeout(ctx, imageGenTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("Content-Type", "application/json")
	if apiKey := pickNonEmpty(is.APIKey, base.APIKey); apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}
	resp, err := s.client(imageGenTimeout).Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("生图请求失败：%w", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if err != nil {
		return nil, "", fmt.Errorf("读取生图结果失败：%w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, "", fmt.Errorf("生图接口返回 %d：%s", resp.StatusCode, clip(string(raw), 300))
	}
	var out struct {
		Choices []struct {
			Message struct {
				Content any `json:"content"`
				Images  any `json:"images"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(raw, &out); err != nil || len(out.Choices) == 0 {
		return nil, "", errors.New("生图接口返回格式无法解析")
	}
	msg := out.Choices[0].Message
	// 多模态模型可能直接返回图片，优先使用；否则按文本输出解析 SVG 图标。
	if images := collectResponseImages(msg.Content, msg.Images); len(images) > 0 {
		return s.fetchImageRef(ctx, images[0])
	}
	svg := extractSVG(flattenContent(msg.Content))
	if svg == "" {
		return nil, "", errors.New("模型没有输出可渲染的 SVG 图标，请重试或调整描述")
	}
	w, h := parseIconSize(pickNonEmpty(size, is.Size))
	return rasterizeSVG(svg, w, h)
}

// imageSVGSystemPrompt 约束模型只输出可渲染的 SVG 图标代码。
const imageSVGSystemPrompt = `你是图标设计助手。用户会描述想要的图标，你只输出一个完整、可直接渲染的 SVG 文档。
要求：
- 只输出 <svg ...>...</svg>，不要 Markdown 代码围栏，不要任何解释文字
- 使用扁平矢量风格，画布统一为 viewBox="0 0 1024 1024"，图形居中、留出边距
- 只使用 path / circle / rect / ellipse / line / polygon / polyline / g / linearGradient / radialGradient 等基础元素
- 禁止使用 <text>、<image>、<script>、foreignObject、外部字体、外链或事件属性
- 背景可透明；配色协调、线条简洁，保证缩小后仍清晰可辨
用户要求修改时，在上一版基础上调整，并同样只输出完整 SVG。`

// extractSVG 从模型回复中提取 SVG 源码（容忍代码围栏与前后解释文字）。
func extractSVG(content string) string {
	s := strings.TrimSpace(content)
	if s == "" {
		return ""
	}
	start := strings.Index(s, "<svg")
	if start < 0 {
		return ""
	}
	s = s[start:]
	if end := strings.Index(s, "</svg>"); end >= 0 {
		s = s[:end+len("</svg>")]
	}
	if len(s) > svgMaxBytes {
		return ""
	}
	low := strings.ToLower(s)
	if strings.Contains(low, "<script") || strings.Contains(low, "<image") || strings.Contains(low, "foreignobject") {
		return ""
	}
	return s
}

// parseIconSize 解析 "宽x高"，默认 1024x1024，并限制在 64..2048。
func parseIconSize(size string) (int, int) {
	w, h := 1024, 1024
	if i := strings.IndexAny(strings.ToLower(size), "x*"); i > 0 {
		if n, err := strconv.Atoi(strings.TrimSpace(size[:i])); err == nil && n >= 64 {
			w = n
		}
		if n, err := strconv.Atoi(strings.TrimSpace(size[i+1:])); err == nil && n >= 64 {
			h = n
		}
	}
	if w > 2048 {
		w = 2048
	}
	if h > 2048 {
		h = 2048
	}
	return w, h
}

// rasterizeSVG 把 SVG 源码渲染为 PNG（等比缩放到目标画布）。
func rasterizeSVG(svg string, w, h int) ([]byte, string, error) {
	icon, err := oksvg.ReadIconStream(strings.NewReader(svg), oksvg.WarnErrorMode)
	if err != nil {
		return nil, "", fmt.Errorf("SVG 解析失败：%w", err)
	}
	vbW, vbH := icon.ViewBox.W, icon.ViewBox.H
	if vbW <= 0 || vbH <= 0 {
		vbW, vbH = 1024, 1024
	}
	scale := math.Min(float64(w)/vbW, float64(h)/vbH)
	tw, th := vbW*scale, vbH*scale
	icon.SetTarget((float64(w)-tw)/2, (float64(h)-th)/2, tw, th)
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	scanner := rasterx.NewScannerGV(w, h, img, img.Bounds())
	dasher := rasterx.NewDasher(w, h, scanner)
	icon.Draw(dasher, 1.0)
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, "", fmt.Errorf("图标渲染失败：%w", err)
	}
	return buf.Bytes(), "image/png", nil
}

// pickNonEmpty 返回第一个非空字符串。
func pickNonEmpty(values ...string) string {
	for _, v := range values {
		if v = strings.TrimSpace(v); v != "" {
			return v
		}
	}
	return ""
}

// fetchImageRef 把 data URL / http 图片地址转成字节。
func (s *Service) fetchImageRef(ctx context.Context, ref string) ([]byte, string, error) {
	ref = strings.TrimSpace(ref)
	if strings.HasPrefix(ref, "data:image/") {
		comma := strings.Index(ref, ",")
		if comma < 0 {
			return nil, "", errors.New("图片 data URL 格式无效")
		}
		head := ref[:comma]
		mime := strings.TrimPrefix(strings.SplitN(head, ";", 2)[0], "data:")
		data, derr := base64.StdEncoding.DecodeString(ref[comma+1:])
		if derr != nil {
			return nil, "", errors.New("图片 base64 解码失败")
		}
		if len(data) == 0 || len(data) > imageMaxBytes {
			return nil, "", errors.New("生成图大小异常")
		}
		return data, mime, nil
	}
	if strings.HasPrefix(ref, "http://") || strings.HasPrefix(ref, "https://") {
		return s.downloadImage(ctx, ref)
	}
	return nil, "", errors.New("模型返回的图片地址不受支持")
}

// collectResponseImages 从多模态响应中提取图片（content 分片、images 字段、Markdown data URL）。
func collectResponseImages(values ...any) []string {
	seen := make(map[string]bool, 4)
	out := make([]string, 0, 2)
	add := func(s string) {
		s = strings.TrimSpace(s)
		if s == "" || seen[s] {
			return
		}
		seen[s] = true
		out = append(out, s)
	}
	var walk func(any)
	walk = func(v any) {
		switch x := v.(type) {
		case []any:
			for _, it := range x {
				walk(it)
			}
		case map[string]any:
			for k, it := range x {
				switch k {
				case "image_url":
					if s, ok := it.(string); ok {
						add(s)
					}
					if m, ok := it.(map[string]any); ok {
						if u, ok := m["url"].(string); ok {
							add(u)
						}
					}
				case "b64_json":
					if s, ok := it.(string); ok && s != "" {
						add("data:image/png;base64," + s)
					}
				case "url":
					if s, ok := it.(string); ok &&
						(strings.HasPrefix(s, "data:image/") || strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://")) {
						add(s)
					}
				}
				walk(it)
			}
		case string:
			if strings.HasPrefix(x, "data:image/") {
				add(x)
			}
			for _, m := range markdownImageRe.FindAllStringSubmatch(x, -1) {
				add(m[1])
			}
		}
	}
	for _, v := range values {
		walk(v)
	}
	return out
}

// generateImageToMedia 生成图片并写入素材库，返回 media://<id>。
func (s *Service) generateImageToMedia(ctx context.Context, prompt, size, reference string) (string, error) {
	if s.toolDeps().MediaSave == nil {
		return "", errors.New("素材库未就绪，无法保存生成图")
	}
	data, mime, err := s.generateImage(ctx, prompt, size, reference)
	if err != nil {
		return "", err
	}
	id, err := s.saveImageMedia(data, mime)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("media://%d", id), nil
}

// saveImageMedia 把生成图写入素材库，返回素材 id。
func (s *Service) saveImageMedia(data []byte, mime string) (uint64, error) {
	d := s.toolDeps()
	if d.MediaSave == nil {
		return 0, errors.New("素材库未就绪，无法保存生成图")
	}
	name := "ai-image-" + time.Now().Format("20060102-150405") + imageFileExt(mime)
	id, err := d.MediaSave(name, data, "AI 生图")
	if err != nil {
		return 0, fmt.Errorf("保存生成图失败：%w", err)
	}
	return id, nil
}

// imageFileExt 根据 MIME 选择扩展名，素材库据此识别为图片。
func imageFileExt(mime string) string {
	switch strings.ToLower(strings.TrimSpace(strings.Split(mime, ";")[0])) {
	case "image/jpeg", "image/jpg":
		return ".jpg"
	case "image/webp":
		return ".webp"
	case "image/gif":
		return ".gif"
	default:
		return ".png"
	}
}
