package ai

import (
	"context"
	"encoding/base64"
	"io"
	"net/http"
	"strings"
	"time"

	"lqbot/internal/egress"
	"lqbot/internal/event"
)

const (
	// maxAudioBytes 单条语音下载上限，避免异常大文件占用内存。
	maxAudioBytes = 4 << 20
	audioTimeout  = 10 * time.Second
)

// voiceSource 提取语音地址与格式：优先平台提供的 WAV 地址（模型音频输入仅支持 wav / mp3）。
// 返回空串表示没有可用语音或格式不受支持。
func voiceSource(ev *event.Event) (rawURL, format string) {
	if ev == nil {
		return "", ""
	}
	return voiceSourceFromSegments(ev.Segments)
}

// quotedVoiceSource 提取被引用语音的地址与格式：用户引用语音提问时，
// 语音不在当前消息段中，需要单独取出才能交给支持音频输入的模型。
func quotedVoiceSource(ev *event.Event) (rawURL, format string) {
	if ev == nil {
		return "", ""
	}
	return voiceSourceFromSegments(ev.QuotedSegments)
}

// quotedVoiceText 取被引用语音的平台转写文本（没有则返回空串）。
func quotedVoiceText(ev *event.Event) string {
	if ev == nil {
		return ""
	}
	for _, seg := range ev.QuotedSegments {
		if isVoiceSegType(seg.Type) {
			if asr := strings.TrimSpace(seg.ASR); asr != "" {
				return asr
			}
		}
	}
	return ""
}

func voiceSourceFromSegments(segs []event.Segment) (rawURL, format string) {
	for _, seg := range segs {
		if !isVoiceSegType(seg.Type) {
			continue
		}
		if u := strings.TrimSpace(seg.WavURL); u != "" && validImageURL(u) {
			return u, "wav"
		}
		u := strings.TrimSpace(seg.URL)
		if !validImageURL(u) {
			continue
		}
		low := strings.ToLower(u)
		switch {
		case strings.Contains(low, ".mp3"):
			return u, "mp3"
		case strings.Contains(low, ".wav"):
			return u, "wav"
		}
	}
	return "", ""
}

// loadAudio 下载语音并编码为 base64 音频分片；失败返回 nil（不影响其余内容）。
func (s *Service) loadAudio(ctx context.Context, rawURL, format string) *ContentPart {
	if rawURL == "" || format == "" {
		return nil
	}
	if _, err := egress.CheckURL(rawURL, s.allowLoopback); err != nil {
		s.log.Warn("语音地址被安全出口拒绝", "url", rawURL, "err", err)
		return nil
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil
	}
	resp, err := s.client(audioTimeout).Do(req)
	if err != nil {
		s.log.Warn("语音下载失败", "err", err)
		return nil
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		s.log.Warn("语音下载失败", "status", resp.StatusCode)
		return nil
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxAudioBytes+1))
	if err != nil {
		s.log.Warn("读取语音失败", "err", err)
		return nil
	}
	if len(data) == 0 || len(data) > maxAudioBytes {
		s.log.Warn("语音内容为空或超出大小限制", "size", len(data))
		return nil
	}
	return &ContentPart{
		Type:       "input_audio",
		InputAudio: &InputAudio{Data: base64.StdEncoding.EncodeToString(data), Format: format},
	}
}
