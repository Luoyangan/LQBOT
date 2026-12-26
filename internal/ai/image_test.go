package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"lqbot/internal/config"
)

// 1x1 透明 PNG。
const tinyPNGBase64 = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg=="

// tinySVG 一个最小可渲染的 SVG 图标。
const tinySVG = "```svg\n<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 1024 1024\">" +
	"<rect width=\"1024\" height=\"1024\" fill=\"#ffaa00\"/><circle cx=\"512\" cy=\"512\" r=\"300\" fill=\"#333333\"/></svg>\n```"

// TestGenerateImage 校验文生图走“文本模型输出 SVG → 渲染 PNG”（独立模型配置、鉴权）。
func TestGenerateImage(t *testing.T) {
	var gotPath, gotAuth, gotModel string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("解析生图请求失败: %v", err)
		}
		gotModel, _ = body["model"].(string)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []any{map[string]any{"message": map[string]any{
				"role": "assistant", "content": tinySVG,
			}}},
		})
	}))
	defer server.Close()

	svc := newTestService(t)
	key, err := svc.box.Encrypt("image-key")
	if err != nil {
		t.Fatalf("加密生图 Key 失败: %v", err)
	}
	for k, v := range map[string]string{
		config.KeyAIImageEnabled: "true",
		config.KeyAIImageBaseURL: server.URL,
		config.KeyAIImageAPIKey:  key,
		config.KeyAIImageModel:   "icon-model",
		config.KeyAIImageSize:    "512x512",
	} {
		if err := svc.cfg.Set(config.GroupAI, k, v, "test"); err != nil {
			t.Fatalf("写入配置 %s 失败: %v", k, err)
		}
	}

	data, mime, err := svc.generateImage(context.Background(), "画一个扁平圆形图标", "", "")
	if err != nil {
		t.Fatalf("生图失败: %v", err)
	}
	if !bytes.HasPrefix(data, []byte{0x89, 'P', 'N', 'G'}) || mime != "image/png" {
		t.Fatalf("应渲染为 PNG: %d 字节, %s", len(data), mime)
	}
	if gotPath != "/chat/completions" {
		t.Errorf("请求路径 = %s", gotPath)
	}
	if gotAuth != "Bearer image-key" {
		t.Errorf("鉴权头 = %q", gotAuth)
	}
	if gotModel != "icon-model" {
		t.Errorf("模型 = %q", gotModel)
	}
}

// TestGenerateImageViaChat 校验未配置图标模型时回落主对话模型，并兼容模型直接返回图片。
func TestGenerateImageViaChat(t *testing.T) {
	var gotModel string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("解析请求失败: %v", err)
		}
		gotModel, _ = body["model"].(string)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"model": "multi-model",
			"choices": []any{map[string]any{"message": map[string]any{
				"role": "assistant",
				"content": []any{
					map[string]any{"type": "text", "text": "已生成"},
					map[string]any{"type": "image_url", "image_url": map[string]any{
						"url": "data:image/png;base64," + tinyPNGBase64,
					}},
				},
			}}},
		})
	}))
	defer server.Close()

	svc := newTestService(t)
	key, err := svc.box.Encrypt("chat-key")
	if err != nil {
		t.Fatalf("加密 Key 失败: %v", err)
	}
	for k, v := range map[string]string{
		config.KeyAIBaseURL:      server.URL,
		config.KeyAIAPIKey:       key,
		config.KeyAIModel:        "multi-model",
		config.KeyAIImageEnabled: "true",
	} {
		if err := svc.cfg.Set(config.GroupAI, k, v, "test"); err != nil {
			t.Fatalf("写入配置 %s 失败: %v", k, err)
		}
	}

	data, mime, err := svc.generateImage(context.Background(), "画一只橘猫", "", "")
	if err != nil {
		t.Fatalf("文本模型生图失败: %v", err)
	}
	if len(data) == 0 || !strings.HasPrefix(mime, "image/") {
		t.Fatalf("生图结果异常: %d 字节, %s", len(data), mime)
	}
	if gotModel != "multi-model" {
		t.Fatalf("应回落到主对话模型，实际 %q", gotModel)
	}
}

// TestImageToolGating 校验未开启或缺少素材库依赖时不下发生图工具。
func TestImageToolGating(t *testing.T) {
	svc := newTestService(t)
	st := Settings{}
	if tools := svc.capabilityTools(st); containsTool(tools, toolImageGenerate) {
		t.Fatal("未开启生图时不应下发生图工具")
	}
	if err := svc.cfg.Set(config.GroupAI, config.KeyAIImageEnabled, "true", "test"); err != nil {
		t.Fatal(err)
	}
	if err := svc.cfg.Set(config.GroupAI, config.KeyAIImageModel, "test-image-model", "test"); err != nil {
		t.Fatal(err)
	}
	if tools := svc.capabilityTools(st); containsTool(tools, toolImageGenerate) {
		t.Fatal("素材库依赖缺失时不应下发生图工具")
	}
	svc.SetTools(ToolDeps{MediaSave: func(string, []byte, string) (uint64, error) { return 1, nil }})
	if tools := svc.capabilityTools(st); !containsTool(tools, toolImageGenerate) {
		t.Fatal("配置完整时应下发生图工具")
	}
}

// TestConsoleImageSavesMedia 校验后台助手生成的图片同时写入产物与素材库。
func TestConsoleImageSavesMedia(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []any{map[string]any{"message": map[string]any{
				"role": "assistant", "content": tinySVG,
			}}},
		})
	}))
	defer server.Close()

	svc := newTestService(t)
	key, err := svc.box.Encrypt("image-key")
	if err != nil {
		t.Fatalf("加密生图 Key 失败: %v", err)
	}
	for k, v := range map[string]string{
		config.KeyAIImageEnabled: "true",
		config.KeyAIImageBaseURL: server.URL,
		config.KeyAIImageAPIKey:  key,
		config.KeyAIImageModel:   "test-image-model",
	} {
		if err := svc.cfg.Set(config.GroupAI, k, v, "test"); err != nil {
			t.Fatalf("写入配置 %s 失败: %v", k, err)
		}
	}
	var savedName, savedCategory string
	var savedData []byte
	svc.SetTools(ToolDeps{MediaSave: func(name string, data []byte, category string) (uint64, error) {
		savedName, savedData, savedCategory = name, data, category
		return 42, nil
	}})
	result := svc.runConsoleTool(context.Background(), ToolCall{
		Function: ToolFunction{Name: toolImageGenerate, Arguments: `{"prompt":"一只橘猫"}`},
	}, "sess-image")
	if !strings.Contains(result, "42") || !strings.Contains(result, "素材库") {
		t.Fatalf("工具结果未包含素材库信息: %s", result)
	}
	if len(savedData) == 0 || savedCategory != "AI 生图" || !strings.HasPrefix(savedName, "ai-image-") {
		t.Fatalf("素材库写入异常: name=%q category=%q bytes=%d", savedName, savedCategory, len(savedData))
	}
	if arts := svc.ConsoleArtifacts("sess-image", 10); len(arts) != 1 || arts[0].Kind != "image" {
		t.Fatalf("图片产物未保存: %+v", arts)
	}
}

func containsTool(tools []Tool, name string) bool {
	for _, tool := range tools {
		if tool.Function.Name == name {
			return true
		}
	}
	return false
}
