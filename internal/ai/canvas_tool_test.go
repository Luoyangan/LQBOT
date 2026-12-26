package ai

import (
	"context"
	"strings"
	"testing"
)

// TestCanvasRenderTool 画布工具：模板留空返回清单，填写后把 media:// 加入附件。
func TestCanvasRenderTool(t *testing.T) {
	svc := &Service{deps: ToolDeps{
		CanvasList: func() ([]CanvasBrief, error) {
			return []CanvasBrief{{ID: 7, Name: "签到卡", Width: 1080, Height: 1440}}, nil
		},
		CanvasRender: func(_ context.Context, template string, params map[string]string) (string, string, error) {
			if template != "签到卡" {
				t.Fatalf("模板参数未透传: %q", template)
			}
			if params["nickname"] != "小明" || params["score"] != "88" {
				t.Fatalf("变量未透传: %+v", params)
			}
			return "media://9", "签到卡", nil
		},
	}}

	// 留空 template → 返回可用模板清单
	out := svc.runCanvasRender(context.Background(), `{"template":""}`, nil)
	if !strings.Contains(out, "签到卡") || !strings.Contains(out, "#7") {
		t.Fatalf("模板清单输出异常: %q", out)
	}

	attachments := make([]string, 0, 1)
	out = svc.runCanvasRender(context.Background(),
		`{"template":"签到卡","params":{"nickname":"小明","score":88},"caption":"今日签到成功"}`, &attachments)
	if len(attachments) != 1 || attachments[0] != "[img:media://9]" {
		t.Fatalf("附件追加异常: %+v", attachments)
	}
	if !strings.Contains(out, "签到卡") {
		t.Fatalf("工具结果缺少模板名: %q", out)
	}
}
