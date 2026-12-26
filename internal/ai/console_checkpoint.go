package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"lqbot/internal/model"

	"gorm.io/gorm"
)

// 写操作检查点：写前快照 + 一键回滚。
// 快照存整行 JSON，回滚时整体覆盖（新建操作则删除），可撤销误改。
type consoleSnapshot struct {
	Table  string
	Ref    string
	Before string
}

// consoleSnapshotBefore 在执行写操作前采集目标行快照。
func (s *Service) consoleSnapshotBefore(act *consoleAction) consoleSnapshot {
	var cp consoleSnapshot
	switch act.Tool {
	case toolConsoleRuleToggle:
		var in struct {
			RuleID   uint64 `json:"rule_id"`
			RuleName string `json:"rule_name"`
		}
		if decodeArgs(act.Args, &in) != nil {
			return cp
		}
		r, err := s.findConsoleRule(in.RuleID, in.RuleName)
		if err != nil {
			return cp
		}
		cp.Table, cp.Ref, cp.Before = "rules", strconv.FormatUint(uint64(r.ID), 10), mustJSON(r)
	case toolConsoleRuleSave:
		in, err := decodeConsoleRuleInput(act.Args)
		if err != nil {
			return cp
		}
		cp.Table = "rules"
		if in.ID > 0 {
			var r model.Rule
			if err := s.store.GORM().First(&r, "id = ?", in.ID).Error; err == nil {
				cp.Ref, cp.Before = strconv.FormatUint(uint64(r.ID), 10), mustJSON(&r)
			}
		}
	case toolConsoleRuleDelete:
		var in struct {
			RuleID   uint64 `json:"rule_id"`
			RuleName string `json:"rule_name"`
		}
		if decodeArgs(act.Args, &in) != nil {
			return cp
		}
		if r, err := s.findConsoleRule(in.RuleID, in.RuleName); err == nil {
			cp.Table, cp.Ref, cp.Before = "rules", strconv.FormatUint(uint64(r.ID), 10), mustJSON(r)
		}
	case toolConsoleCollDelete:
		var in struct {
			CollectionID   uint64 `json:"collection_id"`
			CollectionName string `json:"collection_name"`
		}
		if decodeArgs(act.Args, &in) != nil {
			return cp
		}
		if c, err := s.findConsoleCollection(in.CollectionID, in.CollectionName); err == nil {
			cp.Table, cp.Ref, cp.Before = "rule_collections", strconv.FormatUint(uint64(c.ID), 10), mustJSON(c)
		}
	case toolConsoleTaskDelete:
		var in struct {
			TaskID uint64 `json:"task_id"`
		}
		if decodeArgs(act.Args, &in) != nil || in.TaskID == 0 {
			return cp
		}
		var t model.ScheduledTask
		if err := s.store.GORM().First(&t, "id = ?", in.TaskID).Error; err == nil {
			cp.Table, cp.Ref, cp.Before = "scheduled_tasks", strconv.FormatUint(uint64(t.ID), 10), mustJSON(&t)
		}
	case toolConsoleUserDelete:
		var in struct {
			ID uint64 `json:"id"`
		}
		if decodeArgs(act.Args, &in) != nil || in.ID == 0 {
			return cp
		}
		var u model.User
		if err := s.store.GORM().First(&u, "id = ?", in.ID).Error; err == nil {
			cp.Table, cp.Ref, cp.Before = "users", strconv.FormatUint(uint64(u.ID), 10), mustJSON(&u)
		}
	case toolConsoleGrpDelete:
		var in struct {
			ID uint64 `json:"id"`
		}
		if decodeArgs(act.Args, &in) != nil || in.ID == 0 {
			return cp
		}
		var g model.GroupProfile
		if err := s.store.GORM().First(&g, "id = ?", in.ID).Error; err == nil {
			cp.Table, cp.Ref, cp.Before = "group_profiles", strconv.FormatUint(uint64(g.ID), 10), mustJSON(&g)
		}
	case toolConsoleChnDelete:
		var in struct {
			ID uint64 `json:"id"`
		}
		if decodeArgs(act.Args, &in) != nil || in.ID == 0 {
			return cp
		}
		var c model.Channel
		if err := s.store.GORM().First(&c, "id = ?", in.ID).Error; err == nil {
			cp.Table, cp.Ref, cp.Before = "channels", strconv.FormatUint(uint64(c.ID), 10), mustJSON(&c)
		}
	case toolConsoleKVRowDel:
		var in struct {
			RowID uint64 `json:"row_id"`
		}
		if decodeArgs(act.Args, &in) != nil || in.RowID == 0 {
			return cp
		}
		var row model.KVRow
		if err := s.store.GORM().First(&row, "id = ?", in.RowID).Error; err == nil {
			cp.Table, cp.Ref, cp.Before = "kv_rows", strconv.FormatUint(uint64(row.ID), 10), mustJSON(&row)
		}
	case toolConsoleTaskToggle:
		var in struct {
			TaskID uint64 `json:"task_id"`
		}
		if decodeArgs(act.Args, &in) != nil || in.TaskID == 0 {
			return cp
		}
		var t model.ScheduledTask
		if err := s.store.GORM().First(&t, "id = ?", in.TaskID).Error; err == nil {
			cp.Table, cp.Ref, cp.Before = "scheduled_tasks", strconv.FormatUint(uint64(t.ID), 10), mustJSON(&t)
		}
	case toolConsoleCollSave:
		in, err := decodeConsoleCollInput(act.Args)
		if err != nil {
			return cp
		}
		cp.Table = "rule_collections"
		if in.ID > 0 {
			var c model.RuleCollection
			if err := s.store.GORM().First(&c, "id = ?", in.ID).Error; err == nil {
				cp.Ref, cp.Before = strconv.FormatUint(uint64(c.ID), 10), mustJSON(&c)
			}
		}
	case toolConsoleGroupSync:
		var in struct {
			BotID   string `json:"bot_id"`
			GroupID string `json:"group_id"`
		}
		if decodeArgs(act.Args, &in) != nil {
			return cp
		}
		var g model.GroupProfile
		if err := s.store.GORM().First(&g, "bot_id = ? AND group_id = ?",
			strings.TrimSpace(in.BotID), strings.TrimSpace(in.GroupID)).Error; err == nil {
			cp.Table, cp.Ref, cp.Before = "group_profiles",
				mustJSON(map[string]string{"bot_id": g.BotID, "group_id": g.GroupID}), mustJSON(&g)
		}
	case toolConsoleKVWrite:
		var in struct {
			Table string `json:"table"`
			Key   string `json:"key"`
			BotID string `json:"bot_id"`
		}
		if decodeArgs(act.Args, &in) != nil {
			return cp
		}
		d := s.toolDeps()
		if d.KV == nil {
			return cp
		}
		t, _, err := d.KV.TableByName(strings.TrimSpace(in.Table))
		if err != nil || t == nil {
			return cp
		}
		cp.Table = "kv_rows"
		cp.Ref = mustJSON(map[string]any{
			"table_id": t.ID, "bot_id": strings.TrimSpace(in.BotID), "key": strings.TrimSpace(in.Key),
		})
		var row model.KVRow
		if s.store.GORM().Where("table_id = ? AND bot_id = ? AND key = ?",
			t.ID, strings.TrimSpace(in.BotID), strings.TrimSpace(in.Key)).First(&row).Error == nil {
			cp.Before = mustJSON(&row)
		}
	case toolConsoleKVTableSave:
		in, err := decodeConsoleKVTableInput(act.Args)
		if err != nil {
			return cp
		}
		cp.Table = "kv_tables"
		if in.ID > 0 {
			cp.Ref = strconv.FormatUint(in.ID, 10)
			var t model.KVTable
			if s.store.GORM().First(&t, "id = ?", in.ID).Error == nil {
				cp.Before = mustJSON(&t)
			}
			return cp
		}
		// 新建表没有前置快照，Ref 记录表名用于回滚定位。
		cp.Ref = strings.TrimSpace(in.Name)
	}
	return cp
}

// consoleSaveCheckpoint 写入检查点（含执行后的行状态），用于后续回滚。
func (s *Service) consoleSaveCheckpoint(act *consoleAction, cp consoleSnapshot) {
	if s.store == nil || cp.Table == "" {
		return
	}
	ref, after := s.consoleSnapshotAfter(act, cp)
	if ref != "" {
		cp.Ref = ref
	}
	s.store.GORM().Create(&model.AgentCheckpoint{
		SessionID: act.SessionID, ActionID: act.ID, Tool: act.Tool,
		Title: act.Title, Table: cp.Table, Ref: cp.Ref,
		Before: cp.Before, After: after, CreatedAt: time.Now(),
	})
}

// consoleSnapshotAfter 执行后重新定位目标行，补全新建立对象的 id。
func (s *Service) consoleSnapshotAfter(act *consoleAction, cp consoleSnapshot) (string, string) {
	switch cp.Table {
	case "rules":
		if cp.Ref != "" {
			var r model.Rule
			if s.store.GORM().First(&r, "id = ?", cp.Ref).Error == nil {
				return cp.Ref, mustJSON(&r)
			}
			return cp.Ref, ""
		}
		in, err := decodeConsoleRuleInput(act.Args)
		if err != nil {
			return "", ""
		}
		r, err := buildConsoleRule(nil, in)
		if err != nil {
			return "", ""
		}
		var found model.Rule
		if s.store.GORM().Where("name = ? AND scope = ? AND bot_id = ?", r.Name, r.Scope, r.BotID).
			Order("id DESC").First(&found).Error == nil {
			return strconv.FormatUint(uint64(found.ID), 10), mustJSON(&found)
		}
	case "rule_collections":
		if cp.Ref != "" {
			var c model.RuleCollection
			if s.store.GORM().First(&c, "id = ?", cp.Ref).Error == nil {
				return cp.Ref, mustJSON(&c)
			}
			return cp.Ref, ""
		}
		in, err := decodeConsoleCollInput(act.Args)
		if err != nil {
			return "", ""
		}
		c, err := buildConsoleCollection(nil, in)
		if err != nil {
			return "", ""
		}
		var found model.RuleCollection
		if s.store.GORM().Where("name = ? AND scope = ? AND bot_id = ?", c.Name, c.Scope, c.BotID).
			Order("id DESC").First(&found).Error == nil {
			return strconv.FormatUint(uint64(found.ID), 10), mustJSON(&found)
		}
	case "scheduled_tasks":
		if cp.Ref != "" {
			var t model.ScheduledTask
			if s.store.GORM().First(&t, "id = ?", cp.Ref).Error == nil {
				return cp.Ref, mustJSON(&t)
			}
		}
	case "group_profiles":
		var ref struct {
			BotID   string `json:"bot_id"`
			GroupID string `json:"group_id"`
		}
		if json.Unmarshal([]byte(cp.Ref), &ref) != nil {
			return cp.Ref, ""
		}
		var g model.GroupProfile
		if s.store.GORM().First(&g, "bot_id = ? AND group_id = ?", ref.BotID, ref.GroupID).Error == nil {
			return cp.Ref, mustJSON(&g)
		}
	case "kv_rows":
		var ref struct {
			TableID uint64 `json:"table_id"`
			BotID   string `json:"bot_id"`
			Key     string `json:"key"`
		}
		if json.Unmarshal([]byte(cp.Ref), &ref) != nil {
			return cp.Ref, ""
		}
		var row model.KVRow
		if err := s.store.GORM().Where("table_id = ? AND bot_id = ? AND key = ?", ref.TableID, ref.BotID, ref.Key).
			First(&row).Error; err == nil {
			return cp.Ref, mustJSON(&row)
		}
	case "kv_tables":
		var t model.KVTable
		if id, err := strconv.ParseUint(strings.TrimSpace(cp.Ref), 10, 64); err == nil && id > 0 {
			if s.store.GORM().First(&t, "id = ?", id).Error == nil {
				return cp.Ref, mustJSON(&t)
			}
		} else if strings.TrimSpace(cp.Ref) != "" {
			if s.store.GORM().First(&t, "name = ?", strings.TrimSpace(cp.Ref)).Error == nil {
				return cp.Ref, mustJSON(&t)
			}
		}
	}
	return cp.Ref, ""
}

// ConsoleCheckpoints 列出会话最近的检查点（供回滚面板）。
func (s *Service) ConsoleCheckpoints(sessionID string, limit int) []model.AgentCheckpoint {
	if s.store == nil {
		return nil
	}
	if limit <= 0 || limit > 100 {
		limit = 30
	}
	var rows []model.AgentCheckpoint
	s.store.GORM().Where("session_id = ?", strings.TrimSpace(sessionID)).
		Order("id DESC").Limit(limit).Find(&rows)
	return rows
}

// ConsoleRollback 回滚指定检查点：恢复快照或删除新建对象。
func (s *Service) ConsoleRollback(ctx context.Context, sessionID string, checkpointID uint64) (string, error) {
	if s.store == nil {
		return "", errors.New("ai: 存储未就绪")
	}
	var cp model.AgentCheckpoint
	if err := s.store.GORM().First(&cp, "id = ?", checkpointID).Error; err != nil {
		return "", errors.New("检查点不存在")
	}
	if strings.TrimSpace(cp.SessionID) != "" && cp.SessionID != strings.TrimSpace(sessionID) {
		return "", errors.New("无权回滚该检查点")
	}
	if cp.RolledBack {
		return "", errors.New("该操作已回滚过")
	}
	var dest any
	switch cp.Table {
	case "rules":
		dest = &model.Rule{}
	case "rule_collections":
		dest = &model.RuleCollection{}
	case "scheduled_tasks":
		dest = &model.ScheduledTask{}
	case "group_profiles":
		dest = &model.GroupProfile{}
	case "users":
		dest = &model.User{}
	case "channels":
		dest = &model.Channel{}
	case "kv_rows":
		dest = &model.KVRow{}
	case "kv_tables":
		dest = &model.KVTable{}
	default:
		return "", errors.New("该操作不支持回滚")
	}
	if err := s.restoreSnapshot(dest, cp.Before, cp.After); err != nil {
		return "", err
	}
	// 回滚「新建数据表」时，连带删除该表下的数据行。
	if cp.Table == "kv_tables" && strings.TrimSpace(cp.Before) == "" && strings.TrimSpace(cp.After) != "" {
		var meta struct {
			ID uint64 `json:"id"`
		}
		if json.Unmarshal([]byte(cp.After), &meta) == nil && meta.ID > 0 {
			s.store.GORM().Where("table_id = ?", meta.ID).Delete(&model.KVRow{})
		}
	}
	s.store.GORM().Model(&model.AgentCheckpoint{}).Where("id = ?", cp.ID).
		Update("rolled_back", true)
	if d := s.toolDeps(); d.ReloadRules != nil && (cp.Table == "rules" || cp.Table == "rule_collections") {
		_ = d.ReloadRules()
	}
	if cp.Table == "scheduled_tasks" {
		if id, err := strconv.ParseUint(strings.TrimSpace(cp.Ref), 10, 64); err == nil && id > 0 {
			if d := s.toolDeps(); d.ReloadTask != nil {
				d.ReloadTask(id)
			}
		}
	}
	reply := fmt.Sprintf("已回滚：%s", cp.Title)
	s.auditConsoleWrite("rollback", cp.Title, reply)
	return reply, nil
}

// restoreSnapshot 用快照覆盖目标表：无快照表示新建，按 After 中的 id 删除。
func (s *Service) restoreSnapshot(dest any, before, after string) error {
	return s.store.GORM().Transaction(func(tx *gorm.DB) error {
		if strings.TrimSpace(before) == "" {
			if strings.TrimSpace(after) == "" {
				return nil
			}
			var meta struct {
				ID uint64 `json:"id"`
			}
			if err := json.Unmarshal([]byte(after), &meta); err != nil || meta.ID == 0 {
				return errors.New("无法定位新建对象，回滚失败")
			}
			return tx.Delete(dest, "id = ?", meta.ID).Error
		}
		if err := json.Unmarshal([]byte(before), dest); err != nil {
			return errors.New("快照解析失败")
		}
		return tx.Save(dest).Error
	})
}

// mustJSON 序列化为字符串，失败返回空串。
func mustJSON(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return ""
	}
	return string(b)
}
