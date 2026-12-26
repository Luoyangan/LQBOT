package ai

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"

	"lqbot/internal/actions"
)

// 规则动作的静态校验与规范化。
// 模型经常把按钮、图片等富文本塞进 reply_text，或把数据表字段写成对象而不是
// spec_list，导致规则能保存但运行时出错。这里在生成确认卡片前就做校验与归一化，
// 并把可纠正的写法自动转换，其余情况返回明确错误让模型重试。

var (
	consoleActionRegOnce sync.Once
	consoleActionReg     *actions.Registry
)

// consoleActionRegistry 与后台规则编辑器同源的动作 Schema 注册表（无外部依赖）。
func consoleActionRegistry() *actions.Registry {
	consoleActionRegOnce.Do(func() {
		r := actions.NewRegistry()
		actions.RegisterCore(r)
		actions.RegisterDataActions(r, nil, nil)
		// 数据表动作（db_get/db_set/db_del/db_query/db_incr）只取 Schema，
		// 存储实参为 nil 不影响描述；这样 rule_action_schema 能返回准确参数。
		actions.RegisterKVActions(r, nil)
		actions.RegisterGroupAdmin(r, nil)
		consoleActionReg = r
	})
	return consoleActionReg
}

// consoleActionSchema 按名称取动作 Schema。
func consoleActionSchema(name string) ([]actions.FieldSchema, bool) {
	a, ok := consoleActionRegistry().Get(name)
	if !ok {
		return nil, false
	}
	return a.Schema(), true
}

// consoleActionSchemaText 输出动作清单文本，供 rule_action_schema 工具与错误提示使用。
func consoleActionSchemaText(filter string) string {
	filter = strings.ToLower(strings.TrimSpace(filter))
	var b strings.Builder
	b.WriteString("规则动作写法：actions 是数组，每项 {\"type\":\"动作名\",\"params\":{...}}。\n")
	b.WriteString("注意：按钮必须用 reply_buttons；图片 / @ / 表情 / 文件等富文本用 reply_media 的 content；不要塞进 reply_text。\n")
	b.WriteString("【消息美观与布局规范】\n")
	b.WriteString("1) 按钮布局：一次给 3-6 个按钮，用 row（0 起）分行，每行 2-3 个（平台上限 5 行、每行 5 个、共 25 个）；文字 2-6 字、最多 10 字，不加标点与 emoji。\n")
	b.WriteString("   颜色语义：主操作/确认=绿(3)或蓝(1)，危险操作=红(2)并设 perm=管理者(1)，其余=灰(0)；同一行最多 1 个强调色，主操作放第一行最前。\n")
	b.WriteString("   id 唯一且语义化（如 sign/rank/help）；回调按钮 id 要与按钮规则 match_type=button 的 Pattern 一致。\n")
	b.WriteString("2) 指令：指令按钮用 action=3 且 url 填 \"/签到\"；参数指令写 [cmdinput:/查询|输入城市]（点击后插入输入框，等待用户补参数），点击即发送写 [cmd:/签到]。\n")
	b.WriteString("   [cmd:...] / [cmdinput:...] 只能写在 reply_media 的 content（或 push 的 content）里，整条会按 Markdown 消息下发；写进 reply_markdown 正文不会变成指令按钮。\n")
	b.WriteString("3) Markdown：纯正文用 reply_markdown。标题最多两级（# / ##），多用短句 + 列表 + 加粗关键词，禁止整段加粗；\n")
	b.WriteString("   QQ 客户端对表格、HTML、脚注等扩展语法支持有限，优先用标题、加粗、列表、引用、链接、图片等基础语法；单条正文控制在 15 行内。\n")
	b.WriteString("   强调可用彩色文字：[color:#RRGGBB]文字[/color]、[gradient:#起色,#止色]文字[/gradient]、[rainbow]文字[/rainbow]；仅 Markdown 消息渲染，单块不超过 20 字、不要整段上色，块内不要嵌套其它组件。\n")
	b.WriteString("4) Markdown 正文 + 按钮要在同一条消息里：用 reply_media，content 写正文并在末尾追加 [btn:id|文字|动作|链接|样式|范围]，用 [btnrow] 控制换行；不要拆成 reply_markdown + reply_buttons 两条消息。\n")
	b.WriteString("5) 信息层级：先说明（一句结论 + 必要列表），再放操作按钮；一次互动只给一个主动作，避免多个同权按钮让用户犹豫。\n")
	b.WriteString("常用变量（花括号 + 竖线写默认值，如 {res.exp|0}）：\n")
	b.WriteString("  {event.user_id} 触发者 openid（数据表业务键通常用它）；{event.group_id} 群 id；{event.msg_id} 消息 id；\n")
	b.WriteString("  {user.nickname} 昵称；{msg.content} 消息文本；{msg.arg.1} 第 1 个参数；{random.int} 0-99 随机数；\n")
	b.WriteString("  {msg.at_other_ids.0} 首个非机器人 @ 的 openid；{msg.content_no_at} 去掉 @ 的正文；{text.after(标记)} 取标记之后的内容（整句不分词取参）；\n")
	b.WriteString("  日期时间：{now.date} 为 YYYY-MM-DD（补零，如 2026-12-04）；{now.date_nopad} 为 YYYY-M-D（不补零，如 2026-12-4）；\n")
	b.WriteString("  {now.datetime} 为 YYYY-MM-DD HH:MM:SS；{now.unix} 秒级时间戳；{now.year}/{now.month}/{now.day} 为补零数字。\n")
	b.WriteString("自定义数据表写法（严禁使用 {kv.xxx}，也不要在文本里做算术）：\n")
	b.WriteString("  读取单行：db_get {table,key,defaults,save_to}，默认存入 {db}，引用 {db.字段|默认值}\n")
	b.WriteString("  条件查询/排行榜：db_query {table,where,order,desc,limit,save_to}，结果是行数组，按 {db.0.字段}、{db.1.字段} 取值\n")
	b.WriteString("  写入/合并一行：db_set {table,key,data}，data 是 JSON 对象字符串；只更新 data 里写出的字段，其余字段保留\n")
	b.WriteString("  数值累加（积分/经验/次数）：db_incr {table,key,fields:[{name,value}],defaults}，写回整行并存入 {db}，不影响未列出的字段\n")
	b.WriteString("  if 条件：优先用 condition 表达式（支持四则运算与 > >= < <= == !=），如 {now.unix} - {db.last_ts|0} < 86400；\n")
	b.WriteString("  也可用 var/op/value 做字符串比较（var 不带花括号）。判断「今天是否已签到」用 {db.last_date|} == {now.date} 或时间戳差值。\n")
	b.WriteString("  推荐签到写法：db_get 读行 → if 判断日期 → 未签到分支依次 db_incr（days/score/total 各 +1/+10/+1）和 db_set 只写 last_date，再 reply_media 展示 {db.days} 等。\n\n")
	for _, s := range consoleActionRegistry().Schemas() {
		if filter != "" && !strings.Contains(strings.ToLower(s.Name), filter) {
			continue
		}
		fmt.Fprintf(&b, "%s\n", s.Name)
		for _, f := range s.Fields {
			line := "  - " + f.Name + " (" + f.Type + ")"
			if f.Required {
				line += " 必填"
			}
			if len(f.Options) > 0 {
				line += "，可选：" + strings.Join(f.Options, " / ")
			}
			if h := strings.TrimSpace(f.Help); h != "" {
				line += "；" + h
			} else if p := strings.TrimSpace(f.Placeholder); p != "" {
				line += "；示例：" + p
			}
			b.WriteString(clip(line, 320) + "\n")
		}
		b.WriteString("\n")
	}
	// Schema 文档用于模型准确拼参数，必须尽量完整；通用的 2000 字截断会丢掉按钮等关键字段说明。
	return clip(b.String(), 8000)
}

// normalizeConsoleActions 校验并规范化动作序列。
func normalizeConsoleActions(in []consoleActionSpec) ([]consoleActionSpec, error) {
	out := make([]consoleActionSpec, 0, len(in))
	for i, a := range in {
		spec, err := normalizeConsoleAction(a)
		if err != nil {
			return nil, fmt.Errorf("第 %d 个动作：%w", i+1, err)
		}
		out = append(out, spec)
	}
	return out, nil
}

var consoleActionAlias = map[string]string{
	"text": "reply_text", "reply": "reply_text", "send_text": "reply_text", "message": "reply_text",
	"markdown": "reply_markdown",
	"button":   "reply_buttons", "buttons": "reply_buttons", "send_buttons": "reply_buttons",
	"image": "reply_media", "img": "reply_media", "media": "reply_media", "picture": "reply_media",
	"rich": "reply_media", "reply_rich": "reply_media",
	"wait": "delay", "sleep": "delay",
	"request": "http_request", "http": "http_request",
	"kv_set": "db_set", "kv_get": "db_get", "kv_del": "db_del", "kv_query": "db_query",
	"mute": "group_manage", "kick": "group_manage",
}

// consoleActionRichTokens reply_text 中不允许出现的富文本组件标记。
var consoleActionRichTokens = []string{
	"[btn:", "[img:", "[at:", "[atall]", "[face:", "[emoji:", "[file:", "[voice:",
	"[video:", "[ch:", "[cmd:", "[cmdinput:",
}

func normalizeConsoleAction(a consoleActionSpec) (consoleActionSpec, error) {
	typ := strings.ToLower(strings.TrimSpace(a.Type))
	if typ == "" {
		return a, fmt.Errorf("缺少 type")
	}
	if alias, ok := consoleActionAlias[typ]; ok {
		typ = alias
	}
	params := a.Params
	if params == nil {
		params = map[string]any{}
	}
	// 模型常把「按条件/排序取多行」误写成 db_get；缺 key 且带排序/条数时自动改为 db_query。
	if typ == "db_get" && isEmptyParam(params["key"]) {
		if hasAnyParam(params, "order_by", "order", "sort", "order_dir", "limit", "where") {
			typ = "db_query"
			if isEmptyParam(params["order"]) {
				for _, k := range []string{"order_by", "sort"} {
					if v := strings.TrimSpace(fmt.Sprint(params[k])); v != "" {
						params["order"] = v
						break
					}
				}
			}
			if _, ok := params["desc"]; !ok &&
				strings.EqualFold(strings.TrimSpace(fmt.Sprint(params["order_dir"])), "desc") {
				params["desc"] = true
			}
			delete(params, "order_by")
			delete(params, "order_dir")
			delete(params, "sort")
			delete(params, "fields")
		}
	}
	fields, ok := consoleActionSchema(typ)
	if !ok {
		return a, fmt.Errorf("不支持的动作类型 %s；可用类型：%s（可调用 rule_action_schema 查看参数）",
			a.Type, strings.Join(consoleActionRegistry().Names(), " / "))
	}

	switch typ {
	case "reply_text":
		if err := rejectRichText(params); err != nil {
			return a, err
		}
	case "reply_buttons":
		if err := normalizeButtons(params); err != nil {
			return a, err
		}
	case "db":
		if err := normalizeDBAction(params); err != nil {
			return a, err
		}
	case "db_set":
		if m, ok := params["data"].(map[string]any); ok {
			if b, err := json.Marshal(m); err == nil {
				params["data"] = string(b)
			}
		}
		if s, ok := params["data"].(string); ok && strings.TrimSpace(s) != "" {
			if !json.Valid([]byte(s)) {
				return a, fmt.Errorf("db_set 的 data 必须是 JSON 对象字符串，例如 {\"score\":10}；" +
					"字段值支持 {变量} 与简单四则运算，如 {\"score\":\"{db.score|0} + 1\"}")
			}
		}
	case "db_query":
		if m, ok := params["where"].(map[string]any); ok {
			if b, err := json.Marshal(m); err == nil {
				params["where"] = string(b)
			}
		}
	case "group_manage":
		if err := validateGroupManage(params); err != nil {
			return a, err
		}
	}

	// spec_list 中「键值对数组」与「嵌套动作数组」的归一化。
	for _, f := range fields {
		v, exists := params[f.Name]
		if !exists || v == nil {
			continue
		}
		switch f.Name {
		case "fields", "headers":
			nv, err := normalizeNameValueList(f.Name, v)
			if err != nil {
				return a, err
			}
			params[f.Name] = nv
		case "then", "else", "default":
			nv, err := normalizeNestedActions(v)
			if err != nil {
				return a, err
			}
			params[f.Name] = nv
		case "cases":
			nv, err := normalizeSwitchCases(v)
			if err != nil {
				return a, err
			}
			params[f.Name] = nv
		}
	}

	if err := checkConsoleVarRefs(params); err != nil {
		return a, err
	}
	if err := checkRequiredFields(typ, fields, params); err != nil {
		return a, err
	}
	return consoleActionSpec{Type: typ, Params: params}, nil
}

// hasAnyParam 判断参数中是否存在任一非空值。
func hasAnyParam(params map[string]any, keys ...string) bool {
	for _, k := range keys {
		if v, ok := params[k]; ok && !isEmptyParam(v) {
			return true
		}
	}
	return false
}

// checkConsoleVarRefs 检查不存在的变量命名空间，避免规则保存后运行时取不到值。
func checkConsoleVarRefs(params map[string]any) error {
	return walkParamStrings(params, func(s string) error {
		if !strings.Contains(s, "{kv.") {
			return nil
		}
		return fmt.Errorf("变量 {kv.*} 不存在：数据动作的读取结果保存在 save_to 指定的变量里" +
			"（db 动作默认 {res}，db_get/db_query/db_incr 默认 {db}），请改成 {res.字段} 或 {db.字段}")
	})
}

// walkParamStrings 递归遍历参数中的字符串（含嵌套动作与数组）。
func walkParamStrings(v any, fn func(string) error) error {
	switch t := v.(type) {
	case string:
		return fn(t)
	case []any:
		for _, item := range t {
			if err := walkParamStrings(item, fn); err != nil {
				return err
			}
		}
	case map[string]any:
		for _, item := range t {
			if err := walkParamStrings(item, fn); err != nil {
				return err
			}
		}
	}
	return nil
}

// rejectRichText 拦截把按钮/媒体标记写进纯文本动作的常见错误。
func rejectRichText(params map[string]any) error {
	text, _ := params["text"].(string)
	if strings.TrimSpace(text) == "" {
		return nil
	}
	low := strings.ToLower(text)
	for _, tok := range consoleActionRichTokens {
		if strings.Contains(low, tok) {
			if strings.HasPrefix(tok, "[btn") {
				return fmt.Errorf("按钮不能写在 reply_text 的 text 里，请改用 reply_buttons 动作（buttons 数组，每项 id/text/action/url）")
			}
			return fmt.Errorf("富文本组件 %s 不能写在 reply_text 里，请改用 reply_media 动作的 content", tok)
		}
	}
	return nil
}

// normalizeButtons 校验并规范化按钮列表：接受中文枚举与简写。
// 同时约束平台硬限制（最多 25 个、每行 5 个、5 行、文字 10 字），避免保存后按钮解析失败。
func normalizeButtons(params map[string]any) error {
	raw, exists := params["buttons"]
	if !exists || raw == nil {
		return fmt.Errorf("reply_buttons 缺少 buttons")
	}
	list, ok := raw.([]any)
	if !ok || len(list) == 0 {
		return fmt.Errorf("reply_buttons 的 buttons 必须是数组，每项 {\"id\":\"...\",\"text\":\"...\"}")
	}
	if len(list) > 25 {
		return fmt.Errorf("按钮最多 25 个（5 行 × 每行 5 个），当前 %d 个；请合并成两级：先给主菜单按钮，再用回调规则展开子菜单", len(list))
	}
	ids := make(map[string]int, len(list))
	rows := make(map[int]bool, 5)
	for i, item := range list {
		m, ok := item.(map[string]any)
		if !ok {
			return fmt.Errorf("第 %d 个按钮格式错误，应为对象 id/text/action/url/style/perm/row", i+1)
		}
		id := strings.TrimSpace(fmt.Sprint(m["id"]))
		text := strings.TrimSpace(fmt.Sprint(m["text"]))
		if id == "" || text == "" {
			return fmt.Errorf("第 %d 个按钮缺少 id 或 text", i+1)
		}
		if runes := []rune(text); len(runes) > 10 {
			return fmt.Errorf("第 %d 个按钮文字「%s」有 %d 个字，平台最多 10 个字；请精简到 2-6 个字", i+1, text, len(runes))
		}
		if prev, dup := ids[id]; dup {
			return fmt.Errorf("第 %d 个按钮的 id「%s」与第 %d 个重复；id 是回调路由键，必须唯一", i+1, id, prev)
		}
		ids[id] = i + 1
		if v, ok := m["action"]; ok {
			n, err := buttonEnum(v, map[string]int{
				"auto": 0, "自动": 0, "0": 0,
				"link": 1, "url": 1, "跳转": 1, "1": 1,
				"callback": 2, "回调": 2, "2": 2,
				"command": 3, "cmd": 3, "指令": 3, "3": 3,
			}, 0, 3, "action")
			if err != nil {
				return fmt.Errorf("第 %d 个按钮：%w", i+1, err)
			}
			m["action"] = n
			if n == 1 && strings.TrimSpace(fmt.Sprint(m["url"])) == "" {
				return fmt.Errorf("第 %d 个按钮是跳转按钮，必须填写 url", i+1)
			}
			if n == 3 && strings.TrimSpace(fmt.Sprint(m["url"])) == "" {
				return fmt.Errorf("第 %d 个按钮是指令按钮，请在 url 里填写要发送的指令（如 /签到）", i+1)
			}
		}
		if v, ok := m["style"]; ok {
			n, err := buttonEnum(v, map[string]int{
				"gray": 0, "grey": 0, "灰": 0, "默认": 0, "0": 0,
				"blue": 1, "蓝": 1, "蓝色": 1, "1": 1,
				"red": 2, "红": 2, "红色": 2, "2": 2,
				"green": 3, "绿": 3, "绿色": 3, "3": 3,
				"purple": 4, "紫": 4, "紫色": 4, "4": 4,
			}, 0, 4, "style")
			if err != nil {
				return fmt.Errorf("第 %d 个按钮：%w", i+1, err)
			}
			m["style"] = n
		}
		if v, ok := m["perm"]; ok {
			n, err := buttonEnum(v, map[string]int{
				"all": 0, "所有人": 0, "0": 0,
				"admin": 1, "管理者": 1, "1": 1,
				"specified": 2, "指定": 2, "2": 2,
			}, 0, 2, "perm")
			if err != nil {
				return fmt.Errorf("第 %d 个按钮：%w", i+1, err)
			}
			m["perm"] = n
		}
		if v, ok := m["row"]; ok && !isEmptyParam(v) {
			n, err := strconv.Atoi(strings.TrimSpace(fmt.Sprint(v)))
			if err != nil || n < 0 || n > 4 {
				return fmt.Errorf("第 %d 个按钮的 row（行号）必须是 0-4 的整数；建议每行 2-3 个按钮", i+1)
			}
			m["row"] = n
			rows[n] = true
		}
	}
	if len(rows) > 5 {
		return fmt.Errorf("按钮最多 5 行，当前配置了 %d 行；请合并次要操作或改用两级菜单", len(rows))
	}
	return nil
}

func buttonEnum(v any, table map[string]int, min, max int, label string) (int, error) {
	key := strings.ToLower(strings.TrimSpace(fmt.Sprint(v)))
	if n, ok := table[key]; ok && n >= min && n <= max {
		return n, nil
	}
	return 0, fmt.Errorf("%s 取值无效（%v），可用：自动/跳转/回调/指令，样式 0-4，范围 所有人/管理者/指定", label, v)
}

// normalizeDBAction 校验 db 动作的操作与必填参数。
func normalizeDBAction(params map[string]any) error {
	op := strings.ToLower(strings.TrimSpace(fmt.Sprint(params["op"])))
	switch op {
	case "键值读取", "读取":
		op = "get"
	case "键值写入", "写入":
		op = "set"
	case "键值删除", "删除":
		op = "del"
	case "键值列出", "列出":
		op = "keys"
	case "数据表写入", "写入行":
		op = "row_upsert"
	case "数据表读取", "读取行":
		op = "row_get"
	}
	switch op {
	case "get", "set", "del", "keys", "row_upsert", "row_get":
		params["op"] = op
	default:
		return fmt.Errorf("db 动作 op 必须是 get/set/del/keys/row_upsert/row_get，收到 %v", params["op"])
	}
	need := func(key, label string) error {
		if strings.TrimSpace(fmt.Sprint(params[key])) == "" || params[key] == nil {
			return fmt.Errorf("db 动作（%s）需要 %s", op, label)
		}
		return nil
	}
	switch op {
	case "get", "del":
		return need("key", "key")
	case "set":
		if err := need("key", "key"); err != nil {
			return err
		}
		if strings.TrimSpace(fmt.Sprint(params["value"])) == "" {
			return fmt.Errorf("db 动作（set）需要 value")
		}
	case "row_upsert":
		if err := need("table", "table（自定义数据表名）"); err != nil {
			return err
		}
		if v, ok := params["fields"]; !ok || isEmptyParam(v) {
			return fmt.Errorf("db 动作（row_upsert）需要 fields，格式 [{\"name\":\"字段\",\"value\":\"值\"}]")
		}
	case "row_get":
		if err := need("table", "table"); err != nil {
			return err
		}
		return need("key", "key（业务键）")
	}
	return nil
}

// validateGroupManage 校验群管理动作的关键参数。
func validateGroupManage(params map[string]any) error {
	op := strings.ToLower(strings.TrimSpace(fmt.Sprint(params["op"])))
	switch op {
	case "mute", "unmute", "kick", "set_admin":
		if strings.TrimSpace(fmt.Sprint(params["user_id"])) == "" {
			return fmt.Errorf("group_manage（%s）需要 user_id", op)
		}
	case "nickname":
		if strings.TrimSpace(fmt.Sprint(params["user_id"])) == "" ||
			strings.TrimSpace(fmt.Sprint(params["content"])) == "" {
			return fmt.Errorf("group_manage（nickname）需要 user_id 与 content")
		}
	case "announce":
		if strings.TrimSpace(fmt.Sprint(params["content"])) == "" {
			return fmt.Errorf("group_manage（announce）需要 content")
		}
	}
	return nil
}

// normalizeNameValueList 把 {字段:值} 对象归一化为 [{name,value}] 数组。
func normalizeNameValueList(label string, v any) ([]any, error) {
	switch t := v.(type) {
	case []any:
		for i, item := range t {
			if _, ok := item.(map[string]any); !ok {
				return nil, fmt.Errorf("%s 第 %d 项格式错误，应为 {\"name\":\"...\",\"value\":\"...\"}", label, i+1)
			}
		}
		return t, nil
	case map[string]any:
		keys := make([]string, 0, len(t))
		for k := range t {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		out := make([]any, 0, len(keys))
		for _, k := range keys {
			out = append(out, map[string]any{"name": k, "value": t[k]})
		}
		return out, nil
	default:
		return nil, fmt.Errorf("%s 应为数组 [{\"name\":\"...\",\"value\":\"...\"}]", label)
	}
}

// normalizeNestedActions 归一化 if/switch 中嵌套的动作数组。
func normalizeNestedActions(v any) ([]consoleActionSpec, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var list []consoleActionSpec
	if err := json.Unmarshal(data, &list); err != nil {
		return nil, fmt.Errorf("嵌套动作格式错误，应为 [{type,params}]")
	}
	return normalizeConsoleActions(list)
}

// normalizeSwitchCases 归一化 switch 的 cases（每项 value + actions）。
func normalizeSwitchCases(v any) ([]any, error) {
	list, ok := v.([]any)
	if !ok {
		return nil, fmt.Errorf("cases 应为数组，每项 {\"value\":\"...\",\"actions\":[...]}")
	}
	for i, item := range list {
		m, ok := item.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("cases 第 %d 项格式错误", i+1)
		}
		if acts, exists := m["actions"]; exists && acts != nil {
			nv, err := normalizeNestedActions(acts)
			if err != nil {
				return nil, fmt.Errorf("cases 第 %d 项：%w", i+1, err)
			}
			m["actions"] = nv
		}
	}
	return list, nil
}

// checkRequiredFields 校验动作必填参数。
func checkRequiredFields(typ string, fields []actions.FieldSchema, params map[string]any) error {
	for _, f := range fields {
		if !f.Required {
			continue
		}
		// db 动作的 key 在 keys（列出）时可省略。
		if typ == "db" && f.Name == "key" && strings.ToLower(fmt.Sprint(params["op"])) == "keys" {
			continue
		}
		if isEmptyParam(params[f.Name]) {
			hint := ""
			if p := strings.TrimSpace(f.Placeholder); p != "" {
				hint = "（" + p + "）"
			} else if h := strings.TrimSpace(f.Help); h != "" {
				hint = "（" + clip(h, 80) + "）"
			}
			return fmt.Errorf("动作 %s 缺少必填参数 %s %s", typ, f.Name, hint)
		}
	}
	return nil
}

func isEmptyParam(v any) bool {
	switch t := v.(type) {
	case nil:
		return true
	case string:
		return strings.TrimSpace(t) == ""
	case []any:
		return len(t) == 0
	case map[string]any:
		return len(t) == 0
	}
	return false
}
