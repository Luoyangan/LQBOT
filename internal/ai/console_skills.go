package ai

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"lqbot/internal/model"
)

// 后台助手技能能力（第一阶段）：
// ai_skills 存技能包，提示词只注入「名称 + 描述 + 触发词」索引，
// 模型命中后用 skill_read 按需加载完整步骤，避免每轮灌入全部正文。

const (
	toolConsoleSkillSearch = "skill_search"
	toolConsoleSkillRead   = "skill_read"

	consoleSkillIndexBudget = 800
	consoleSkillLimit       = 10
	consoleSkillMaxLimit    = 20
)

// consoleSkillTools 技能只读工具声明（固定放在资料检索之后，顺序稳定）。
func consoleSkillTools() []Tool {
	return []Tool{consoleSkillSearchTool(), consoleSkillReadTool()}
}

func consoleSkillSearchTool() Tool {
	return Tool{Type: "function", Function: ToolSchema{
		Name: toolConsoleSkillSearch,
		Description: "检索可用的技能包（领域流程模板，如签到规则生成、规则排障）。" +
			"遇到用户要求实现某类固定流程、或不确定步骤时先检索；参数 query 可空表示列出全部。",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"query": map[string]any{"type": "string", "description": "技能名、描述或触发词关键字，可空"},
				"limit": map[string]any{"type": "integer", "description": "最多返回条数，默认 10，最大 20"},
			},
		},
	}}
}

func consoleSkillReadTool() Tool {
	return Tool{Type: "function", Function: ToolSchema{
		Name: toolConsoleSkillRead,
		Description: "读取指定技能的完整步骤与工具白名单。skill_search 命中后调用；" +
			"按技能步骤执行，技能与系统规则冲突时以系统规则为准。",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"name": map[string]any{"type": "string", "description": "技能标识（name）或标题（title）"},
			},
			"required": []string{"name"},
		},
	}}
}

// consoleSkillIndex 生成注入提示词的技能索引（仅摘要，受固定预算约束）。
func (s *Service) consoleSkillIndex() string {
	var rows []model.AgentSkill
	if err := s.store.GORM().Where("enabled = ?", true).
		Order("priority DESC, id ASC").Find(&rows).Error; err != nil || len(rows) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("可用技能（只展示摘要；需要时调用 skill_read 加载完整步骤，不要凭索引臆造流程）：\n")
	used := 0
	for _, r := range rows {
		line := fmt.Sprintf("- %s | %s：%s", r.Name, r.Title, r.Description)
		if t := strings.TrimSpace(r.Triggers); t != "" {
			line += " | 触发：" + t
		}
		line += "\n"
		n := utf8.RuneCountInString(line)
		if used+n > consoleSkillIndexBudget {
			break
		}
		used += n
		b.WriteString(line)
	}
	return strings.TrimSpace(b.String())
}

// runConsoleSkillSearch 检索技能摘要。
func (s *Service) runConsoleSkillSearch(args string) string {
	var in struct {
		Query string `json:"query"`
		Limit int    `json:"limit"`
	}
	if err := decodeArgs(args, &in); err != nil {
		return "检索失败：参数不是合法 JSON。"
	}
	limit := in.Limit
	if limit <= 0 || limit > consoleSkillMaxLimit {
		limit = consoleSkillLimit
	}
	db := s.store.GORM().Where("enabled = ?", true)
	if q := strings.TrimSpace(in.Query); q != "" {
		like := "%" + q + "%"
		db = db.Where("name LIKE ? OR title LIKE ? OR description LIKE ? OR triggers LIKE ?", like, like, like, like)
	}
	var rows []model.AgentSkill
	if err := db.Order("priority DESC, id ASC").Limit(limit).Find(&rows).Error; err != nil {
		return fmt.Sprintf("检索技能失败：%v", err)
	}
	if len(rows) == 0 {
		return "没有匹配的技能，可按通用流程处理。"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "匹配到 %d 个技能：", len(rows))
	for _, r := range rows {
		fmt.Fprintf(&b, "\n- %s（%s）：%s", r.Name, r.Title, r.Description)
		if t := strings.TrimSpace(r.Triggers); t != "" {
			b.WriteString(" | 触发：" + t)
		}
	}
	b.WriteString("\n需要执行时调用 skill_read，name 传上面的标识。")
	return clipTool(b.String())
}

// runConsoleSkillRead 读取技能正文与工具白名单。
func (s *Service) runConsoleSkillRead(args string) string {
	var in struct {
		Name string `json:"name"`
	}
	if err := decodeArgs(args, &in); err != nil {
		return "读取失败：参数不是合法 JSON。"
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return "读取失败：缺少 name（技能标识）。"
	}
	var row model.AgentSkill
	err := s.store.GORM().Where("enabled = ? AND (name = ? OR title = ?)", true, name, name).First(&row).Error
	if err != nil {
		var rows []model.AgentSkill
		_ = s.store.GORM().Where("enabled = ?", true).Order("priority DESC, id ASC").Limit(8).Find(&rows).Error
		var b strings.Builder
		fmt.Fprintf(&b, "未找到技能「%s」。", name)
		if len(rows) > 0 {
			b.WriteString("可用技能：")
			for _, r := range rows {
				b.WriteString(" " + r.Name)
			}
		}
		return b.String()
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# 技能：%s（%s）\n", row.Title, row.Name)
	if d := strings.TrimSpace(row.Description); d != "" {
		b.WriteString("说明：" + d + "\n")
	}
	if t := strings.TrimSpace(row.Triggers); t != "" {
		b.WriteString("触发：" + t + "\n")
	}
	if tools := strings.TrimSpace(row.Tools); tools != "" && tools != "[]" {
		b.WriteString("可用工具：" + tools + "（调用白名单外的工具会被拒绝）\n")
	}
	b.WriteString("---\n")
	b.WriteString(row.Content)
	return clipTool(b.String())
}

// ConsoleSkills 管理页：分页列出技能（不返回正文，减少传输量）。
func (s *Service) ConsoleSkills(query string, page, size int) ([]model.AgentSkill, int64, error) {
	if page <= 0 {
		page = 1
	}
	if size <= 0 || size > 100 {
		size = 20
	}
	db := s.store.GORM().Model(&model.AgentSkill{})
	if q := strings.TrimSpace(query); q != "" {
		like := "%" + q + "%"
		db = db.Where("name LIKE ? OR title LIKE ? OR description LIKE ? OR triggers LIKE ?", like, like, like, like)
	}
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []model.AgentSkill
	if err := db.Order("priority DESC, id ASC").Offset((page - 1) * size).Limit(size).Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	for i := range rows {
		rows[i].Content = ""
	}
	return rows, total, nil
}

// ConsoleSkillGet 读取单个技能完整内容（编辑用）。
func (s *Service) ConsoleSkillGet(id uint64) (*model.AgentSkill, error) {
	if id == 0 {
		return nil, fmt.Errorf("技能 id 不能为空")
	}
	var row model.AgentSkill
	if err := s.store.GORM().First(&row, "id = ?", id).Error; err != nil {
		return nil, fmt.Errorf("技能不存在")
	}
	return &row, nil
}

// consoleSkillToolSet 读取技能声明的工具白名单；未声明或解析失败返回 nil（不限制）。
func (s *Service) consoleSkillToolSet(args string) map[string]bool {
	var in struct {
		Name string `json:"name"`
	}
	if decodeArgs(args, &in) != nil {
		return nil
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return nil
	}
	var row model.AgentSkill
	if err := s.store.GORM().Where("enabled = ? AND (name = ? OR title = ?)", true, name, name).
		First(&row).Error; err != nil {
		return nil
	}
	raw := strings.TrimSpace(row.Tools)
	if raw == "" || raw == "[]" {
		return nil
	}
	var list []string
	if json.Unmarshal([]byte(raw), &list) != nil {
		return nil
	}
	// 只保留真实存在的后台工具名；历史配置里写成动作名（如 db_get）时视为未配置，
	// 避免升级后把整个技能流程锁死。
	known := map[string]bool{}
	for _, t := range s.consoleTools() {
		known[t.Function.Name] = true
	}
	out := map[string]bool{}
	for _, t := range list {
		if t = strings.TrimSpace(t); t != "" && known[t] {
			out[t] = true
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// consoleSkillToolAllowed 判断工具是否被技能白名单允许；技能自身与流程控制工具始终可用。
func consoleSkillToolAllowed(name string, allowed map[string]bool) bool {
	switch name {
	case toolConsoleSkillSearch, toolConsoleSkillRead, toolConsoleTodo, toolConsoleAsk:
		return true
	}
	return allowed[name]
}

// ConsoleSkillBundle 技能导入导出包。
type ConsoleSkillBundle struct {
	Version int                `json:"version"`
	Skills  []model.AgentSkill `json:"skills"`
}

// ExportConsoleSkills 导出全部技能（含停用项与正文）。
func (s *Service) ExportConsoleSkills() (ConsoleSkillBundle, error) {
	var rows []model.AgentSkill
	if err := s.store.GORM().Order("priority DESC, id ASC").Find(&rows).Error; err != nil {
		return ConsoleSkillBundle{}, err
	}
	return ConsoleSkillBundle{Version: 1, Skills: rows}, nil
}

// ImportConsoleSkills 按 name 导入技能：已存在则更新，不存在则新建。
func (s *Service) ImportConsoleSkills(bundle ConsoleSkillBundle) (created, updated int, err error) {
	if len(bundle.Skills) == 0 {
		return 0, 0, fmt.Errorf("导入内容为空")
	}
	for _, item := range bundle.Skills {
		item.Name = strings.TrimSpace(item.Name)
		if item.Name == "" {
			return created, updated, fmt.Errorf("存在缺少 name 的技能")
		}
		var existing model.AgentSkill
		if e := s.store.GORM().Where("name = ?", strings.ToLower(item.Name)).First(&existing).Error; e == nil {
			item.ID = existing.ID
			if _, err := s.ConsoleSkillSave(item); err != nil {
				return created, updated, fmt.Errorf("更新技能 %s 失败：%w", item.Name, err)
			}
			updated++
			continue
		}
		if _, err := s.ConsoleSkillSave(item); err != nil {
			return created, updated, fmt.Errorf("新建技能 %s 失败：%w", item.Name, err)
		}
		created++
	}
	return created, updated, nil
}

// ConsoleSkillSave 新建或更新技能；id 为 0 表示新建。
func (s *Service) ConsoleSkillSave(in model.AgentSkill) (*model.AgentSkill, error) {
	name := strings.ToLower(strings.TrimSpace(in.Name))
	if !validSkillName(name) {
		return nil, fmt.Errorf("技能标识只能包含小写字母、数字、- 和 _，长度 2-64")
	}
	title := strings.TrimSpace(in.Title)
	if title == "" {
		return nil, fmt.Errorf("技能标题不能为空")
	}
	content := strings.TrimSpace(in.Content)
	if content == "" {
		return nil, fmt.Errorf("技能正文不能为空")
	}
	var dup int64
	q := s.store.GORM().Model(&model.AgentSkill{}).Where("name = ?", name)
	if in.ID != 0 {
		q = q.Where("id <> ?", in.ID)
	}
	if err := q.Count(&dup).Error; err != nil {
		return nil, err
	}
	if dup > 0 {
		return nil, fmt.Errorf("技能标识「%s」已存在", name)
	}
	row := model.AgentSkill{
		ID:          in.ID,
		Name:        name,
		Title:       title,
		Description: strings.TrimSpace(in.Description),
		Triggers:    strings.TrimSpace(in.Triggers),
		Content:     content,
		Tools:       strings.TrimSpace(in.Tools),
		Enabled:     in.Enabled,
		Priority:    in.Priority,
		Scope:       strings.TrimSpace(in.Scope),
	}
	if row.Scope == "" {
		row.Scope = "global"
	}
	if row.Priority == 0 {
		row.Priority = 50
	}
	if row.ID == 0 {
		if err := s.store.GORM().Create(&row).Error; err != nil {
			return nil, err
		}
		return &row, nil
	}
	if err := s.store.GORM().Model(&model.AgentSkill{}).Where("id = ?", row.ID).
		Select("name", "title", "description", "triggers", "content", "tools", "enabled", "priority", "scope").
		Updates(row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

// ConsoleSkillDelete 删除技能。
func (s *Service) ConsoleSkillDelete(id uint64) error {
	if id == 0 {
		return fmt.Errorf("技能 id 不能为空")
	}
	return s.store.GORM().Delete(&model.AgentSkill{}, id).Error
}

// ConsoleSkillSetEnabled 启用或停用技能。
func (s *Service) ConsoleSkillSetEnabled(id uint64, enabled bool) error {
	if id == 0 {
		return fmt.Errorf("技能 id 不能为空")
	}
	return s.store.GORM().Model(&model.AgentSkill{}).Where("id = ?", id).Update("enabled", enabled).Error
}

// validSkillName 校验技能标识：小写字母、数字、连字符、下划线。
func validSkillName(name string) bool {
	if len(name) < 2 || len(name) > 64 {
		return false
	}
	for _, r := range name {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			continue
		}
		return false
	}
	return true
}

// seedConsoleSkills 写入内置技能：按名称补齐缺失项，已有同名技能（含管理员修改）不覆盖。
func (s *Service) seedConsoleSkills() {
	db := s.store.GORM()
	now := time.Now()
	rows := builtinConsoleSkills()
	for i := range rows {
		rows[i].Enabled = true
		rows[i].CreatedAt = now
		rows[i].UpdatedAt = now
		var count int64
		if err := db.Model(&model.AgentSkill{}).Where("name = ?", rows[i].Name).Count(&count).Error; err != nil {
			if s.log != nil {
				s.log.Warn("检查内置技能失败", "name", rows[i].Name, "err", err)
			}
			return
		}
		if count > 0 {
			continue
		}
		if err := db.Create(&rows[i]).Error; err != nil && s.log != nil {
			s.log.Warn("写入内置技能失败", "name", rows[i].Name, "err", err)
		}
	}
}

// builtinConsoleSkills 内置技能：覆盖最高频的三类流程，作为技能体系的初始样例。
func builtinConsoleSkills() []model.AgentSkill {
	return []model.AgentSkill{
		{
			Name:        "signin-rule",
			Title:       "签到积分规则",
			Description: "用自定义数据表实现签到、积分查询与排行榜规则",
			Triggers:    "签到,积分,排行,连续签到,打卡",
			Tools:       `["rule_search","rule_detail","rule_action_schema","rule_lint","rule_save","query_database"]`,
			Priority:    90,
			Scope:       "global",
			Content: strings.Join([]string{
				"## 适用场景",
				"用户要求实现签到、积分、连续天数、排行榜等每日一次类功能。",
				"",
				"## 数据表",
				"先 kv_table_search 确认表是否存在；不存在则 kv_table_save 建表，字段建议：",
				"- last_date：文本，记录最后签到日期（YYYY-MM-DD）",
				"- last_ts：整数，最后签到秒级时间戳",
				"- days：整数，连续签到天数",
				"- score：整数，积分",
				"- total：整数，累计签到次数",
				"- nickname：文本，昵称",
				"",
				"## 签到规则动作顺序",
				"1. db_get：table=sign_in，key={event.user_id}，defaults 只写会用到的字段，默认存入 {db}。",
				"2. if condition：{db.last_date|} == {now.date}。成立走已签到分支；不成立走签到分支。",
				"3. 签到分支：db_incr 累加 days=1、score=10、total=1（fields 数组）；再用 db_set 只写 last_date={now.date}。",
				"   db_set 是合并写入，只更新写出的字段，不会清空积分与天数。",
				"4. reply_media：展示本次积分、连续天数、当前积分，并附签到 / 排行榜 / 我的积分按钮。",
				"",
				"## 排行榜规则",
				"db_query：table=sign_in，order=score，desc=true，limit=5；正文用 {db.0.nickname}、{db.0.score} 取值，空位用 — 占位。",
				"",
				"## 注意",
				"- 日期用 {now.date}（补零）或 {now.date_nopad}（不补零，如 2026-12-4）。",
				"- 禁止在文本里做算术，如 {db.score} + 10，必须用 db_incr。",
				"- 不存在 {kv.*} 变量。",
			}, "\n"),
		},
		{
			Name:        "rule-debug",
			Title:       "规则排障",
			Description: "定位规则不回复、执行失败、取值错误等问题并修复",
			Triggers:    "不回复,没反应,规则失败,报错,取值空,排行榜空",
			Tools:       `["rule_search","rule_detail","rule_lint","rule_action_schema","rule_save","log_search","query_database"]`,
			Priority:    80,
			Scope:       "global",
			Content: strings.Join([]string{
				"## 排查顺序",
				"1. rule_search 按名称或关键字定位规则，必要时 rule_detail 查看完整动作 JSON。",
				"2. rule_lint 做静态体检，优先按返回的具体问题修复。",
				"3. 判断「规则没命中」还是「命中但动作失败」：log_search 查最近事件与命中记录。",
				"4. 涉及自定义数据表时，用 db_get / db_query 核对字段名与值，确认不是空数据。",
				"",
				"## 常见根因",
				"- 变量名写错：数据动作结果默认在 {db}，不要用 {kv.*}；列表用 {db.0.字段}。",
				"- 局部写入把字段覆盖：db_set 只写给出的字段，需要累加用 db_incr。",
				"- 日期比较永远不成立：确认 last_date 写入与比较都用同一变量。",
				"- 按钮配置非法：按钮用 reply_buttons 或 reply_media 的 [btn:...]，不要写进 reply_text。",
				"",
				"## 修复要求",
				"调用 rule_save 传 id 更新现有规则；修复后用一两句话说明改了什么与验证依据。",
			}, "\n"),
		},
		{
			Name:        "image-gen",
			Title:       "AI 生图与改图",
			Description: "让模型输出 SVG 代码渲染成图标/矢量插画，支持改图，结果存入产物与素材库",
			Triggers:    "画图,生图,生成图片,图标,logo,配图,改图,换风格,插画,徽章",
			Tools:       `["image_generate","media_search"]`,
			Priority:    85,
			Scope:       "global",
			Content: strings.Join([]string{
				"## 原理",
				"不调用任何生图模型或图片接口：由文本模型输出 SVG 矢量代码，框架校验后渲染成 PNG 图标。纯文本模型（如 DeepSeek）也能用。",
				"",
				"## 调用方式",
				"1. image_generate 一次只生成一张，参数：prompt（必填）、size（可选）、reference（改图时填原图地址）。",
				"2. prompt 写清「图标主题 + 风格 + 配色 + 构图」，例如「扁平风格的咖啡杯图标，棕色系，圆角线条」。",
				"3. 需要参考素材库图片时，先 media_search 找到图片地址，再填进 reference。",
				"",
				"## 适合与不适合",
				"- 适合：图标、Logo、徽章、扁平插画、简单场景示意图。",
				"- 不适合：写实照片、复杂人物肖像、需要大量细节的画面；应如实告知用户这是矢量图标生成。",
				"",
				"## 尺寸建议",
				"- 图标 / 头像：1024x1024",
				"- 竖版示意：1024x1792",
				"- 横版示意：1792x1024",
				"",
				"## 改图",
				"- 用户上传图片后要求「改成…、换配色、加元素」时，reference 填该图地址，模型会参照它重新写 SVG。",
				"- 用户说「换一张」时调整 prompt 重画，不要重复同一描述。",
				"",
				"## 结果说明",
				"生成成功后图片已存入本次会话产物与素材库；用一两句话说明画面内容即可，" +
					"不要在正文粘贴 SVG 源码、base64，也不要用占位文字或自造链接假装发图。",
				"",
				"## 失败处理",
				"- 「生图能力未开启」：提示到 AI 页开启。",
				"- 「模型没有输出可渲染的 SVG 图标」：换更具体的描述重试；仍失败则如实告知，不要编造图片。",
				"- 「今日生图次数已达上限」：如实转告并提示可调整每日上限。",
			}, "\n"),
		},
		{
			Name:        "framework-guide",
			Title:       "框架使用指南",
			Description: "回答 LQBOT 功能与使用问题：先查内置资料，再按页面与工具给出可执行步骤",
			Triggers:    "怎么用,使用说明,功能,教程,帮助,入门,配置,配置项,页面,原理,怎么设置,变量,变量文档,模板",
			Tools:       `["docs_search","admin_api_routes","admin_api_get","rule_search","task_search"]`,
			Priority:    90,
			Scope:       "global",
			Content: strings.Join([]string{
				"## 回答流程",
				"1. 先 docs_search 用 2-4 个关键词检索内置资料（页面地图、变量、事件、富文本、AI 配置、排障），不要凭记忆编造功能。",
				"2. 资料不足时用 admin_api_routes 查接口清单，再用 admin_api_get 读取真实数据（敏感字段自动脱敏）。",
				"3. 结合后台页面给出操作路径：先说结论，再给「页面 → 字段 → 操作」步骤。",
				"",
				"## 常用页面索引",
				"- 规则：/rules（匹配方式 + 条件 + 动作）；合集 /rules/collections；版本历史在规则详情。",
				"- AI：/ai（模型、触发、记忆、生图）；技能在悬浮窗「技能管理」。",
				"- 数据：/kv 自定义数据、/media 素材库（可拖拽上传）、/users 用户（详情为独立页）、/groups 群管理（含群档案与平台群管理）。",
				"- 消息：/tasks 定时任务、/push 推送中心、/chat 聊天历史、/webhooks 出站回调、/extapi 开放 API。",
				"- 运维：/dashboard 仪表盘、/logs 日志、/notices 通知、/backup 导入导出、/config 配置中心。",
				"",
				"## 回答规范",
				"- 涉及可执行操作时给出准确页面名与字段名，不要只给概念解释。",
				"- 不确定的能力先查资料或接口，仍不确定就说明缺少哪项信息，不要编造。",
				"- 不输出 API Key、Token、密码等敏感值；后台展示的掩码值不要尝试还原。",
			}, "\n"),
		},
	}
}
