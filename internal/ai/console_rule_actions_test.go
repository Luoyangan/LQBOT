package ai

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestNormalizeConsoleActionsRejectsRichTextInReplyText(t *testing.T) {
	_, err := normalizeConsoleActions([]consoleActionSpec{{
		Type:   "reply_text",
		Params: map[string]any{"text": "点这里 [btn:sign|签到|2]"},
	}})
	if err == nil || !strings.Contains(err.Error(), "reply_buttons") {
		t.Fatalf("按钮写进 text 应被拒绝并提示 reply_buttons，实际：%v", err)
	}

	_, err = normalizeConsoleActions([]consoleActionSpec{{
		Type:   "reply_text",
		Params: map[string]any{"text": "看这张 [img:https://x/y.png]"},
	}})
	if err == nil || !strings.Contains(err.Error(), "reply_media") {
		t.Fatalf("富文本写进 text 应被拒绝并提示 reply_media，实际：%v", err)
	}
}

func TestNormalizeConsoleActionsNormalizesButtons(t *testing.T) {
	acts, err := normalizeConsoleActions([]consoleActionSpec{{
		Type: "buttons",
		Params: map[string]any{
			"buttons": []any{
				map[string]any{"id": "sign", "text": "签到", "action": "回调", "style": "蓝"},
				map[string]any{"id": "go", "text": "打开", "action": "跳转", "url": "https://example.com"},
			},
		},
	}})
	if err != nil {
		t.Fatalf("规范化失败：%v", err)
	}
	if acts[0].Type != "reply_buttons" {
		t.Fatalf("别名未转换为 reply_buttons：%s", acts[0].Type)
	}
	list := acts[0].Params["buttons"].([]any)
	first := list[0].(map[string]any)
	if first["action"] != 2 || first["style"] != 1 {
		t.Fatalf("按钮枚举未归一化：%v", first)
	}
}

func TestNormalizeConsoleActionsDBRowUpsert(t *testing.T) {
	acts, err := normalizeConsoleActions([]consoleActionSpec{{
		Type: "db",
		Params: map[string]any{
			"op":     "数据表写入",
			"table":  "sign_in",
			"key":    "{user.openid}",
			"fields": map[string]any{"score": 10, "days": 2},
		},
	}})
	if err != nil {
		t.Fatalf("规范化失败：%v", err)
	}
	params := acts[0].Params
	if params["op"] != "row_upsert" {
		t.Fatalf("op 未归一化：%v", params["op"])
	}
	fields := params["fields"].([]any)
	if len(fields) != 2 {
		t.Fatalf("fields 应转换为 2 项，实际：%v", fields)
	}
	raw, _ := json.Marshal(fields[0])
	if !strings.Contains(string(raw), "\"name\"") || !strings.Contains(string(raw), "\"value\"") {
		t.Fatalf("fields 项格式错误：%s", raw)
	}

	if _, err := normalizeConsoleActions([]consoleActionSpec{{
		Type:   "db",
		Params: map[string]any{"op": "row_upsert", "table": "sign_in"},
	}}); err == nil {
		t.Fatal("row_upsert 缺少 fields 应报错")
	}
}

func TestNormalizeConsoleActionsDBGetListToQuery(t *testing.T) {
	acts, err := normalizeConsoleActions([]consoleActionSpec{{
		Type: "db_get",
		Params: map[string]any{
			"table": "xiuxian", "order_by": "exp", "order_dir": "desc", "limit": 5,
		},
	}})
	if err != nil {
		t.Fatalf("规范化失败：%v", err)
	}
	p := acts[0].Params
	if acts[0].Type != "db_query" {
		t.Fatalf("带排序/条数的 db_get 应转为 db_query，实际 %s", acts[0].Type)
	}
	if p["order"] != "exp" || p["desc"] != true {
		t.Fatalf("排序参数未归一化：%v", p)
	}
	if _, ok := p["order_by"]; ok {
		t.Fatalf("order_by 应被移除：%v", p)
	}
}

func TestNormalizeConsoleActionsRejectsArithmeticAndKV(t *testing.T) {
	acts, err := normalizeConsoleActions([]consoleActionSpec{{
		Type:   "db_set",
		Params: map[string]any{"table": "xiuxian", "key": "{event.user_id}", "data": map[string]any{"herb": "{db.herb|0} + 1"}},
	}})
	if err != nil {
		t.Fatalf("字段值算术表达式应被接受（运行时求值），实际：%v", err)
	}
	if s, _ := acts[0].Params["data"].(string); !strings.Contains(s, "+ 1") {
		t.Fatalf("data 应保留表达式：%v", acts[0].Params["data"])
	}

	_, err = normalizeConsoleActions([]consoleActionSpec{{
		Type:   "reply_text",
		Params: map[string]any{"text": "当前灵草 {kv.herb|0}"},
	}})
	if err == nil || !strings.Contains(err.Error(), "kv") {
		t.Fatalf("不存在的 kv 变量应被拒绝，实际：%v", err)
	}
}

func TestNormalizeConsoleActionsButtonLayout(t *testing.T) {
	acts, err := normalizeConsoleActions([]consoleActionSpec{{
		Type: "reply_buttons",
		Params: map[string]any{
			"content": "请选择操作",
			"buttons": []any{
				map[string]any{"id": "sign", "text": "签到", "action": 2, "row": 0},
				map[string]any{"id": "rank", "text": "排行榜", "action": 2, "row": 0},
				map[string]any{"id": "help", "text": "帮助", "action": 2, "row": 1},
			},
		},
	}})
	if err != nil {
		t.Fatalf("规范化失败：%v", err)
	}
	list := acts[0].Params["buttons"].([]any)
	if list[2].(map[string]any)["row"] != 1 {
		t.Fatalf("row 未保留：%v", list[2])
	}

	// 重复 id 会让回调无法区分。
	if _, err := normalizeConsoleActions([]consoleActionSpec{{
		Type: "reply_buttons",
		Params: map[string]any{"buttons": []any{
			map[string]any{"id": "a", "text": "甲"},
			map[string]any{"id": "a", "text": "乙"},
		}},
	}}); err == nil || !strings.Contains(err.Error(), "重复") {
		t.Fatalf("重复按钮 id 应被拒绝，实际：%v", err)
	}

	// 平台标签最多 10 字。
	if _, err := normalizeConsoleActions([]consoleActionSpec{{
		Type: "reply_buttons",
		Params: map[string]any{"buttons": []any{
			map[string]any{"id": "long", "text": "这是一个超过十个字的按钮文字"},
		}},
	}}); err == nil || !strings.Contains(err.Error(), "10") {
		t.Fatalf("超长按钮文字应被拒绝，实际：%v", err)
	}
}

func TestNormalizeConsoleActionsRejectsUnknownType(t *testing.T) {
	_, err := normalizeConsoleActions([]consoleActionSpec{{Type: "send_voice", Params: map[string]any{}}})
	if err == nil || !strings.Contains(err.Error(), "rule_action_schema") {
		t.Fatalf("未知动作应提示 rule_action_schema，实际：%v", err)
	}
}
