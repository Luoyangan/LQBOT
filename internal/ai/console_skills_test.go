package ai

import (
	"strings"
	"testing"

	"lqbot/internal/model"
)

// TestConsoleSkillSeedAndIndex 校验内置技能写入与索引注入。
func TestConsoleSkillSeedAndIndex(t *testing.T) {
	svc := newTestService(t)

	var count int64
	if err := svc.store.GORM().Model(&model.AgentSkill{}).Count(&count).Error; err != nil {
		t.Fatalf("统计技能失败: %v", err)
	}
	if count == 0 {
		t.Fatal("首次启动应写入内置技能")
	}
	idx := svc.consoleSkillIndex()
	if !strings.Contains(idx, "signin-rule") || !strings.Contains(idx, "rule-debug") || !strings.Contains(idx, "image-gen") {
		t.Fatalf("技能索引缺少内置技能: %q", idx)
	}
	if !strings.Contains(idx, "skill_read") {
		t.Fatalf("技能索引应提示用 skill_read 加载: %q", idx)
	}
	body := svc.runConsoleSkillRead(`{"name":"image-gen"}`)
	if !strings.Contains(body, "image_generate") || !strings.Contains(body, "reference") {
		t.Fatalf("生图技能正文异常: %q", body)
	}
}

// TestConsoleSkillSeedFillMissing 校验内置技能按名称补齐，且不覆盖已有修改。
func TestConsoleSkillSeedFillMissing(t *testing.T) {
	svc := newTestService(t)
	if err := svc.store.GORM().Model(&model.AgentSkill{}).Where("name = ?", "rule-debug").
		Update("title", "自定义标题").Error; err != nil {
		t.Fatalf("修改内置技能失败: %v", err)
	}
	if err := svc.store.GORM().Where("name = ?", "image-gen").Delete(&model.AgentSkill{}).Error; err != nil {
		t.Fatalf("删除内置技能失败: %v", err)
	}
	svc.seedConsoleSkills()

	var row model.AgentSkill
	if err := svc.store.GORM().Where("name = ?", "image-gen").First(&row).Error; err != nil {
		t.Fatal("缺失的内置技能应在启动时补齐")
	}
	var edited model.AgentSkill
	if err := svc.store.GORM().Where("name = ?", "rule-debug").First(&edited).Error; err != nil {
		t.Fatalf("读取内置技能失败: %v", err)
	}
	if edited.Title != "自定义标题" {
		t.Fatalf("不应覆盖已有技能修改: %q", edited.Title)
	}
}

// TestConsoleSkillSearchAndRead 校验检索与正文读取。
func TestConsoleSkillSearchAndRead(t *testing.T) {
	svc := newTestService(t)

	out := svc.runConsoleSkillSearch(`{"query":"签到"}`)
	if !strings.Contains(out, "signin-rule") || !strings.Contains(out, "skill_read") {
		t.Fatalf("检索结果异常: %q", out)
	}

	body := svc.runConsoleSkillRead(`{"name":"signin-rule"}`)
	if !strings.Contains(body, "db_incr") || !strings.Contains(body, "last_date") {
		t.Fatalf("技能正文异常: %q", body)
	}

	if miss := svc.runConsoleSkillRead(`{"name":"不存在"}`); !strings.Contains(miss, "未找到") {
		t.Fatalf("未命中提示异常: %q", miss)
	}
}

// TestConsoleSkillCRUD 校验技能的增删改查与标识校验。
func TestConsoleSkillCRUD(t *testing.T) {
	svc := newTestService(t)

	saved, err := svc.ConsoleSkillSave(model.AgentSkill{
		Name: "  Hello-World  ", Title: "示例技能", Description: "说明",
		Triggers: "测试", Content: "## 步骤\n1. 先做这个", Enabled: true, Priority: 60,
	})
	if err != nil {
		t.Fatalf("新建技能失败: %v", err)
	}
	if saved.Name != "hello-world" {
		t.Fatalf("技能标识应归一化为小写: %q", saved.Name)
	}
	if _, err := svc.ConsoleSkillSave(model.AgentSkill{Name: "hello-world", Title: "重复", Content: "x"}); err == nil {
		t.Fatal("重复标识应被拒绝")
	}
	if _, err := svc.ConsoleSkillSave(model.AgentSkill{Name: "Bad Name", Title: "非法", Content: "x"}); err == nil {
		t.Fatal("非法标识应被拒绝")
	}

	items, total, err := svc.ConsoleSkills("hello", 1, 10)
	if err != nil || total != 1 || len(items) != 1 {
		t.Fatalf("列表查询异常: total=%d items=%d err=%v", total, len(items), err)
	}
	if items[0].Content != "" {
		t.Fatal("列表不应返回技能正文")
	}

	if err := svc.ConsoleSkillSetEnabled(saved.ID, false); err != nil {
		t.Fatalf("停用失败: %v", err)
	}
	got, err := svc.ConsoleSkillGet(saved.ID)
	if err != nil || got.Enabled {
		t.Fatalf("停用未生效: %+v err=%v", got, err)
	}

	saved.Title = "改名后的技能"
	if _, err := svc.ConsoleSkillSave(*saved); err != nil {
		t.Fatalf("更新失败: %v", err)
	}
	got, _ = svc.ConsoleSkillGet(saved.ID)
	if got.Title != "改名后的技能" {
		t.Fatalf("更新未生效: %+v", got)
	}

	if err := svc.ConsoleSkillDelete(saved.ID); err != nil {
		t.Fatalf("删除失败: %v", err)
	}
	if _, err := svc.ConsoleSkillGet(saved.ID); err == nil {
		t.Fatal("删除后仍能读到技能")
	}
}

// TestConsoleSkillToolWhitelist 校验技能工具白名单解析与核心工具豁免。
func TestConsoleSkillToolWhitelist(t *testing.T) {
	svc := newTestService(t)
	set := svc.consoleSkillToolSet(`{"name":"signin-rule"}`)
	if !set["rule_save"] || !set["query_database"] {
		t.Fatalf("内置技能白名单解析失败: %+v", set)
	}
	if !consoleSkillToolAllowed(toolConsoleSkillRead, set) || !consoleSkillToolAllowed(toolConsoleTodo, set) {
		t.Fatal("技能与流程控制工具应始终可用")
	}
	if consoleSkillToolAllowed("user_search", set) {
		t.Fatal("白名单外工具应被拒绝")
	}
	if got := svc.consoleSkillToolSet(`{"name":"不存在"}`); got != nil {
		t.Fatalf("未知技能不应返回白名单: %+v", got)
	}

	// 历史配置里写成动作名的白名单应视为未配置，不能锁死流程。
	var legacy model.AgentSkill
	if err := svc.store.GORM().Where("name = ?", "signin-rule").First(&legacy).Error; err != nil {
		t.Fatalf("读取内置技能失败: %v", err)
	}
	if err := svc.store.GORM().Model(&model.AgentSkill{}).Where("id = ?", legacy.ID).
		Update("tools", `["db_get","db_incr"]`).Error; err != nil {
		t.Fatalf("写入历史白名单失败: %v", err)
	}
	if got := svc.consoleSkillToolSet(`{"name":"signin-rule"}`); got != nil {
		t.Fatalf("历史动作名白名单应被忽略: %+v", got)
	}
}

// TestConsoleSkillExportImport 校验导出与按 name 覆盖导入。
func TestConsoleSkillExportImport(t *testing.T) {
	svc := newTestService(t)
	bundle, err := svc.ExportConsoleSkills()
	if err != nil || len(bundle.Skills) == 0 {
		t.Fatalf("导出失败: len=%d err=%v", len(bundle.Skills), err)
	}
	if bundle.Skills[0].Content == "" {
		t.Fatal("导出应包含技能正文")
	}

	// 新增一个技能后重复导入：第一次新增，第二次更新。
	incoming := ConsoleSkillBundle{Version: 1, Skills: []model.AgentSkill{{
		Name: "import-demo", Title: "导入示例", Description: "说明", Content: "步骤",
		Enabled: true, Priority: 40, Scope: "global",
	}}}
	created, updated, err := svc.ImportConsoleSkills(incoming)
	if err != nil || created != 1 || updated != 0 {
		t.Fatalf("首次导入异常: created=%d updated=%d err=%v", created, updated, err)
	}
	incoming.Skills[0].Title = "导入示例（更新）"
	created, updated, err = svc.ImportConsoleSkills(incoming)
	if err != nil || created != 0 || updated != 1 {
		t.Fatalf("重复导入异常: created=%d updated=%d err=%v", created, updated, err)
	}
	var row model.AgentSkill
	if err := svc.store.GORM().Where("name = ?", "import-demo").First(&row).Error; err != nil {
		t.Fatalf("导入技能未落库: %v", err)
	}
	if row.Title != "导入示例（更新）" {
		t.Fatalf("重复导入未覆盖: %q", row.Title)
	}
}

// TestConsoleSkillDisabled 校验停用技能后不再进入索引与检索。
func TestConsoleSkillDisabled(t *testing.T) {
	svc := newTestService(t)
	if err := svc.store.GORM().Model(&model.AgentSkill{}).
		Where("name = ?", "signin-rule").Update("enabled", false).Error; err != nil {
		t.Fatalf("停用技能失败: %v", err)
	}
	if idx := svc.consoleSkillIndex(); strings.Contains(idx, "signin-rule") {
		t.Fatalf("停用技能不应出现在索引: %q", idx)
	}
	if out := svc.runConsoleSkillSearch(`{"query":"签到"}`); strings.Contains(out, "signin-rule") {
		t.Fatalf("停用技能不应被检索到: %q", out)
	}
}
