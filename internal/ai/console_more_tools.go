package ai

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"lqbot/internal/model"
)

// 补充的只读工具：合集列表、规则详情、定时任务详情。
// 规则/任务的摘要列表已由 rule_search / task_search 提供，这里负责「看到完整配置」。
const (
	toolConsoleCollections = "rule_collection_search"
	toolConsoleRuleDetail  = "rule_detail"
	toolConsoleTaskDetail  = "task_detail"
	toolConsoleActionDoc   = "rule_action_schema"
	toolConsoleRuleLint    = "rule_lint"
)

// consoleRuleLintTool 静态体检已有规则，提前发现「能保存但运行必失败」的写法。
func consoleRuleLintTool() Tool {
	return Tool{Type: "function", Function: ToolSchema{
		Name: toolConsoleRuleLint,
		Description: "静态体检规则动作，找出运行时必然失败的写法：数据表动作缺少 table/key、" +
			"在 db_set 里写算术表达式、使用了不存在的 {kv.*} 变量、动作类型不支持等。" +
			"排查「规则不回复 / 日志报规则执行失败」时先调用本工具；只读，不修改规则。" +
			"发现问题后用 rule_detail 查看原配置，再调用 rule_save 修复。",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"rule_id": map[string]any{"type": "integer", "description": "只检查指定规则 id；省略表示扫描全部"},
				"keyword": map[string]any{"type": "string", "description": "规则名称关键字，可空"},
				"limit":   map[string]any{"type": "integer", "description": "最多检查条数，默认 50，最大 200"},
			},
		},
	}}
}

// runConsoleRuleLint 扫描规则动作并输出问题清单。
func (s *Service) runConsoleRuleLint(raw string) string {
	var in struct {
		RuleID  uint64 `json:"rule_id"`
		Keyword string `json:"keyword"`
		Limit   int    `json:"limit"`
	}
	if err := decodeArgs(raw, &in); err != nil {
		return "检查失败：参数不是合法 JSON。"
	}
	q := s.store.GORM().Model(&model.Rule{})
	if in.RuleID > 0 {
		q = q.Where("id = ?", in.RuleID)
	}
	if kw := strings.TrimSpace(in.Keyword); kw != "" {
		q = q.Where("name LIKE ?", "%"+kw+"%")
	}
	var rows []model.Rule
	if err := q.Order("id ASC").Limit(consoleLimit(in.Limit, 50, 200)).Find(&rows).Error; err != nil {
		return "检查失败：" + err.Error()
	}
	if len(rows) == 0 {
		return "没有找到待检查的规则。"
	}
	var b strings.Builder
	bad := 0
	for _, r := range rows {
		var specs []consoleActionSpec
		if err := json.Unmarshal([]byte(r.ActionsJSON), &specs); err != nil {
			bad++
			fmt.Fprintf(&b, "#%d %s：动作 JSON 无法解析（%v）\n", r.ID, r.Name, err)
			continue
		}
		var problems []string
		for i, sp := range specs {
			for _, p := range lintConsoleActionSpec(sp) {
				problems = append(problems, fmt.Sprintf("第 %d 个动作 %s：%s", i+1, sp.Type, p))
			}
		}
		if len(problems) > 0 {
			bad++
			fmt.Fprintf(&b, "#%d %s\n", r.ID, r.Name)
			for _, p := range problems {
				b.WriteString("  - " + p + "\n")
			}
		}
	}
	if bad == 0 {
		return fmt.Sprintf("已检查 %d 条规则，未发现可静态识别的问题。", len(rows))
	}
	return fmt.Sprintf("已检查 %d 条规则，其中 %d 条存在问题（可用 rule_detail 查看，再用 rule_save 修复）：\n%s",
		len(rows), bad, clipTool(b.String()))
}

// lintConsoleActionSpec 针对已落库的动作做保守的静态检查（不自动改写，只报告）。
func lintConsoleActionSpec(sp consoleActionSpec) []string {
	var out []string
	typ := strings.ToLower(strings.TrimSpace(sp.Type))
	params := sp.Params
	if params == nil {
		params = map[string]any{}
	}
	if _, ok := consoleActionSchema(typ); !ok {
		out = append(out, "动作类型不受支持，可用 rule_action_schema 查看")
		return out
	}
	if typ == "db_get" && isEmptyParam(params["key"]) {
		out = append(out, "缺少 key（按行读取必须给业务键；取多行/排行榜请改用 db_query）")
	}
	if typ == "db_query" && isEmptyParam(params["table"]) {
		out = append(out, "缺少 table")
	}
	if typ == "db_incr" {
		if isEmptyParam(params["fields"]) {
			out = append(out, "缺少 fields（累加字段与增量）")
		}
	}
	if typ == "db" {
		if op := strings.ToLower(fmt.Sprint(params["op"])); op == "row_get" || op == "row_upsert" {
			if isEmptyParam(params["table"]) {
				out = append(out, "缺少 table")
			}
		}
	}
	switch typ {
	case "reply_text":
		if err := rejectRichText(params); err != nil {
			out = append(out, err.Error())
		}
	case "reply_buttons":
		out = append(out, lintButtons(params["buttons"])...)
	case "reply_markdown":
		if md := strings.ToLower(fmt.Sprint(params["markdown"])); containsAnyToken(md, consoleActionRichTokens) {
			out = append(out, "Markdown 正文里的 [btn:] / [img:] / [at:] / [cmd:] 等富文本组件不会生效："+
				"按钮改用 reply_buttons；正文带图片/指令/按钮并要在同一条消息时，改用 reply_media 并在 content 里写组件")
		}
	}
	if err := checkConsoleVarRefs(params); err != nil {
		out = append(out, err.Error())
	}
	return out
}

// containsAnyToken 判断文本中是否出现任一不区分大小写的标记。
func containsAnyToken(text string, tokens []string) bool {
	for _, t := range tokens {
		if strings.Contains(text, strings.ToLower(t)) {
			return true
		}
	}
	return false
}

// lintButtons 只读检查按钮布局与平台限制，不修改配置。
func lintButtons(raw any) []string {
	list, ok := raw.([]any)
	if !ok || len(list) == 0 {
		return []string{"buttons 必须是非空数组"}
	}
	var out []string
	if len(list) > 25 {
		out = append(out, fmt.Sprintf("按钮 %d 个，超过平台上限 25 个（5 行 × 5 个）", len(list)))
	}
	ids := map[string]int{}
	rows := map[int]bool{}
	for i, item := range list {
		m, ok := item.(map[string]any)
		if !ok {
			out = append(out, fmt.Sprintf("第 %d 个按钮不是对象", i+1))
			continue
		}
		id := strings.TrimSpace(fmt.Sprint(m["id"]))
		text := strings.TrimSpace(fmt.Sprint(m["text"]))
		if id == "" || text == "" {
			out = append(out, fmt.Sprintf("第 %d 个按钮缺少 id 或 text", i+1))
		}
		if prev, ok := ids[id]; ok && id != "" {
			out = append(out, fmt.Sprintf("按钮 id「%s」与第 %d 个重复，回调会无法区分", id, prev))
		}
		ids[id] = i + 1
		if n := len([]rune(text)); n > 10 {
			out = append(out, fmt.Sprintf("第 %d 个按钮文字「%s」有 %d 字，平台最多 10 字", i+1, text, n))
		}
		if v, ok := m["row"]; ok && !isEmptyParam(v) {
			n, err := strconv.Atoi(strings.TrimSpace(fmt.Sprint(v)))
			if err != nil || n < 0 || n > 4 {
				out = append(out, fmt.Sprintf("第 %d 个按钮 row 必须是 0-4", i+1))
			} else {
				rows[n] = true
			}
		}
	}
	if len(rows) > 5 {
		out = append(out, fmt.Sprintf("按钮占用 %d 行，超过平台上限 5 行", len(rows)))
	}
	return out
}

func consoleRuleActionSchemaTool() Tool {
	return Tool{Type: "function", Function: ToolSchema{
		Name: toolConsoleActionDoc,
		Description: "查询规则动作的准确写法：每个动作类型（type）及其参数（params）的名称、类型、是否必填与说明。" +
			"写入或修改规则前若不确定动作参数（按钮、富文本、数据存储、群管理等），先调用本工具；" +
			"不要凭印象编造字段名，也不要把按钮/图片写成 reply_text 纯文本。",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"name": map[string]any{"type": "string", "description": "动作类型关键字（如 reply_buttons、db），可空表示全部"},
			},
		},
	}}
}

// runConsoleRuleActionSchema 输出动作 Schema 文本。
func (s *Service) runConsoleRuleActionSchema(raw string) string {
	var in struct {
		Name string `json:"name"`
	}
	_ = decodeArgs(raw, &in)
	return consoleActionSchemaText(in.Name)
}

func consoleCollectionSearchTool() Tool {
	return Tool{Type: "function", Function: ToolSchema{
		Name: toolConsoleCollections,
		Description: "查询规则合集（规则分类）列表：返回合集 id、名称、归属（共享/账号）、启用状态、排序、备注与其下规则数量。" +
			"用户问“有哪些合集”“合集里有多少规则”或需要 collection_id 时调用；不传关键字则列出全部。",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"keyword": map[string]any{"type": "string", "description": "合集名称关键字，可空"},
				"bot_id":  map[string]any{"type": "string", "description": "只看某个机器人账号的合集，可空"},
				"limit":   map[string]any{"type": "integer", "description": "最多返回条数，默认 10，最大 30"},
			},
		},
	}}
}

func consoleRuleDetailTool() Tool {
	return Tool{Type: "function", Function: ToolSchema{
		Name: toolConsoleRuleDetail,
		Description: "读取一条规则的完整配置（匹配方式、匹配内容、优先级、场景、回复策略、影子模式、启用状态、所属合集、动作序列 JSON、" +
			"触发条件 JSON）。用 rule_id 定位最准确；只有名称唯一时才用 rule_name。",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"rule_id":   map[string]any{"type": "integer", "description": "规则 id"},
				"rule_name": map[string]any{"type": "string", "description": "规则名称（需唯一）"},
			},
		},
	}}
}

func consoleTaskDetailTool() Tool {
	return Tool{Type: "function", Function: ToolSchema{
		Name: toolConsoleTaskDetail,
		Description: "读取一条定时任务的完整信息：cron、时区、任务类型、是否一次性、启用状态、上次/下次执行时间、运行次数与上次错误。" +
			"排查任务为何不执行、或确认 cron 写法时调用。",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"task_id":   map[string]any{"type": "integer", "description": "定时任务 id"},
				"task_name": map[string]any{"type": "string", "description": "任务名称（需唯一）"},
			},
		},
	}}
}

// runConsoleCollectionSearch 列出规则合集并附带规则数量。
func (s *Service) runConsoleCollectionSearch(raw string) string {
	var in struct {
		Keyword string `json:"keyword"`
		BotID   string `json:"bot_id"`
		Limit   int    `json:"limit"`
	}
	if err := decodeArgs(raw, &in); err != nil {
		return "查询失败：参数不是合法 JSON。"
	}
	db := s.store.GORM()
	q := db.Model(&model.RuleCollection{})
	if kw := strings.TrimSpace(in.Keyword); kw != "" {
		q = q.Where("name LIKE ?", "%"+kw+"%")
	}
	if bot := strings.TrimSpace(in.BotID); bot != "" {
		q = q.Where("bot_id = ?", bot)
	}
	var rows []model.RuleCollection
	if err := q.Order("sort ASC, id ASC").Limit(consoleLimit(in.Limit, 10, 30)).Find(&rows).Error; err != nil {
		return "查询失败：" + err.Error()
	}
	if len(rows) == 0 {
		return "没有找到匹配的规则合集。"
	}

	// 一次分组统计各合集的规则数，避免逐条查询。
	type countRow struct {
		CollectionID uint64
		N            int64
	}
	var counts []countRow
	_ = db.Model(&model.Rule{}).
		Select("collection_id AS collection_id, COUNT(*) AS n").
		Group("collection_id").Scan(&counts).Error
	countMap := make(map[uint64]int64, len(counts))
	var uncategorized int64
	for _, c := range counts {
		if c.CollectionID == 0 {
			uncategorized = c.N
			continue
		}
		countMap[c.CollectionID] = c.N
	}

	var b strings.Builder
	fmt.Fprintf(&b, "规则合集（%d 个，未分类规则 %d 条）：\n", len(rows), uncategorized)
	for _, c := range rows {
		fmt.Fprintf(&b, "- #%d %s｜归属：%s｜状态：%s｜排序：%d｜规则 %d 条",
			c.ID, c.Name, consoleScopeLabel(c.Scope, c.BotID), enabledLabel(c.Enabled), c.Sort, countMap[c.ID])
		if remark := strings.TrimSpace(c.Remark); remark != "" {
			b.WriteString("｜备注：" + clip(remark, 60))
		}
		b.WriteString("\n")
	}
	return clipTool(b.String())
}

// runConsoleRuleDetail 读取单条规则的完整字段。
func (s *Service) runConsoleRuleDetail(raw string) string {
	var in struct {
		RuleID   uint64 `json:"rule_id"`
		RuleName string `json:"rule_name"`
	}
	if err := decodeArgs(raw, &in); err != nil {
		return "查询失败：参数不是合法 JSON。"
	}
	r, err := s.findConsoleRule(in.RuleID, in.RuleName)
	if err != nil {
		return "查询失败：" + err.Error()
	}

	collection := "未分类"
	if r.CollectionID > 0 {
		var c model.RuleCollection
		if err := s.store.GORM().First(&c, "id = ?", r.CollectionID).Error; err == nil {
			collection = fmt.Sprintf("#%d %s", c.ID, c.Name)
		} else {
			collection = fmt.Sprintf("#%d（已不存在）", r.CollectionID)
		}
	}

	var b strings.Builder
	fmt.Fprintf(&b, "规则 #%d %s\n", r.ID, r.Name)
	fmt.Fprintf(&b, "- 归属：%s｜合集：%s｜状态：%s\n", consoleScopeLabel(r.Scope, r.BotID), collection, enabledLabel(r.Enabled))
	fmt.Fprintf(&b, "- 匹配：%s", r.MatchType)
	if strings.TrimSpace(r.Pattern) != "" {
		b.WriteString(" " + clip(r.Pattern, 200))
	}
	fmt.Fprintf(&b, "\n- 优先级：%d｜场景：%s｜需要 @：%v｜限定群：%s\n",
		r.Priority, orDash(r.Scene), r.NeedAt, orDash(r.Group))
	b.WriteString("- 回复策略：" + orDash(r.ReplyPolicy))
	if r.ReplyPolicy == "probability" {
		fmt.Fprintf(&b, "（%d%%）", r.Probability)
	}
	fmt.Fprintf(&b, "｜影子模式：%v\n", r.Shadow)

	if actions := prettyConsoleJSON(r.ActionsJSON); actions != "" {
		b.WriteString("- 动作序列：\n```json\n" + clip(actions, 2500) + "\n```\n")
	}
	if conds := prettyConsoleJSON(r.ConditionsJSON); conds != "" {
		b.WriteString("- 触发条件：\n```json\n" + clip(conds, 1200) + "\n```\n")
	}
	return clipTool(b.String())
}

// runConsoleTaskDetail 读取单条定时任务的完整信息。
func (s *Service) runConsoleTaskDetail(raw string) string {
	var in struct {
		TaskID   uint64 `json:"task_id"`
		TaskName string `json:"task_name"`
	}
	if err := decodeArgs(raw, &in); err != nil {
		return "查询失败：参数不是合法 JSON。"
	}
	db := s.store.GORM()
	var t model.ScheduledTask
	if in.TaskID > 0 {
		if err := db.First(&t, "id = ?", in.TaskID).Error; err != nil {
			return fmt.Sprintf("查询失败：定时任务 #%d 不存在。", in.TaskID)
		}
	} else {
		name := strings.TrimSpace(in.TaskName)
		if name == "" {
			return "查询失败：需要提供 task_id 或 task_name。"
		}
		var rows []model.ScheduledTask
		if err := db.Where("name = ?", name).Limit(3).Find(&rows).Error; err != nil {
			return "查询失败：" + err.Error()
		}
		switch len(rows) {
		case 0:
			return fmt.Sprintf("查询失败：没有名为 %s 的定时任务。", name)
		case 1:
			t = rows[0]
		default:
			return fmt.Sprintf("名称 %s 匹配到多条定时任务，请改用 task_id。", name)
		}
	}

	var b strings.Builder
	fmt.Fprintf(&b, "定时任务 #%d %s\n", t.ID, t.Name)
	fmt.Fprintf(&b, "- 类型：%s｜归属：%s｜状态：%s｜一次性：%v\n",
		t.Type, consoleScopeLabel(t.Scope, t.BotID), enabledLabel(t.Enabled), t.Once)
	fmt.Fprintf(&b, "- cron：%s｜时区：%s\n", t.Cron, orDash(t.Timezone))
	fmt.Fprintf(&b, "- 运行次数：%d｜上次执行：%s｜下次执行：%s\n",
		t.RunCount, consoleTimeLabel(t.LastRunAt), consoleTimeLabel(t.NextRunAt))
	if errText := strings.TrimSpace(t.LastError); errText != "" {
		b.WriteString("- 上次错误：" + clip(errText, 500) + "\n")
	} else {
		b.WriteString("- 上次错误：无\n")
	}
	return clipTool(b.String())
}

// prettyConsoleJSON 格式化存储的 JSON 片段；空或非法时返回空串。
func prettyConsoleJSON(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "null" || raw == "[]" {
		return ""
	}
	var v any
	if json.Unmarshal([]byte(raw), &v) != nil {
		return ""
	}
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return ""
	}
	return string(data)
}

// consoleTimeLabel 统一时间展示；空值 / 零值显示「-」。
func consoleTimeLabel(t *time.Time) string {
	if t == nil || t.IsZero() {
		return "-"
	}
	return t.Format("2006-01-02 15:04:05")
}
