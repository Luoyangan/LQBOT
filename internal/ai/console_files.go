package ai

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
)

// 后台助手图片附件：仅保存在内存，随会话过期，避免把图片写入磁盘或数据库。
const (
	consoleUploadTTL      = 30 * time.Minute
	consoleUploadMaxBytes = 8 << 20
	consoleUploadMax      = 60
	consoleTextMaxBytes   = 512 << 10
)

// consoleFile 一次上传的图片（仅后台助手使用）。
type consoleFile struct {
	SessionID string
	Name      string
	MIME      string
	Data      []byte
	at        time.Time
}

var consoleImageMIME = map[string]bool{
	"image/png":  true,
	"image/jpeg": true,
	"image/webp": true,
	"image/gif":  true,
}

// SaveConsoleUpload 保存一个待发送给模型的附件（图片 / 文本 / 其他文件），返回一次性附件 id。
func (s *Service) SaveConsoleUpload(sessionID, name, mime string, data []byte) (string, error) {
	mime = strings.ToLower(strings.TrimSpace(mime))
	if len(data) == 0 {
		return "", errors.New("文件内容为空")
	}
	if consoleImageMIME[mime] {
		if len(data) > 4<<20 {
			return "", errors.New("图片不能超过 4 MB")
		}
	} else if consoleTextMIME(mime, name) {
		if len(data) > consoleTextMaxBytes {
			return "", fmt.Errorf("文本文件不能超过 %d KB", consoleTextMaxBytes>>10)
		}
	} else if len(data) > consoleUploadMaxBytes {
		return "", fmt.Errorf("文件不能超过 %d MB", consoleUploadMaxBytes>>20)
	}
	buf := make([]byte, 8)
	if _, err := rand.Read(buf); err != nil {
		return "", errors.New("生成附件 id 失败")
	}
	id := hex.EncodeToString(buf)

	s.consoleMu.Lock()
	defer s.consoleMu.Unlock()
	if s.consoleFiles == nil {
		s.consoleFiles = make(map[string]*consoleFile)
	}
	now := time.Now()
	for k, f := range s.consoleFiles {
		if now.Sub(f.at) > consoleUploadTTL {
			delete(s.consoleFiles, k)
		}
	}
	if len(s.consoleFiles) >= consoleUploadMax {
		var oldestID string
		var oldest time.Time
		for k, f := range s.consoleFiles {
			if oldestID == "" || f.at.Before(oldest) {
				oldestID, oldest = k, f.at
			}
		}
		if oldestID != "" {
			delete(s.consoleFiles, oldestID)
		}
	}
	s.consoleFiles[id] = &consoleFile{
		SessionID: sessionID, Name: strings.TrimSpace(name), MIME: mime, Data: data, at: now,
	}
	return id, nil
}

// consoleAttachmentParts 把附件 id 转成模型可识别的分片：
// 图片走 image_url，文本类文件内联为文本，其他类型只提供元信息提示。
func (s *Service) consoleAttachmentParts(sessionID string, ids []string) ([]ContentPart, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	parts := make([]ContentPart, 0, len(ids))
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		s.consoleMu.Lock()
		f := s.consoleFiles[id]
		var data []byte
		var mime, name string
		if f != nil && f.SessionID == sessionID && time.Since(f.at) <= consoleUploadTTL {
			data = f.Data
			mime = f.MIME
			name = f.Name
		}
		s.consoleMu.Unlock()
		if f == nil || len(data) == 0 {
			return nil, errors.New("附件已过期或不存在，请重新上传")
		}
		switch {
		case consoleImageMIME[mime]:
			parts = append(parts, ContentPart{
				Type: "image_url",
				ImageURL: &ImageURL{
					URL: "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data),
				},
			})
		case consoleTextMIME(mime, name):
			parts = append(parts, ContentPart{
				Type: "text",
				Text: fmt.Sprintf("用户上传的文件 %s（%s）：\n```\n%s\n```", name, mime, string(data)),
			})
		default:
			parts = append(parts, ContentPart{
				Type: "text",
				Text: fmt.Sprintf("用户上传了文件 %s（%s，%d 字节）。当前模型无法直接读取该格式，如需内容请让用户粘贴文本或转成图片。",
					name, mime, len(data)),
			})
		}
	}
	return parts, nil
}

// consoleTextMIME 判断是否按文本读取。
func consoleTextMIME(mime, name string) bool {
	if strings.HasPrefix(mime, "text/") {
		return true
	}
	switch mime {
	case "application/json", "application/xml", "application/x-yaml", "application/yaml",
		"application/javascript", "application/typescript", "application/sql",
		"application/csv", "application/toml", "application/x-sh":
		return true
	}
	lower := strings.ToLower(name)
	for _, ext := range []string{".txt", ".md", ".json", ".yaml", ".yml", ".toml", ".csv", ".tsv",
		".xml", ".html", ".css", ".js", ".ts", ".go", ".py", ".java", ".sql", ".log", ".ini", ".conf", ".sh"} {
		if strings.HasSuffix(lower, ext) {
			return true
		}
	}
	return false
}
