package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"lqbot/internal/egress"
)

const (
	// fileCacheTTL file_id 本地缓存时长，需短于上传时声明的有效期（24 小时）。
	fileCacheTTL = 6 * time.Hour
	// fileCacheMax 缓存的图片数量上限，超出后整体清理，避免内存无限增长。
	fileCacheMax = 200
	// fileExpiresSeconds 上传文件的有效期（秒），1 天。
	fileExpiresSeconds = 24 * 60 * 60
	// fileUploadTimeout 单次上传超时。
	fileUploadTimeout = 60 * time.Second
)

// fileCache 图片地址 → Files API file_id 的进程内缓存，便于同一图片在多轮对话中复用。
var fileCache = struct {
	sync.Mutex
	items map[string]fileCacheEntry
}{items: make(map[string]fileCacheEntry)}

type fileCacheEntry struct {
	id     string
	expiry time.Time
}

// cachedFileID 命中未过期的 file_id。
func cachedFileID(key string) (string, bool) {
	fileCache.Lock()
	defer fileCache.Unlock()
	entry, ok := fileCache.items[key]
	if !ok || time.Now().After(entry.expiry) {
		return "", false
	}
	return entry.id, true
}

// storeFileID 记录 file_id；缓存过大时整体重置（图片地址本身带时效，淘汰成本低）。
func storeFileID(key, id string) {
	if key == "" || id == "" {
		return
	}
	fileCache.Lock()
	defer fileCache.Unlock()
	if len(fileCache.items) >= fileCacheMax {
		fileCache.items = make(map[string]fileCacheEntry)
	}
	fileCache.items[key] = fileCacheEntry{id: id, expiry: time.Now().Add(fileCacheTTL)}
}

// apiEndpoint 由对话接口地址推导同源的其他 API 地址（如 /files、/v1/tools/search）。
func apiEndpoint(base, suffix string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(base))
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return "", fmt.Errorf("ai: 服务地址无效")
	}
	path := strings.TrimRight(u.Path, "/")
	path = strings.TrimSuffix(path, "/chat/completions")
	path = strings.TrimSuffix(path, "/v1")
	return u.Scheme + "://" + u.Host + path + suffix, nil
}

// uploadImage 上传图片到 DeepSeek Files API，返回 file_id。
// 仅用于支持 Files API 的模型（DeepSeek Flash）；失败由调用方回退为 base64 内联。
func (s *Service) uploadImage(ctx context.Context, data []byte, mime string) (string, error) {
	st, err := s.Settings()
	if err != nil {
		return "", err
	}
	endpoint, err := apiEndpoint(st.BaseURL, "/files")
	if err != nil {
		return "", err
	}
	if _, err := egress.CheckURL(endpoint, s.allowLoopback); err != nil {
		return "", fmt.Errorf("ai: %w", err)
	}

	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	part, err := w.CreateFormFile("file", "image"+imageExt(mime))
	if err != nil {
		return "", fmt.Errorf("ai: 构造上传请求失败: %w", err)
	}
	if _, err := part.Write(data); err != nil {
		return "", fmt.Errorf("ai: 写入上传数据失败: %w", err)
	}
	_ = w.WriteField("purpose", "user_data")
	_ = w.WriteField("expires_after[anchor]", "created_at")
	_ = w.WriteField("expires_after[seconds]", strconv.Itoa(fileExpiresSeconds))
	if err := w.Close(); err != nil {
		return "", fmt.Errorf("ai: 构造上传请求失败: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, &buf)
	if err != nil {
		return "", fmt.Errorf("ai: 构造上传请求失败: %w", err)
	}
	req.Header.Set("Content-Type", w.FormDataContentType())
	req.Header.Set("Accept", "application/json")
	if st.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+st.APIKey)
	}
	resp, err := s.client(fileUploadTimeout).Do(req)
	if err != nil {
		return "", fmt.Errorf("ai: 上传图片失败: %w", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", fmt.Errorf("ai: 读取上传响应失败: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		msg := strings.TrimSpace(string(raw))
		if len(msg) > 200 {
			msg = msg[:200]
		}
		return "", fmt.Errorf("ai: 上传图片返回 %d: %s", resp.StatusCode, msg)
	}
	var out struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return "", fmt.Errorf("ai: 解析上传响应失败: %w", err)
	}
	if strings.TrimSpace(out.ID) == "" {
		return "", fmt.Errorf("ai: 上传图片未返回 file_id")
	}
	return out.ID, nil
}

// imageExt 由 MIME 推导文件扩展名（平台按内容判断格式，扩展名仅用于展示）。
func imageExt(mime string) string {
	switch strings.ToLower(mime) {
	case "image/png":
		return ".png"
	case "image/gif":
		return ".gif"
	case "image/webp":
		return ".webp"
	default:
		return ".jpg"
	}
}
