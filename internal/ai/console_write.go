package ai

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"lqbot/internal/kvstore"
	"lqbot/internal/model"

	"gorm.io/gorm"
)

// 后台助手的写入工具：只生成「待确认操作」，管理员确认后才真正落库。
// 这样可以避免模型误解指令造成不可逆修改，也符合最小权限原则。
const (
	toolConsoleKVWrite     = "kv_write"
	toolConsoleKVTableSave = "kv_table_save"
	toolConsoleRuleToggle  = "rule_toggle"
	toolConsoleTaskToggle  = "task_toggle"
	toolConsoleRuleSave    = "rule_save"
	toolConsoleCollSave    = "rule_collection_save"
	toolConsoleGroupSync   = "group_sync"
	toolConsoleRuleDelete  = "rule_delete"
	toolConsoleCollDelete  = "rule_collection_delete"
	toolConsoleTaskDelete  = "task_delete"
	toolConsoleUserDelete  = "user_profile_delete"
	toolConsoleGrpDelete   = "group_profile_delete"
	toolConsoleChnDelete   = "channel_profile_delete"
	toolConsoleKVRowDel    = "kv_row_delete"

	consoleActionTTL     = 10 * time.Minute
	consoleActionMax     = 40
	consoleWriteAuditGrp = "console"
)

// ConsoleAction 待管理员确认的写操作。
type ConsoleAction struct {
	ID     string `json:"id"`
	Tool   string `json:"tool"`
	Title  string `json:"title"`
	Detail string `json:"detail"`
}

// consoleAction 服务端保存的待确认操作（含原始参数，确认后重新执行）。
type consoleAction struct {
	ID        string
	SessionID string
	Tool      string
	Title     string
	Detail    string
	Args      string
	at        time.Time
}

// consoleWriteEnabled 是否声明写入工具（工具总开关关闭时不会走到这里）。
func (s *Service) consoleWriteEnabled() bool { return true }

// consoleWriteTools 写入工具声明。描述中明确「需要确认」，引导模型先问清对象再调用。
func consoleWriteTools() []Tool {
	return []Tool{
		{
			Type: "function",
			Function: ToolSchema{
				Name: toolConsoleKVWrite,
				Description: "写入或更新自定义数据表（KV）中的一行。调用后不会立即生效，会向管理员展示确认卡片，" +
					"确认后才执行。参数需包含表名、行 key 和数据对象；不确定表结构时先用 query_database 查看。",
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"table":  map[string]any{"type": "string", "description": "自定义数据表名称"},
						"key":    map[string]any{"type": "string", "description": "行 key（唯一标识）"},
						"data":   map[string]any{"type": "object", "description": "要写入的字段键值对"},
						"bot_id": map[string]any{"type": "string", "description": "机器人账号 id；共享表可留空"},
					},
					"required": []string{"table", "key", "data"},
				},
			},
		},
		{
			Type: "function",
			Function: ToolSchema{
				Name: toolConsoleKVTableSave,
				Description: "创建或修改「自定义数据」数据表（规则里 db 动作写入/读取的就是这些表）。不传 id 表示新建。" +
					"调用后不会立即生效，会向管理员展示确认卡片。fields 是字段定义数组，每项 " +
					"{\"name\":\"字段名\",\"type\":\"string|int|float|bool|json\",\"length\":0,\"default\":\"\"}；" +
					"字段名只能是字母数字下划线。规则动作要写入数据前，若表不存在必须先调用本工具建表。",
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"id":        map[string]any{"type": "integer", "description": "表 id；省略或 0 表示新建"},
						"name":      map[string]any{"type": "string", "description": "表名（字母数字下划线，字母或下划线开头）"},
						"is_global": map[string]any{"type": "boolean", "description": "是否跨机器人账号共享，默认 false（按账号隔离）"},
						"remark":    map[string]any{"type": "string", "description": "备注"},
						"fields": map[string]any{
							"type":        "array",
							"description": "字段定义数组，至少一个",
							"items": map[string]any{
								"type": "object",
								"properties": map[string]any{
									"name":    map[string]any{"type": "string", "description": "字段名"},
									"type":    map[string]any{"type": "string", "enum": []string{"string", "int", "float", "bool", "json"}, "description": "字段类型"},
									"length":  map[string]any{"type": "integer", "description": "string 长度上限，0 表示不限"},
									"default": map[string]any{"type": "string", "description": "默认值，可空"},
								},
								"required": []string{"name", "type"},
							},
						},
					},
					"required": []string{"name", "fields"},
				},
			},
		},
		{
			Type: "function",
			Function: ToolSchema{
				Name: toolConsoleRuleToggle,
				Description: "启用或停用一条规则。调用后不会立即生效，会向管理员展示确认卡片。" +
					"优先使用 rule_id；只有名称确定唯一时才用 rule_name。请先用 rule_search 确认目标。",
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"rule_id":   map[string]any{"type": "integer", "description": "规则 id"},
						"rule_name": map[string]any{"type": "string", "description": "规则名称（名称唯一时才可用）"},
						"enabled":   map[string]any{"type": "boolean", "description": "true=启用，false=停用"},
					},
					"required": []string{"enabled"},
				},
			},
		},
		{
			Type: "function",
			Function: ToolSchema{
				Name: toolConsoleTaskToggle,
				Description: "启用或停用一条定时任务。调用后不会立即生效，会向管理员展示确认卡片。" +
					"请先用 task_search 确认任务 id。",
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"task_id": map[string]any{"type": "integer", "description": "定时任务 id"},
						"enabled": map[string]any{"type": "boolean", "description": "true=启用，false=停用"},
					},
					"required": []string{"task_id", "enabled"},
				},
			},
		},
		{
			Type: "function",
			Function: ToolSchema{
				Name: toolConsoleRuleSave,
				Description: "创建或更新一条规则（含多个动作）。不传 id 表示新建，传 id 表示更新。" +
					"调用后不会立即生效，会向管理员展示确认卡片。actions 是动作数组，每项形如 " +
					"{\"type\":\"reply_text\",\"params\":{\"text\":\"回复内容\"}}；常用类型：reply_text（纯文本）、" +
					"reply_media（图片/语音/富文本）、reply_buttons（按钮）、reply_card（卡片）、delay（延时）、" +
					"http_request（请求）、if/switch（分支）、db/db_set/db_get/db_query/db_incr（自定义数据）、" +
					"group_manage（群管理）、recall（撤回）。" +
					"按钮必须用 reply_buttons，图片/@/表情/文件等必须用 reply_media，禁止把 [btn:...]、[img:...] 写进 reply_text；" +
					"数据表读取单行用 db_get（key 必填，通常 {event.user_id}），读多行/排行榜用 db_query（order/desc/limit），" +
					"整行覆盖用 db_set（data 为 JSON 对象字符串），积分/经验等数值累加必须用 db_incr" +
					"（fields 为 [{\"name\":\"字段\",\"value\":增量}]，不存在 {kv.*} 变量）；" +
					"不确定动作参数时先调用 rule_action_schema。" +
					"match_type 支持 any/exact/prefix/contains/regex/button 等；变量可写 {user.nickname}、{msg.content}。" +
					"不传 scope 时按 bot_id 是否为空推断 account/shared。",
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"id":            map[string]any{"type": "integer", "description": "规则 id；省略或 0 表示新建"},
						"name":          map[string]any{"type": "string", "description": "规则名称（新建必填）"},
						"bot_id":        map[string]any{"type": "string", "description": "机器人账号 id，空表示共享规则"},
						"scope":         map[string]any{"type": "string", "enum": []string{"shared", "account"}, "description": "归属，可空"},
						"collection_id": map[string]any{"type": "integer", "description": "所属规则合集 id，0 表示未分类"},
						"group":         map[string]any{"type": "string", "description": "限定群号，空表示全部群"},
						"match_type":    map[string]any{"type": "string", "description": "匹配方式：any/exact/prefix/contains/regex/button 等"},
						"pattern":       map[string]any{"type": "string", "description": "匹配内容（exact/prefix/contains 等必填）"},
						"scene":         map[string]any{"type": "string", "description": "限定场景：空/group/c2c/channel/guild"},
						"need_at":       map[string]any{"type": "boolean", "description": "是否需要 @机器人"},
						"priority":      map[string]any{"type": "integer", "description": "优先级，大者优先"},
						"reply_policy":  map[string]any{"type": "string", "description": "回复策略：always/silent/probability"},
						"probability":   map[string]any{"type": "integer", "description": "probability 策略下的百分比 0-100"},
						"shadow":        map[string]any{"type": "boolean", "description": "影子模式：只记录不发送"},
						"enabled":       map[string]any{"type": "boolean", "description": "是否启用，新建默认启用"},
						"actions": map[string]any{
							"type":        "array",
							"description": "动作数组，按顺序执行",
							"items": map[string]any{
								"type": "object",
								"properties": map[string]any{
									"type":   map[string]any{"type": "string", "description": "动作类型"},
									"params": map[string]any{"type": "object", "description": "动作参数"},
								},
								"required": []string{"type"},
							},
						},
					},
				},
			},
		},
		{
			Type: "function",
			Function: ToolSchema{
				Name: toolConsoleCollSave,
				Description: "创建或更新规则合集（规则分类，停用合集即停用其下全部规则）。不传 id 表示新建。" +
					"调用后不会立即生效，会向管理员展示确认卡片。",
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"id":      map[string]any{"type": "integer", "description": "合集 id；省略或 0 表示新建"},
						"name":    map[string]any{"type": "string", "description": "合集名称（新建必填）"},
						"bot_id":  map[string]any{"type": "string", "description": "机器人账号 id，空表示共享合集"},
						"scope":   map[string]any{"type": "string", "description": "归属：shared/account，可空"},
						"remark":  map[string]any{"type": "string", "description": "备注"},
						"sort":    map[string]any{"type": "integer", "description": "排序值，小者在前"},
						"enabled": map[string]any{"type": "boolean", "description": "是否启用，新建默认启用"},
					},
					"required": []string{"name"},
				},
			},
		},
		{
			Type: "function",
			Function: ToolSchema{
				Name: toolConsoleGroupSync,
				Description: "从平台同步某个群的基本信息（群名称、简介、标签、成员数）到本地群档案。" +
					"仅官方 QQ 开放平台通道支持，需要群与机器人有权限。调用后不会立即生效，会向管理员展示确认卡片。" +
					"需要 bot_id 与群号 group_id，可先用 group_list 确认。",
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"bot_id":   map[string]any{"type": "string", "description": "机器人账号 id"},
						"group_id": map[string]any{"type": "string", "description": "群号"},
					},
					"required": []string{"bot_id", "group_id"},
				},
			},
		},
		{
			Type: "function",
			Function: ToolSchema{
				Name: toolConsoleRuleDelete,
				Description: "删除一条规则，不可恢复（可通过检查点回滚）。调用后不会立即生效，会向管理员展示确认卡片。" +
					"优先使用 rule_id；只有名称唯一时才用 rule_name。请先用 rule_search / rule_detail 确认目标，并告知用户影响范围。",
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"rule_id":   map[string]any{"type": "integer", "description": "规则 id"},
						"rule_name": map[string]any{"type": "string", "description": "规则名称（需唯一）"},
					},
				},
			},
		},
		{
			Type: "function",
			Function: ToolSchema{
				Name: toolConsoleCollDelete,
				Description: "删除一个规则合集，不可恢复（可通过检查点回滚）。其下规则会回到「未分类」，规则本身不会被删除。" +
					"调用后不会立即生效，会向管理员展示确认卡片。优先使用 collection_id；名称唯一时才用 collection_name。" +
					"请先确认该合集下的规则数量并告知用户。",
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"collection_id":   map[string]any{"type": "integer", "description": "合集 id"},
						"collection_name": map[string]any{"type": "string", "description": "合集名称（需唯一）"},
					},
				},
			},
		},
		{
			Type: "function",
			Function: ToolSchema{
				Name: toolConsoleTaskDelete,
				Description: "删除一条定时任务，不可恢复（可通过检查点回滚）。调用后不会立即生效，会向管理员展示确认卡片。" +
					"请先用 task_search / task_detail 确认 task_id 与影响。",
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"task_id": map[string]any{"type": "integer", "description": "定时任务 id"},
					},
					"required": []string{"task_id"},
				},
			},
		},
		{
			Type: "function",
			Function: ToolSchema{
				Name: toolConsoleUserDelete,
				Description: "删除一条用户档案（连带其群成员档案），不可恢复（可通过检查点回滚）。调用后不会立即生效，会向管理员展示确认卡片。" +
					"参数 id 是用户档案记录 id，请先用 user_search 查到。",
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"id": map[string]any{"type": "integer", "description": "用户档案记录 id"},
					},
					"required": []string{"id"},
				},
			},
		},
		{
			Type: "function",
			Function: ToolSchema{
				Name: toolConsoleGrpDelete,
				Description: "删除一条本地群档案，不可恢复（可通过检查点回滚）。不会解散或退出平台群，只删本地记录。" +
					"调用后不会立即生效，会向管理员展示确认卡片。参数 id 是群档案记录 id，先用 group_list 查到。",
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"id": map[string]any{"type": "integer", "description": "群档案记录 id"},
					},
					"required": []string{"id"},
				},
			},
		},
		{
			Type: "function",
			Function: ToolSchema{
				Name: toolConsoleChnDelete,
				Description: "删除一条本地频道档案，不可恢复（可通过检查点回滚）。不会修改平台频道，只删本地记录。" +
					"调用后不会立即生效，会向管理员展示确认卡片。参数 id 是频道档案记录 id，先用 channel_search 查到。",
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"id": map[string]any{"type": "integer", "description": "频道档案记录 id"},
					},
					"required": []string{"id"},
				},
			},
		},
		{
			Type: "function",
			Function: ToolSchema{
				Name: toolConsoleKVRowDel,
				Description: "删除自定义数据表中的一行，不可恢复（可通过检查点回滚）。调用后不会立即生效，会向管理员展示确认卡片。" +
					"参数 row_id 是数据行记录 id，请先用 query_database 查看表数据确认 id。",
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"row_id": map[string]any{"type": "integer", "description": "数据行记录 id"},
					},
					"required": []string{"row_id"},
				},
			},
		},
		consoleMemoryWriteTool(),
	}
}

// isConsoleWrite 判断是否为需要二次确认的写工具。
func isConsoleWrite(name string) bool {
	switch name {
	case toolConsoleKVWrite, toolConsoleKVTableSave, toolConsoleRuleToggle, toolConsoleTaskToggle, toolConsoleRuleSave, toolConsoleCollSave,
		toolConsoleGroupSync, toolConsoleRuleDelete, toolConsoleCollDelete, toolConsoleTaskDelete,
		toolConsoleUserDelete, toolConsoleGrpDelete, toolConsoleChnDelete, toolConsoleKVRowDel,
		toolConsoleAPIWrite, toolConsoleMemorySave:
		return true
	}
	return false
}

func newConsoleActionID() string {
	buf := make([]byte, 8)
	if _, err := rand.Read(buf); err != nil {
		return fmt.Sprintf("a%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(buf)
}

// prepareConsoleAction 校验参数并登记待确认操作；校验失败返回错误让模型自行纠正。
func (s *Service) prepareConsoleAction(sessionID string, call ToolCall) (ConsoleAction, error) {
	name := strings.TrimSpace(call.Function.Name)
	args := strings.TrimSpace(call.Function.Arguments)
	act := ConsoleAction{ID: newConsoleActionID(), Tool: name}
	switch name {
	case toolConsoleKVWrite:
		var in struct {
			Table string         `json:"table"`
			Key   string         `json:"key"`
			Data  map[string]any `json:"data"`
			BotID string         `json:"bot_id"`
		}
		if err := decodeArgs(args, &in); err != nil {
			return act, errors.New("参数不是合法 JSON")
		}
		table := strings.TrimSpace(in.Table)
		key := strings.TrimSpace(in.Key)
		if table == "" || key == "" || len(in.Data) == 0 {
			return act, errors.New("需要提供 table、key 和非空的 data")
		}
		d := s.toolDeps()
		if d.KV == nil {
			return act, errors.New("自定义数据服务未就绪")
		}
		t, _, err := d.KV.TableByName(table)
		if err != nil || t == nil {
			return act, fmt.Errorf("数据表 %s 不存在", table)
		}
		act.Title = fmt.Sprintf("写入自定义数据 %s / %s", t.Name, key)
		fields := make([]string, 0, len(in.Data))
		for k, v := range in.Data {
			fields = append(fields, fmt.Sprintf("%s=%v", k, v))
		}
		act.Detail = "字段：" + clip(strings.Join(fields, "，"), 300)
		if strings.TrimSpace(in.BotID) != "" {
			act.Detail += "；账号：" + strings.TrimSpace(in.BotID)
		}
	case toolConsoleKVTableSave:
		in, err := decodeConsoleKVTableInput(args)
		if err != nil {
			return act, err
		}
		name := strings.TrimSpace(in.Name)
		if err := kvstore.ValidateTableDef(name, in.Fields); err != nil {
			return act, err
		}
		if d := s.toolDeps(); d.KV == nil {
			return act, errors.New("自定义数据服务未就绪")
		}
		if in.ID > 0 {
			var t model.KVTable
			if err := s.store.GORM().First(&t, "id = ?", in.ID).Error; err != nil {
				return act, fmt.Errorf("数据表 #%d 不存在", in.ID)
			}
			act.Title = fmt.Sprintf("修改数据表 #%d %s（%d 个字段）", t.ID, name, len(in.Fields))
			act.Detail = "修改字段定义后，已有数据行按新定义在写入时校验"
		} else {
			var dup int64
			if err := s.store.GORM().Model(&model.KVTable{}).Where("name = ?", name).Count(&dup).Error; err != nil {
				return act, err
			}
			if dup > 0 {
				return act, fmt.Errorf("数据表 %s 已存在；修改请传 id", name)
			}
			scope := "按账号隔离"
			if in.IsGlobal {
				scope = "跨账号共享"
			}
			act.Title = fmt.Sprintf("新建数据表 %s（%d 个字段）", name, len(in.Fields))
			act.Detail = scope + "；字段：" + consoleFieldNames(in.Fields)
		}
	case toolConsoleRuleToggle:
		var in struct {
			RuleID   uint64 `json:"rule_id"`
			RuleName string `json:"rule_name"`
			Enabled  *bool  `json:"enabled"`
		}
		if err := decodeArgs(args, &in); err != nil {
			return act, errors.New("参数不是合法 JSON")
		}
		if in.Enabled == nil {
			return act, errors.New("需要提供 enabled")
		}
		r, err := s.findConsoleRule(in.RuleID, in.RuleName)
		if err != nil {
			return act, err
		}
		act.Title = fmt.Sprintf("%s规则 #%d %s", toToggleVerb(*in.Enabled), r.ID, r.Name)
		act.Detail = "当前状态：" + enabledLabel(r.Enabled)
	case toolConsoleTaskToggle:
		var in struct {
			TaskID  uint64 `json:"task_id"`
			Enabled *bool  `json:"enabled"`
		}
		if err := decodeArgs(args, &in); err != nil {
			return act, errors.New("参数不是合法 JSON")
		}
		if in.TaskID == 0 || in.Enabled == nil {
			return act, errors.New("需要提供 task_id 和 enabled")
		}
		var t model.ScheduledTask
		if err := s.store.GORM().First(&t, "id = ?", in.TaskID).Error; err != nil {
			return act, fmt.Errorf("定时任务 #%d 不存在", in.TaskID)
		}
		act.Title = fmt.Sprintf("%s定时任务 #%d %s", toToggleVerb(*in.Enabled), t.ID, t.Name)
		act.Detail = fmt.Sprintf("当前状态：%s；cron：%s", enabledLabel(t.Enabled), t.Cron)
	case toolConsoleRuleSave:
		in, err := decodeConsoleRuleInput(args)
		if err != nil {
			return act, err
		}
		var existing *model.Rule
		if in.ID > 0 {
			var r model.Rule
			if err := s.store.GORM().First(&r, "id = ?", in.ID).Error; err != nil {
				return act, fmt.Errorf("规则 #%d 不存在", in.ID)
			}
			existing = &r
		}
		r, err := buildConsoleRule(existing, in)
		if err != nil {
			return act, err
		}
		if err := s.consoleCheckRuleTables(r); err != nil {
			return act, err
		}
		if r.ID > 0 {
			act.Title = fmt.Sprintf("更新规则 #%d %s", r.ID, r.Name)
		} else {
			act.Title = "创建规则 " + r.Name
		}
		act.Detail = consoleRuleSummary(r)
	case toolConsoleCollSave:
		in, err := decodeConsoleCollInput(args)
		if err != nil {
			return act, err
		}
		var existing *model.RuleCollection
		if in.ID > 0 {
			var c model.RuleCollection
			if err := s.store.GORM().First(&c, "id = ?", in.ID).Error; err != nil {
				return act, fmt.Errorf("规则合集 #%d 不存在", in.ID)
			}
			existing = &c
		}
		c, err := buildConsoleCollection(existing, in)
		if err != nil {
			return act, err
		}
		if c.ID > 0 {
			act.Title = fmt.Sprintf("更新规则合集 #%d %s", c.ID, c.Name)
		} else {
			act.Title = "创建规则合集 " + c.Name
		}
		act.Detail = fmt.Sprintf("归属：%s；状态：%s", consoleScopeLabel(c.Scope, c.BotID), enabledLabel(c.Enabled))
		if strings.TrimSpace(c.Remark) != "" {
			act.Detail += "；备注：" + clip(c.Remark, 120)
		}
	case toolConsoleRuleDelete:
		var in struct {
			RuleID   uint64 `json:"rule_id"`
			RuleName string `json:"rule_name"`
		}
		if err := decodeArgs(args, &in); err != nil {
			return act, errors.New("参数不是合法 JSON")
		}
		r, err := s.findConsoleRule(in.RuleID, in.RuleName)
		if err != nil {
			return act, err
		}
		act.Title = fmt.Sprintf("删除规则 #%d %s", r.ID, r.Name)
		act.Detail = "删除后不可恢复；" + consoleRuleSummary(r)
	case toolConsoleCollDelete:
		var in struct {
			CollectionID   uint64 `json:"collection_id"`
			CollectionName string `json:"collection_name"`
		}
		if err := decodeArgs(args, &in); err != nil {
			return act, errors.New("参数不是合法 JSON")
		}
		c, err := s.findConsoleCollection(in.CollectionID, in.CollectionName)
		if err != nil {
			return act, err
		}
		var n int64
		_ = s.store.GORM().Model(&model.Rule{}).Where("collection_id = ?", c.ID).Count(&n).Error
		act.Title = fmt.Sprintf("删除规则合集 #%d %s", c.ID, c.Name)
		act.Detail = fmt.Sprintf("删除后不可恢复；其下 %d 条规则将回到「未分类」", n)
	case toolConsoleTaskDelete:
		var in struct {
			TaskID uint64 `json:"task_id"`
		}
		if err := decodeArgs(args, &in); err != nil {
			return act, errors.New("参数不是合法 JSON")
		}
		if in.TaskID == 0 {
			return act, errors.New("需要提供 task_id")
		}
		var t model.ScheduledTask
		if err := s.store.GORM().First(&t, "id = ?", in.TaskID).Error; err != nil {
			return act, fmt.Errorf("定时任务 #%d 不存在", in.TaskID)
		}
		act.Title = fmt.Sprintf("删除定时任务 #%d %s", t.ID, t.Name)
		act.Detail = fmt.Sprintf("删除后不可恢复；cron：%s；状态：%s", t.Cron, enabledLabel(t.Enabled))
	case toolConsoleUserDelete:
		var in struct {
			ID uint64 `json:"id"`
		}
		if err := decodeArgs(args, &in); err != nil {
			return act, errors.New("参数不是合法 JSON")
		}
		var u model.User
		if err := s.store.GORM().First(&u, "id = ?", in.ID).Error; err != nil {
			return act, errors.New("用户档案不存在")
		}
		act.Title = fmt.Sprintf("删除用户档案 #%d %s", u.ID, orDash(u.Name))
		act.Detail = fmt.Sprintf("删除后不可恢复，并连带清理群成员档案；账号：%s；用户：%s", orDash(u.BotID), u.UserID)
	case toolConsoleGrpDelete:
		var in struct {
			ID uint64 `json:"id"`
		}
		if err := decodeArgs(args, &in); err != nil {
			return act, errors.New("参数不是合法 JSON")
		}
		var g model.GroupProfile
		if err := s.store.GORM().First(&g, "id = ?", in.ID).Error; err != nil {
			return act, errors.New("群档案不存在")
		}
		act.Title = fmt.Sprintf("删除群档案 #%d %s", g.ID, orDash(g.Name))
		act.Detail = fmt.Sprintf("仅删除本地档案，不影响平台群；群号：%s；成员数：%d", g.GroupID, g.MemberNum)
	case toolConsoleChnDelete:
		var in struct {
			ID uint64 `json:"id"`
		}
		if err := decodeArgs(args, &in); err != nil {
			return act, errors.New("参数不是合法 JSON")
		}
		var c model.Channel
		if err := s.store.GORM().First(&c, "id = ?", in.ID).Error; err != nil {
			return act, errors.New("频道档案不存在")
		}
		act.Title = fmt.Sprintf("删除频道档案 #%d %s", c.ID, orDash(c.Name))
		act.Detail = fmt.Sprintf("仅删除本地档案，不影响平台频道；频道：%s；服务器：%s", c.ChannelID, orDash(c.GuildID))
	case toolConsoleKVRowDel:
		var in struct {
			RowID uint64 `json:"row_id"`
		}
		if err := decodeArgs(args, &in); err != nil {
			return act, errors.New("参数不是合法 JSON")
		}
		var row model.KVRow
		if err := s.store.GORM().First(&row, "id = ?", in.RowID).Error; err != nil {
			return act, errors.New("数据行不存在")
		}
		act.Title = fmt.Sprintf("删除自定义数据行 #%d %s", row.ID, row.Key)
		act.Detail = fmt.Sprintf("删除后不可恢复；表 id：%d；账号：%s", row.TableID, orDash(row.BotID))
	case toolConsoleAPIWrite:
		m, p, _, err := decodeAdminWrite(args)
		if err != nil {
			return act, err
		}
		act.Title = fmt.Sprintf("调用后台接口 %s %s", m, p)
		act.Detail = "通用写操作，不提供自动回滚快照；请确认接口与参数无误"
	case toolConsoleGroupSync:
		var in struct {
			BotID   string `json:"bot_id"`
			GroupID string `json:"group_id"`
		}
		if err := decodeArgs(args, &in); err != nil {
			return act, errors.New("参数不是合法 JSON")
		}
		botID, groupID := strings.TrimSpace(in.BotID), strings.TrimSpace(in.GroupID)
		if botID == "" || groupID == "" {
			return act, errors.New("需要同时提供 bot_id 与 group_id")
		}
		var g model.GroupProfile
		if err := s.store.GORM().First(&g, "bot_id = ? AND group_id = ?", botID, groupID).Error; err != nil {
			return act, errors.New("本地没有该群档案，请先在群管理页同步群列表")
		}
		if d := s.toolDeps(); d.GroupInfo == nil {
			return act, errors.New("当前通道不支持读取群信息（仅 QQ 开放平台支持）")
		}
		act.Title = fmt.Sprintf("同步群信息 %s / %s", botID, groupID)
		act.Detail = "将从平台读取群名称、简介、标签与成员数并覆盖本地档案"
	case toolConsoleMemorySave:
		var in struct {
			Content string `json:"content"`
			Kind    string `json:"kind"`
		}
		if err := decodeArgs(args, &in); err != nil {
			return act, errors.New("参数不是合法 JSON")
		}
		content := strings.TrimSpace(in.Content)
		if content == "" {
			return act, errors.New("记忆内容不能为空")
		}
		if sensitiveContent(content) {
			return act, errors.New("该内容可能包含敏感信息，已拒绝记住")
		}
		act.Title = "记住：" + clip(content, 60)
		act.Detail = "将写入后台助手长期记忆，后续对话自动召回"
	default:
		return act, errors.New("不支持的写操作")
	}

	s.consoleMu.Lock()
	defer s.consoleMu.Unlock()
	now := time.Now()
	if s.consoleActions == nil {
		s.consoleActions = make(map[string]*consoleAction)
	}
	for id, a := range s.consoleActions {
		if now.Sub(a.at) > consoleActionTTL {
			delete(s.consoleActions, id)
		}
	}
	if len(s.consoleActions) >= consoleActionMax {
		var oldestID string
		var oldest time.Time
		for id, a := range s.consoleActions {
			if oldestID == "" || a.at.Before(oldest) {
				oldestID, oldest = id, a.at
			}
		}
		if oldestID != "" {
			delete(s.consoleActions, oldestID)
		}
	}
	s.consoleActions[act.ID] = &consoleAction{
		ID: act.ID, SessionID: sessionID, Tool: name,
		Title: act.Title, Detail: act.Detail, Args: args, at: now,
	}
	return act, nil
}

func toToggleVerb(on bool) string {
	if on {
		return "启用"
	}
	return "停用"
}

// takeConsoleAction 取出待确认操作（校验会话归属与有效期）。
func (s *Service) takeConsoleAction(sessionID, actionID string) (*consoleAction, error) {
	s.consoleMu.Lock()
	defer s.consoleMu.Unlock()
	act := s.consoleActions[actionID]
	if act == nil {
		return nil, errors.New("操作不存在或已处理")
	}
	if act.SessionID != sessionID {
		return nil, errors.New("无权操作该请求")
	}
	if time.Since(act.at) > consoleActionTTL {
		delete(s.consoleActions, actionID)
		return nil, errors.New("操作已过期，请重新发起")
	}
	delete(s.consoleActions, actionID)
	return act, nil
}

// ConsoleConfirm 处理管理员的确认/取消。确认时执行写操作并返回结果文案。
func (s *Service) ConsoleConfirm(ctx context.Context, sessionID, actionID string, approve bool) (string, error) {
	return s.ConsoleConfirmBatch(ctx, sessionID, []string{actionID}, approve)
}

// ConsoleConfirmBatch 批量确认：一次取出一组操作，确认时在同一事务内执行。
func (s *Service) ConsoleConfirmBatch(ctx context.Context, sessionID string, actionIDs []string, approve bool) (string, error) {
	turns := defaultConsoleHistory
	if st, serr := s.ConsoleSettings(); serr == nil {
		turns = st.HistoryTurns
	}
	acts := make([]*consoleAction, 0, len(actionIDs))
	for _, id := range actionIDs {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		act, err := s.takeConsoleAction(sessionID, id)
		if err != nil {
			if len(actionIDs) == 1 {
				return "", err
			}
			continue
		}
		acts = append(acts, act)
	}
	if len(acts) == 0 {
		return "", errors.New("没有可处理的操作（可能已过期）")
	}
	titles := make([]string, 0, len(acts))
	for _, act := range acts {
		titles = append(titles, act.Title)
	}
	summary := strings.Join(titles, "；")
	if !approve {
		reply := "已取消：" + summary
		s.saveConsoleHistory(sessionID, "确认执行："+summary, reply, turns)
		return reply, nil
	}
	reply, err := s.execConsoleWrites(ctx, acts)
	if err != nil {
		reply = "执行失败：" + err.Error()
		s.saveConsoleHistory(sessionID, "确认执行："+summary, reply, turns)
		return reply, nil
	}
	s.saveConsoleHistory(sessionID, "确认执行："+summary, reply, turns)
	return reply, nil
}

// execConsoleWrite 执行单个已确认的写操作：写前记录检查点，失败自动回滚本人刚做的改动。
func (s *Service) execConsoleWrite(ctx context.Context, act *consoleAction) (string, error) {
	return s.execConsoleWrites(ctx, []*consoleAction{act})
}

// execConsoleWrites 批量执行写操作：同一事务内顺序执行，全部成功后统一重载规则。
func (s *Service) execConsoleWrites(ctx context.Context, acts []*consoleAction) (string, error) {
	if len(acts) == 0 {
		return "", errors.New("没有可执行的操作")
	}
	st, _ := s.ConsoleSettings()
	type prepared struct {
		act *consoleAction
		cp  consoleSnapshot
	}
	list := make([]prepared, 0, len(acts))
	for _, act := range acts {
		cp := consoleSnapshot{}
		if st.Checkpoint {
			cp = s.consoleSnapshotBefore(act)
		}
		list = append(list, prepared{act: act, cp: cp})
	}
	var replies []string
	err := s.store.GORM().Transaction(func(tx *gorm.DB) error {
		for _, item := range list {
			reply, xerr := s.execConsoleWriteDB(ctx, tx, item.act)
			if xerr != nil {
				return fmt.Errorf("%s：%w", item.act.Title, xerr)
			}
			replies = append(replies, reply)
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	if st.Checkpoint {
		for _, item := range list {
			s.consoleSaveCheckpoint(item.act, item.cp)
		}
	}
	for i, item := range list {
		detail := ""
		if i < len(replies) {
			detail = replies[i]
		}
		s.auditConsoleWrite(item.act.Tool, item.act.Title, detail)
	}
	if d := s.toolDeps(); d.ReloadRules != nil {
		if err := d.ReloadRules(); err != nil {
			return strings.Join(replies, "；"), fmt.Errorf("操作已完成，但重新加载规则失败：%w", err)
		}
	}
	for _, item := range list {
		if item.act.Tool == toolConsoleTaskToggle || item.act.Tool == toolConsoleTaskDelete {
			var in struct {
				TaskID uint64 `json:"task_id"`
			}
			if decodeArgs(item.act.Args, &in) == nil && in.TaskID > 0 {
				if d := s.toolDeps(); d.ReloadTask != nil {
					d.ReloadTask(in.TaskID)
				}
			}
		}
	}
	return strings.Join(replies, "；"), nil
}

// execConsoleWriteDB 在给定事务内执行写操作。
func (s *Service) execConsoleWriteDB(ctx context.Context, db *gorm.DB, act *consoleAction) (string, error) {
	switch act.Tool {
	case toolConsoleMemorySave:
		var in struct {
			Content string `json:"content"`
			Kind    string `json:"kind"`
		}
		if err := decodeArgs(act.Args, &in); err != nil {
			return "", err
		}
		return s.execConsoleMemoryWrite(act.SessionID, in.Content, in.Kind)
	case toolConsoleKVWrite:
		var in struct {
			Table string         `json:"table"`
			Key   string         `json:"key"`
			Data  map[string]any `json:"data"`
			BotID string         `json:"bot_id"`
		}
		if err := decodeArgs(act.Args, &in); err != nil {
			return "", err
		}
		d := s.toolDeps()
		if d.KV == nil {
			return "", errors.New("自定义数据服务未就绪")
		}
		t, _, err := d.KV.TableByName(strings.TrimSpace(in.Table))
		if err != nil || t == nil {
			return "", fmt.Errorf("数据表 %s 不存在", in.Table)
		}
		if _, err := d.KV.UpsertRow(t.ID, strings.TrimSpace(in.BotID), strings.TrimSpace(in.Key), in.Data); err != nil {
			return "", err
		}
		return fmt.Sprintf("已写入自定义数据表 %s：%s", t.Name, in.Key), nil
	case toolConsoleKVTableSave:
		in, err := decodeConsoleKVTableInput(act.Args)
		if err != nil {
			return "", err
		}
		d := s.toolDeps()
		if d.KV == nil {
			return "", errors.New("自定义数据服务未就绪")
		}
		if in.ID > 0 {
			t, err := d.KV.UpdateTx(db, in.ID, in.Name, in.IsGlobal, in.Remark, in.Fields)
			if err != nil {
				return "", err
			}
			return fmt.Sprintf("已修改数据表 #%d %s（%d 个字段）", t.ID, t.Name, len(in.Fields)), nil
		}
		t, err := d.KV.CreateTx(db, in.Name, in.IsGlobal, in.Remark, in.Fields)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("已创建数据表 #%d %s（%d 个字段）", t.ID, t.Name, len(in.Fields)), nil
	case toolConsoleRuleToggle:
		var in struct {
			RuleID   uint64 `json:"rule_id"`
			RuleName string `json:"rule_name"`
			Enabled  bool   `json:"enabled"`
		}
		if err := decodeArgs(act.Args, &in); err != nil {
			return "", err
		}
		r, err := findRuleOn(db, in.RuleID, in.RuleName)
		if err != nil {
			return "", err
		}
		if err := db.Model(&model.Rule{}).Where("id = ?", r.ID).Update("enabled", in.Enabled).Error; err != nil {
			return "", err
		}
		return fmt.Sprintf("规则 #%d %s 已%s", r.ID, r.Name, toToggleVerb(in.Enabled)), nil
	case toolConsoleTaskToggle:
		var in struct {
			TaskID  uint64 `json:"task_id"`
			Enabled bool   `json:"enabled"`
		}
		if err := decodeArgs(act.Args, &in); err != nil {
			return "", err
		}
		var t model.ScheduledTask
		if err := db.First(&t, "id = ?", in.TaskID).Error; err != nil {
			return "", fmt.Errorf("定时任务 #%d 不存在", in.TaskID)
		}
		if err := db.Model(&model.ScheduledTask{}).Where("id = ?", t.ID).Update("enabled", in.Enabled).Error; err != nil {
			return "", err
		}
		return fmt.Sprintf("定时任务 #%d %s 已%s", t.ID, t.Name, toToggleVerb(in.Enabled)), nil
	case toolConsoleRuleSave:
		in, err := decodeConsoleRuleInput(act.Args)
		if err != nil {
			return "", err
		}
		var existing *model.Rule
		if in.ID > 0 {
			var r model.Rule
			if err := db.First(&r, "id = ?", in.ID).Error; err != nil {
				return "", fmt.Errorf("规则 #%d 不存在", in.ID)
			}
			existing = &r
		}
		r, err := buildConsoleRule(existing, in)
		if err != nil {
			return "", err
		}
		if r.ID == 0 {
			if err := db.Create(r).Error; err != nil {
				return "", err
			}
		} else {
			updates := map[string]any{
				"bot_id": r.BotID, "scope": r.Scope, "collection_id": r.CollectionID,
				"group": r.Group, "name": r.Name,
				"match_type": r.MatchType, "pattern": r.Pattern, "priority": r.Priority,
				"scene": r.Scene, "need_at": r.NeedAt,
				"conditions_json": r.ConditionsJSON, "actions_json": r.ActionsJSON,
				"reply_policy": r.ReplyPolicy, "probability": r.Probability,
				"shadow": r.Shadow, "enabled": r.Enabled,
			}
			if err := db.Model(&model.Rule{}).Where("id = ?", r.ID).Updates(updates).Error; err != nil {
				return "", err
			}
		}
		verb := "已创建"
		if existing != nil {
			verb = "已更新"
		}
		return fmt.Sprintf("%s规则 #%d %s（%d 个动作）", verb, r.ID, r.Name, len(in.Actions)), nil
	case toolConsoleCollSave:
		in, err := decodeConsoleCollInput(act.Args)
		if err != nil {
			return "", err
		}
		var existing *model.RuleCollection
		if in.ID > 0 {
			var c model.RuleCollection
			if err := db.First(&c, "id = ?", in.ID).Error; err != nil {
				return "", fmt.Errorf("规则合集 #%d 不存在", in.ID)
			}
			existing = &c
		}
		c, err := buildConsoleCollection(existing, in)
		if err != nil {
			return "", err
		}
		if c.ID == 0 {
			if err := db.Create(c).Error; err != nil {
				return "", err
			}
		} else {
			updates := map[string]any{
				"bot_id": c.BotID, "scope": c.Scope, "name": c.Name,
				"remark": c.Remark, "sort": c.Sort, "enabled": c.Enabled,
			}
			if err := db.Model(&model.RuleCollection{}).Where("id = ?", c.ID).Updates(updates).Error; err != nil {
				return "", err
			}
		}
		verb := "已创建"
		if existing != nil {
			verb = "已更新"
		}
		return fmt.Sprintf("%s规则合集 #%d %s", verb, c.ID, c.Name), nil
	case toolConsoleRuleDelete:
		var in struct {
			RuleID   uint64 `json:"rule_id"`
			RuleName string `json:"rule_name"`
		}
		if err := decodeArgs(act.Args, &in); err != nil {
			return "", err
		}
		r, err := findRuleOn(db, in.RuleID, in.RuleName)
		if err != nil {
			return "", err
		}
		if err := db.Delete(&model.Rule{}, "id = ?", r.ID).Error; err != nil {
			return "", err
		}
		return fmt.Sprintf("已删除规则 #%d %s", r.ID, r.Name), nil
	case toolConsoleCollDelete:
		var in struct {
			CollectionID   uint64 `json:"collection_id"`
			CollectionName string `json:"collection_name"`
		}
		if err := decodeArgs(act.Args, &in); err != nil {
			return "", err
		}
		c, err := findCollectionOn(db, in.CollectionID, in.CollectionName)
		if err != nil {
			return "", err
		}
		if err := db.Model(&model.Rule{}).Where("collection_id = ?", c.ID).
			Update("collection_id", 0).Error; err != nil {
			return "", err
		}
		if err := db.Delete(&model.RuleCollection{}, "id = ?", c.ID).Error; err != nil {
			return "", err
		}
		return fmt.Sprintf("已删除规则合集 #%d %s，其下规则已回到未分类", c.ID, c.Name), nil
	case toolConsoleTaskDelete:
		var in struct {
			TaskID uint64 `json:"task_id"`
		}
		if err := decodeArgs(act.Args, &in); err != nil {
			return "", err
		}
		var t model.ScheduledTask
		if err := db.First(&t, "id = ?", in.TaskID).Error; err != nil {
			return "", fmt.Errorf("定时任务 #%d 不存在", in.TaskID)
		}
		if err := db.Delete(&model.ScheduledTask{}, "id = ?", t.ID).Error; err != nil {
			return "", err
		}
		if err := db.Where("task_id = ?", t.ID).Delete(&model.TaskRun{}).Error; err != nil {
			return "", err
		}
		return fmt.Sprintf("已删除定时任务 #%d %s", t.ID, t.Name), nil
	case toolConsoleUserDelete:
		var in struct {
			ID uint64 `json:"id"`
		}
		if err := decodeArgs(act.Args, &in); err != nil {
			return "", err
		}
		var u model.User
		if err := db.First(&u, "id = ?", in.ID).Error; err != nil {
			return "", errors.New("用户档案不存在")
		}
		if err := db.Where("bot_id = ? AND user_id = ?", u.BotID, u.UserID).
			Delete(&model.GroupMember{}).Error; err != nil {
			return "", err
		}
		if err := db.Delete(&model.User{}, "id = ?", u.ID).Error; err != nil {
			return "", err
		}
		return fmt.Sprintf("已删除用户档案 #%d %s（连带群成员档案）", u.ID, orDash(u.Name)), nil
	case toolConsoleGrpDelete:
		var in struct {
			ID uint64 `json:"id"`
		}
		if err := decodeArgs(act.Args, &in); err != nil {
			return "", err
		}
		var g model.GroupProfile
		if err := db.First(&g, "id = ?", in.ID).Error; err != nil {
			return "", errors.New("群档案不存在")
		}
		if err := db.Delete(&model.GroupProfile{}, "id = ?", g.ID).Error; err != nil {
			return "", err
		}
		return fmt.Sprintf("已删除群档案 #%d %s", g.ID, orDash(g.Name)), nil
	case toolConsoleChnDelete:
		var in struct {
			ID uint64 `json:"id"`
		}
		if err := decodeArgs(act.Args, &in); err != nil {
			return "", err
		}
		var c model.Channel
		if err := db.First(&c, "id = ?", in.ID).Error; err != nil {
			return "", errors.New("频道档案不存在")
		}
		if err := db.Delete(&model.Channel{}, "id = ?", c.ID).Error; err != nil {
			return "", err
		}
		return fmt.Sprintf("已删除频道档案 #%d %s", c.ID, orDash(c.Name)), nil
	case toolConsoleKVRowDel:
		var in struct {
			RowID uint64 `json:"row_id"`
		}
		if err := decodeArgs(act.Args, &in); err != nil {
			return "", err
		}
		var row model.KVRow
		if err := db.First(&row, "id = ?", in.RowID).Error; err != nil {
			return "", errors.New("数据行不存在")
		}
		if err := db.Delete(&model.KVRow{}, "id = ?", row.ID).Error; err != nil {
			return "", err
		}
		return fmt.Sprintf("已删除数据行 #%d %s", row.ID, row.Key), nil
	case toolConsoleAPIWrite:
		m, p, body, err := decodeAdminWrite(act.Args)
		if err != nil {
			return "", err
		}
		call := s.toolDeps().AdminCall
		if call == nil {
			return "", errors.New("后台接口桥未启用")
		}
		code, resp, err := call(ctx, m, p, body)
		if err != nil {
			return "", err
		}
		if code >= 400 {
			return "", fmt.Errorf("后台接口返回 %d：%s", code, clip(strings.TrimSpace(string(resp)), 600))
		}
		out := strings.TrimSpace(string(resp))
		if out != "" {
			out = "：" + clip(out, 800)
		}
		return fmt.Sprintf("%s %s 执行成功（%d）%s", m, p, code, out), nil
	case toolConsoleGroupSync:
		var in struct {
			BotID   string `json:"bot_id"`
			GroupID string `json:"group_id"`
		}
		if err := decodeArgs(act.Args, &in); err != nil {
			return "", err
		}
		botID, groupID := strings.TrimSpace(in.BotID), strings.TrimSpace(in.GroupID)
		d := s.toolDeps()
		if d.GroupInfo == nil {
			return "", errors.New("当前通道不支持读取群信息（仅 QQ 开放平台支持）")
		}
		var g model.GroupProfile
		if err := db.First(&g, "bot_id = ? AND group_id = ?", botID, groupID).Error; err != nil {
			return "", errors.New("本地没有该群档案")
		}
		prov, err := d.GroupInfo(botID)
		if err != nil {
			return "", fmt.Errorf("账号 %s 不可用：%v", botID, err)
		}
		syncCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		info, err := prov.GroupInfo(syncCtx, groupID)
		if err != nil {
			return "", fmt.Errorf("平台返回错误：%v", err)
		}
		updates := map[string]any{
			"memo": info.Memo, "class_text": info.ClassText,
			"tags": strings.Join(info.Tags, ","), "member_num": info.MemberNum,
			"info_synced_at": time.Now(),
		}
		if info.Name != "" {
			updates["name"] = info.Name
		}
		if err := db.Model(&model.GroupProfile{}).Where("id = ?", g.ID).Updates(updates).Error; err != nil {
			return "", err
		}
		return fmt.Sprintf("已同步群 %s 信息（成员 %d，名称 %s）", groupID, info.MemberNum, orDash(info.Name)), nil
	}
	return "", errors.New("不支持的写操作")
}

// findConsoleRule 按 id 或唯一名称定位规则（事务外使用）。
func (s *Service) findConsoleRule(id uint64, name string) (*model.Rule, error) {
	return findRuleOn(s.store.GORM(), id, name)
}

// findConsoleCollection 按 id 或唯一名称定位规则合集（事务外使用）。
func (s *Service) findConsoleCollection(id uint64, name string) (*model.RuleCollection, error) {
	return findCollectionOn(s.store.GORM(), id, name)
}

// findRuleOn 在指定连接/事务上定位规则；名称支持唯一模糊匹配。
func findRuleOn(db *gorm.DB, id uint64, name string) (*model.Rule, error) {
	name = strings.TrimSpace(name)
	if id == 0 && name == "" {
		return nil, errors.New("需要提供 rule_id 或 rule_name")
	}
	var r model.Rule
	if id > 0 {
		if err := db.First(&r, "id = ?", id).Error; err != nil {
			return nil, fmt.Errorf("规则 #%d 不存在", id)
		}
		return &r, nil
	}
	var rows []model.Rule
	if err := db.Where("name = ?", name).Limit(3).Find(&rows).Error; err != nil {
		return nil, err
	}
	switch len(rows) {
	case 0:
		// 名称可能有空格 / 标点差异，退化为模糊匹配；唯一命中才采用，避免误删。
		var fuzzy []model.Rule
		if err := db.Where("name LIKE ?", "%"+name+"%").Limit(6).Find(&fuzzy).Error; err != nil {
			return nil, err
		}
		if len(fuzzy) == 1 {
			return &fuzzy[0], nil
		}
		if len(fuzzy) == 0 {
			return nil, fmt.Errorf("没有找到名称包含「%s」的规则，请先用 rule_search 查询", name)
		}
		var hints []string
		for i, r := range fuzzy {
			if i >= 5 {
				break
			}
			hints = append(hints, fmt.Sprintf("#%d %s", r.ID, r.Name))
		}
		return nil, fmt.Errorf("名称「%s」匹配到多条规则：%s；请改用 rule_id", name, strings.Join(hints, "、"))
	case 1:
		return &rows[0], nil
	default:
		return nil, fmt.Errorf("名称 %s 匹配到多条规则，请改用 rule_id", name)
	}
}

// findCollectionOn 在指定连接/事务上定位规则合集。
func findCollectionOn(db *gorm.DB, id uint64, name string) (*model.RuleCollection, error) {
	name = strings.TrimSpace(name)
	if id == 0 && name == "" {
		return nil, errors.New("需要提供 collection_id 或 collection_name")
	}
	var c model.RuleCollection
	if id > 0 {
		if err := db.First(&c, "id = ?", id).Error; err != nil {
			return nil, fmt.Errorf("规则合集 #%d 不存在", id)
		}
		return &c, nil
	}
	var rows []model.RuleCollection
	if err := db.Where("name = ?", name).Limit(3).Find(&rows).Error; err != nil {
		return nil, err
	}
	switch len(rows) {
	case 0:
		var fuzzy []model.RuleCollection
		if err := db.Where("name LIKE ?", "%"+name+"%").Limit(6).Find(&fuzzy).Error; err != nil {
			return nil, err
		}
		if len(fuzzy) == 1 {
			return &fuzzy[0], nil
		}
		if len(fuzzy) == 0 {
			return nil, fmt.Errorf("没有找到名称包含「%s」的规则合集", name)
		}
		return nil, fmt.Errorf("名称「%s」匹配到多个合集，请用 rule_collection_search 确认后改用 collection_id", name)
	case 1:
		return &rows[0], nil
	default:
		return nil, fmt.Errorf("名称 %s 匹配到多个规则合集，请改用 collection_id", name)
	}
}

// auditConsoleWrite 记录后台助手的写操作，便于追溯。
func (s *Service) auditConsoleWrite(tool, key, detail string) {
	if s.store == nil {
		return
	}
	_ = s.store.GORM().Create(&model.AuditLog{
		Group:     consoleWriteAuditGrp,
		Key:       key,
		Action:    tool,
		NewValue:  detail,
		Source:    SourceConsole,
		CreatedAt: time.Now(),
	}).Error
}

// ---- 规则 / 规则合集写入 ----

// consoleActionSpec 规则动作（与 actions.Spec 的 JSON 结构一致）。
type consoleActionSpec struct {
	Type   string         `json:"type"`
	Params map[string]any `json:"params,omitempty"`
}

type consoleRuleInput struct {
	ID           uint64              `json:"id"`
	BotID        string              `json:"bot_id"`
	Scope        string              `json:"scope"`
	CollectionID *uint64             `json:"collection_id"`
	Group        string              `json:"group"`
	Name         string              `json:"name"`
	MatchType    string              `json:"match_type"`
	Pattern      string              `json:"pattern"`
	Priority     *int                `json:"priority"`
	Scene        string              `json:"scene"`
	NeedAt       *bool               `json:"need_at"`
	Actions      []consoleActionSpec `json:"actions"`
	ReplyPolicy  string              `json:"reply_policy"`
	Probability  *int                `json:"probability"`
	Shadow       *bool               `json:"shadow"`
	Enabled      *bool               `json:"enabled"`
}

type consoleCollectionInput struct {
	ID      uint64 `json:"id"`
	BotID   string `json:"bot_id"`
	Scope   string `json:"scope"`
	Name    string `json:"name"`
	Remark  string `json:"remark"`
	Sort    *int   `json:"sort"`
	Enabled *bool  `json:"enabled"`
}

func decodeConsoleRuleInput(raw string) (consoleRuleInput, error) {
	var in consoleRuleInput
	if err := decodeArgs(raw, &in); err != nil {
		return in, errors.New("参数不是合法 JSON")
	}
	return in, nil
}

func decodeConsoleCollInput(raw string) (consoleCollectionInput, error) {
	var in consoleCollectionInput
	if err := decodeArgs(raw, &in); err != nil {
		return in, errors.New("参数不是合法 JSON")
	}
	return in, nil
}

// consoleKVTableInput 自定义数据表建表/改表参数。
type consoleKVTableInput struct {
	ID       uint64             `json:"id"`
	Name     string             `json:"name"`
	IsGlobal bool               `json:"is_global"`
	Remark   string             `json:"remark"`
	Fields   []kvstore.FieldDef `json:"fields"`
}

func decodeConsoleKVTableInput(raw string) (consoleKVTableInput, error) {
	var in consoleKVTableInput
	if err := decodeArgs(raw, &in); err != nil {
		return in, errors.New("参数不是合法 JSON")
	}
	if strings.TrimSpace(in.Name) == "" {
		return in, errors.New("需要提供表名 name")
	}
	if len(in.Fields) == 0 {
		return in, errors.New("需要提供字段定义 fields（至少一个）")
	}
	return in, nil
}

// consoleFieldNames 拼接字段名列表，用于确认卡片摘要。
func consoleFieldNames(fields []kvstore.FieldDef) string {
	names := make([]string, 0, len(fields))
	for _, f := range fields {
		names = append(names, f.Name+":"+f.Type)
	}
	return clip(strings.Join(names, "，"), 300)
}

var (
	consoleMatchTypes = map[string]bool{
		"any": true, "exact": true, "exact_ci": true, "in": true, "word": true,
		"prefix": true, "prefix_ci": true,
		"contains": true, "contains_ci": true, "not_contains": true,
		"regex": true, "button": true, "event": true,
	}
	consoleNeedPattern = map[string]bool{
		"exact": true, "exact_ci": true, "in": true, "word": true,
		"prefix": true, "prefix_ci": true,
		"contains": true, "contains_ci": true, "not_contains": true,
		"button": true,
	}
	consoleScenes      = map[string]bool{"": true, "group": true, "c2c": true, "channel": true, "guild": true}
	consoleReplyPolicy = map[string]bool{"": true, "always": true, "silent": true, "probability": true}
)

func normalizeConsoleMatchType(v string) string {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "equals", "equal", "eq", "is":
		return "exact"
	case "startswith", "starts_with", "starts", "start":
		return "prefix"
	case "contain", "has":
		return "contains"
	case "regexp":
		return "regex"
	}
	return strings.ToLower(strings.TrimSpace(v))
}

// buildConsoleRule 合并入参并做与后台一致的静态校验；existing 为空表示新建。
func buildConsoleRule(existing *model.Rule, in consoleRuleInput) (*model.Rule, error) {
	r := &model.Rule{}
	if existing != nil {
		*r = *existing
	}
	if in.ID > 0 {
		r.ID = in.ID
	}
	if v := strings.TrimSpace(in.Name); v != "" {
		r.Name = v
	}
	if r.Name == "" {
		return nil, errors.New("规则名称不能为空")
	}

	if v := strings.ToLower(strings.TrimSpace(in.Scope)); v != "" {
		r.Scope = v
	}
	if v := strings.TrimSpace(in.BotID); v != "" {
		r.BotID = v
	}
	if r.Scope == "" {
		if r.BotID != "" {
			r.Scope = "account"
		} else {
			r.Scope = "shared"
		}
	}
	if r.Scope != "account" && r.Scope != "shared" {
		return nil, errors.New("scope 只能是 account 或 shared")
	}
	if r.Scope == "shared" {
		r.BotID = ""
	} else if r.BotID == "" {
		return nil, errors.New("账号专属规则需要 bot_id")
	}

	if v := normalizeConsoleMatchType(in.MatchType); v != "" {
		r.MatchType = v
	}
	if r.MatchType == "" {
		r.MatchType = "any"
	}
	if !consoleMatchTypes[r.MatchType] {
		return nil, fmt.Errorf("不支持的匹配方式 %s", r.MatchType)
	}
	if v := strings.TrimSpace(in.Pattern); v != "" {
		r.Pattern = v
	}
	if consoleNeedPattern[r.MatchType] && strings.TrimSpace(r.Pattern) == "" {
		return nil, errors.New("该匹配方式需要填写匹配内容 pattern")
	}
	if r.MatchType == "regex" {
		if _, err := regexp.Compile(r.Pattern); err != nil {
			return nil, fmt.Errorf("正则表达式非法：%v", err)
		}
	}

	if v := strings.ToLower(strings.TrimSpace(in.Scene)); v != "" {
		r.Scene = v
	}
	if !consoleScenes[r.Scene] {
		return nil, fmt.Errorf("不支持的场景 %s", r.Scene)
	}
	if v := strings.ToLower(strings.TrimSpace(in.ReplyPolicy)); v != "" {
		r.ReplyPolicy = v
	}
	if r.ReplyPolicy == "" {
		r.ReplyPolicy = "always"
	}
	if !consoleReplyPolicy[r.ReplyPolicy] {
		return nil, fmt.Errorf("不支持的回复策略 %s", r.ReplyPolicy)
	}
	if r.ReplyPolicy == "probability" {
		if in.Probability != nil {
			r.Probability = *in.Probability
		}
		if r.Probability < 0 || r.Probability > 100 {
			return nil, errors.New("概率须在 0-100 之间")
		}
	}

	if in.CollectionID != nil {
		r.CollectionID = *in.CollectionID
	}
	if v := strings.TrimSpace(in.Group); v != "" {
		r.Group = v
	}
	if in.Priority != nil {
		r.Priority = *in.Priority
	}
	if in.NeedAt != nil {
		r.NeedAt = *in.NeedAt
	}
	if in.Shadow != nil {
		r.Shadow = *in.Shadow
	}
	if in.Enabled != nil {
		r.Enabled = *in.Enabled
	} else if existing == nil {
		r.Enabled = true
	}

	if len(in.Actions) > 0 {
		acts, err := normalizeConsoleActions(in.Actions)
		if err != nil {
			return nil, err
		}
		data, err := json.Marshal(acts)
		if err != nil {
			return nil, fmt.Errorf("动作序列化失败：%v", err)
		}
		r.ActionsJSON = string(data)
	} else if existing == nil {
		return nil, errors.New("新建规则至少需要一个动作 actions")
	}
	return r, nil
}

// buildConsoleCollection 合并规则合集入参并做校验。
func buildConsoleCollection(existing *model.RuleCollection, in consoleCollectionInput) (*model.RuleCollection, error) {
	c := &model.RuleCollection{}
	if existing != nil {
		*c = *existing
	}
	if in.ID > 0 {
		c.ID = in.ID
	}
	if v := strings.TrimSpace(in.Name); v != "" {
		c.Name = v
	}
	if c.Name == "" {
		return nil, errors.New("合集名称不能为空")
	}
	if v := strings.ToLower(strings.TrimSpace(in.Scope)); v != "" {
		c.Scope = v
	}
	if v := strings.TrimSpace(in.BotID); v != "" {
		c.BotID = v
	}
	if c.Scope == "" {
		if c.BotID != "" {
			c.Scope = "account"
		} else {
			c.Scope = "shared"
		}
	}
	if c.Scope != "account" && c.Scope != "shared" {
		return nil, errors.New("scope 只能是 account 或 shared")
	}
	if c.Scope == "shared" {
		c.BotID = ""
	} else if c.BotID == "" {
		return nil, errors.New("账号专属合集需要 bot_id")
	}
	if v := strings.TrimSpace(in.Remark); v != "" {
		c.Remark = v
	}
	if in.Sort != nil {
		c.Sort = *in.Sort
	}
	if in.Enabled != nil {
		c.Enabled = *in.Enabled
	} else if existing == nil {
		c.Enabled = true
	}
	return c, nil
}

// consoleCheckRuleTables 校验规则动作引用的自定义数据表是否存在（含同批待确认建表）。
// 避免规则保存成功但运行时因表不存在而报错。
func (s *Service) consoleCheckRuleTables(r *model.Rule) error {
	d := s.toolDeps()
	if d.KV == nil || strings.TrimSpace(r.ActionsJSON) == "" {
		return nil
	}
	var specs []consoleActionSpec
	if json.Unmarshal([]byte(r.ActionsJSON), &specs) != nil {
		return nil
	}
	seen := map[string]bool{}
	var missing []string
	// 表 → 已定义字段；字段校验只在表已存在时进行（同批待建表留给确认后）。
	defined := map[string]map[string]bool{}
	var unknown []string
	for _, sp := range specs {
		var table string
		switch sp.Type {
		case "db", "db_set", "db_get", "db_del", "db_query", "db_incr":
			table = strings.TrimSpace(fmt.Sprint(sp.Params["table"]))
		default:
			continue
		}
		if table == "" || table == "<nil>" {
			continue
		}
		if !seen[table] {
			seen[table] = true
			if _, fdefs, err := d.KV.TableByName(table); err != nil {
				if !s.consolePendingTableCreate(table) {
					missing = append(missing, table)
				}
			} else {
				names := make(map[string]bool, len(fdefs))
				for _, f := range fdefs {
					names[f.Name] = true
				}
				defined[table] = names
			}
		}
		if fields, ok := defined[table]; ok {
			for _, name := range consoleActionFieldNames(sp) {
				if strings.Contains(name, "{") || fields[name] {
					continue
				}
				unknown = append(unknown, fmt.Sprintf("%s.%s", table, name))
			}
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("规则引用了不存在的数据表 %s；请先调用 kv_table_save 建表（给出字段定义），再保存规则",
			strings.Join(missing, "、"))
	}
	if len(unknown) > 0 {
		return fmt.Errorf("数据表字段不存在：%s；请先用 query_database 查看表字段，或调整字段名后再保存",
			strings.Join(uniqueStrings(unknown), "、"))
	}
	return nil
}

// consoleActionFieldNames 提取动作里写到数据表的字段名（静态键，变量名跳过）。
func consoleActionFieldNames(sp consoleActionSpec) []string {
	var out []string
	switch sp.Type {
	case "db_set":
		var m map[string]any
		if s, ok := sp.Params["data"].(string); ok {
			_ = json.Unmarshal([]byte(s), &m)
		} else if mm, ok := sp.Params["data"].(map[string]any); ok {
			m = mm
		}
		for k := range m {
			out = append(out, k)
		}
		if d, err := consoleParamMap(sp.Params["defaults"]); err == nil {
			for k := range d {
				out = append(out, k)
			}
		}
	case "db_get":
		if d, err := consoleParamMap(sp.Params["defaults"]); err == nil {
			for k := range d {
				out = append(out, k)
			}
		}
	case "db_incr":
		switch t := sp.Params["fields"].(type) {
		case map[string]any:
			for k := range t {
				out = append(out, k)
			}
		case []any:
			for _, item := range t {
				if m, ok := item.(map[string]any); ok {
					if name := strings.TrimSpace(fmt.Sprint(m["name"])); name != "" {
						out = append(out, name)
					}
				}
			}
		}
		if d, err := consoleParamMap(sp.Params["defaults"]); err == nil {
			for k := range d {
				out = append(out, k)
			}
		}
	case "db":
		switch strings.ToLower(fmt.Sprint(sp.Params["op"])) {
		case "row_upsert":
			if list, ok := sp.Params["fields"].([]any); ok {
				for _, item := range list {
					if m, ok := item.(map[string]any); ok {
						if name := strings.TrimSpace(fmt.Sprint(m["name"])); name != "" {
							out = append(out, name)
						}
					}
				}
			}
		}
		if d, err := consoleParamMap(sp.Params["defaults"]); err == nil {
			for k := range d {
				out = append(out, k)
			}
		}
	}
	return out
}

// consoleParamMap 解析对象参数（JSON 字符串或直接 map）。
func consoleParamMap(v any) (map[string]any, error) {
	switch t := v.(type) {
	case nil:
		return nil, nil
	case map[string]any:
		return t, nil
	case string:
		if strings.TrimSpace(t) == "" {
			return nil, nil
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(t), &m); err != nil {
			return nil, err
		}
		return m, nil
	}
	return nil, errors.New("不是对象")
}

func uniqueStrings(in []string) []string {
	seen := make(map[string]bool, len(in))
	out := make([]string, 0, len(in))
	for _, s := range in {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

// consolePendingTableCreate 同批待确认操作中是否已包含该表的建表操作。
func (s *Service) consolePendingTableCreate(name string) bool {
	name = strings.TrimSpace(name)
	s.consoleMu.Lock()
	defer s.consoleMu.Unlock()
	for _, a := range s.consoleActions {
		if a == nil || a.Tool != toolConsoleKVTableSave {
			continue
		}
		in, err := decodeConsoleKVTableInput(a.Args)
		if err != nil {
			continue
		}
		if strings.TrimSpace(in.Name) == name {
			return true
		}
	}
	return false
}

// consoleRuleSummary 生成确认卡片上的规则摘要。
func consoleRuleSummary(r *model.Rule) string {
	parts := []string{"匹配：" + r.MatchType}
	if r.Pattern != "" {
		parts[0] += " " + clip(r.Pattern, 60)
	}
	var specs []consoleActionSpec
	if json.Unmarshal([]byte(r.ActionsJSON), &specs) == nil && len(specs) > 0 {
		names := make([]string, 0, len(specs))
		for _, a := range specs {
			names = append(names, a.Type)
		}
		parts = append(parts, "动作："+strings.Join(names, " → "))
	}
	parts = append(parts, "归属："+consoleScopeLabel(r.Scope, r.BotID), "状态："+enabledLabel(r.Enabled))
	return strings.Join(parts, "；")
}

// consoleScopeLabel 归属文案。
func consoleScopeLabel(scope, botID string) string {
	if scope == "account" || strings.TrimSpace(botID) != "" {
		return "账号 " + botID
	}
	return "共享"
}
