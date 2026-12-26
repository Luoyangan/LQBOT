package flow

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// FlowInput 流程创建 / 更新入参（管理后台 JSON 体）。
type FlowInput struct {
	Name         string `json:"name"`          // 流程名称（必填）
	Remark       string `json:"remark"`        // 备注
	CancelWords  string `json:"cancel_words"`  // 取消词（逗号/换行分隔，空 = 默认「取消」）
	CancelReply  string `json:"cancel_reply"`  // 取消确认文案
	TimeoutSec   int    `json:"timeout_sec"`   // 默认步骤超时秒数
	TimeoutReply string `json:"timeout_reply"` // 默认超时提示
	Steps        []Step `json:"steps"`         // 步骤列表（至少 1 步）
	Enabled      bool   `json:"enabled"`
}

// validate 校验入参并归一。
func (in *FlowInput) validate() error {
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" {
		return fmt.Errorf("flow: 流程名称不能为空")
	}
	if len([]rune(in.Name)) > 128 {
		return fmt.Errorf("flow: 流程名称过长")
	}
	if in.TimeoutSec < 0 || in.TimeoutSec > 7*24*3600 {
		return fmt.Errorf("flow: 超时秒数应在 0 ~ 604800 之间")
	}
	if len(in.Steps) == 0 {
		return fmt.Errorf("flow: 至少需要一个步骤")
	}
	if len(in.Steps) > MaxSteps {
		return fmt.Errorf("flow: 步骤数不能超过 %d", MaxSteps)
	}
	for i := range in.Steps {
		st := &in.Steps[i]
		st.Text = strings.TrimRight(st.Text, "\r\n")
		if strings.TrimSpace(st.Text) == "" {
			return fmt.Errorf("flow: 第 %d 步的消息文本不能为空", i+1)
		}
		st.VarName = strings.TrimSpace(st.VarName)
		if st.VarName != "" && !validVarName(st.VarName) {
			return fmt.Errorf("flow: 第 %d 步的变量名 %q 非法（字母数字下划线）", i+1, st.VarName)
		}
		if st.TimeoutSec < 0 || st.TimeoutSec > 7*24*3600 {
			return fmt.Errorf("flow: 第 %d 步超时秒数应在 0 ~ 604800 之间", i+1)
		}
	}
	return nil
}

// validVarName 变量名约束：字母数字下划线。
func validVarName(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '_':
		default:
			return false
		}
	}
	return true
}

// CreateFlow 创建流程定义并重载内存快照。
func (s *Service) CreateFlow(in FlowInput) (*FlowDef, error) {
	if err := in.validate(); err != nil {
		return nil, err
	}
	raw, err := json.Marshal(in.Steps)
	if err != nil {
		return nil, fmt.Errorf("flow: 步骤序列化失败: %w", err)
	}
	f := &FlowDef{
		Name:         in.Name,
		Remark:       strings.TrimSpace(in.Remark),
		CancelWords:  strings.TrimSpace(in.CancelWords),
		CancelReply:  strings.TrimSpace(in.CancelReply),
		TimeoutSec:   in.TimeoutSec,
		TimeoutReply: strings.TrimSpace(in.TimeoutReply),
		Steps:        string(raw),
		Enabled:      in.Enabled,
	}
	if err := s.db.Create(f).Error; err != nil {
		return nil, fmt.Errorf("flow: 创建流程失败: %w", err)
	}
	if err := s.Reload(); err != nil {
		return f, err
	}
	return f, nil
}

// UpdateFlow 更新流程定义并重载内存快照。
func (s *Service) UpdateFlow(id uint64, in FlowInput) (*FlowDef, error) {
	var f FlowDef
	if err := s.db.First(&f, id).Error; err != nil {
		return nil, fmt.Errorf("flow: 流程不存在")
	}
	if err := in.validate(); err != nil {
		return nil, err
	}
	raw, err := json.Marshal(in.Steps)
	if err != nil {
		return nil, fmt.Errorf("flow: 步骤序列化失败: %w", err)
	}
	f.Name = in.Name
	f.Remark = strings.TrimSpace(in.Remark)
	f.CancelWords = strings.TrimSpace(in.CancelWords)
	f.CancelReply = strings.TrimSpace(in.CancelReply)
	f.TimeoutSec = in.TimeoutSec
	f.TimeoutReply = strings.TrimSpace(in.TimeoutReply)
	f.Steps = string(raw)
	f.Enabled = in.Enabled
	if err := s.db.Save(&f).Error; err != nil {
		return nil, fmt.Errorf("flow: 保存流程失败: %w", err)
	}
	// 已有等待中的会话按新步骤继续（步骤数变化时由状态机自愈：越界即终止）
	if err := s.Reload(); err != nil {
		return &f, err
	}
	return &f, nil
}

// DeleteFlow 删除流程定义，同时静默取消其等待中的会话。
func (s *Service) DeleteFlow(id uint64) error {
	res := s.db.Delete(&FlowDef{}, id)
	if res.Error != nil {
		return fmt.Errorf("flow: 删除流程失败: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return fmt.Errorf("flow: 流程不存在")
	}
	s.cancelWaitingByFlow(id)
	if err := s.Reload(); err != nil {
		return err
	}
	return nil
}

// SetFlowEnabled 启用 / 停用流程（停用不删除，等待中的会话在用户下一条消息上静默终止）。
func (s *Service) SetFlowEnabled(id uint64, on bool) error {
	res := s.db.Model(&FlowDef{}).Where("id = ?", id).Update("enabled", on)
	if res.Error != nil {
		return fmt.Errorf("flow: 更新流程状态失败: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return fmt.Errorf("flow: 流程不存在")
	}
	return s.Reload()
}

// cancelWaitingByFlow 取消某流程全部等待中的会话。
func (s *Service) cancelWaitingByFlow(flowID uint64) {
	now := s.nowFn()
	s.db.Model(&Session{}).
		Where("flow_id = ? AND status = ?", flowID, StatusWaiting).
		Updates(map[string]any{"status": StatusCanceled, "finished_at": now, "updated_at": now})
}

// flowView 流程列表视图（附步骤数）。
type flowView struct {
	FlowDef
	StepCount int `json:"step_count"`
}

// ListFlows 全部流程（按 id 倒序）。
func (s *Service) ListFlows() ([]flowView, error) {
	var list []FlowDef
	if err := s.db.Order("id DESC").Find(&list).Error; err != nil {
		return nil, fmt.Errorf("flow: 查询流程失败: %w", err)
	}
	out := make([]flowView, 0, len(list))
	for _, f := range list {
		out = append(out, flowView{FlowDef: f, StepCount: len(f.StepList())})
	}
	return out, nil
}

// GetFlow 单个流程。
func (s *Service) GetFlow(id uint64) (*FlowDef, error) {
	var f FlowDef
	if err := s.db.First(&f, id).Error; err != nil {
		return nil, fmt.Errorf("flow: 流程不存在")
	}
	return &f, nil
}

// sessionView 会话列表视图（vars 已反序列化，便于前端展示）。
type sessionView struct {
	ID         uint64            `json:"id"`
	BotID      string            `json:"bot_id"`
	UserID     string            `json:"user_id"`
	Scene      string            `json:"scene"`
	PeerID     string            `json:"peer_id"`
	GroupID    string            `json:"group_id"`
	FlowID     uint64            `json:"flow_id"`
	FlowName   string            `json:"flow_name"`
	StepIndex  int               `json:"step_index"`
	Status     string            `json:"status"`
	Vars       map[string]any    `json:"vars"`
	LastMsg    string            `json:"last_msg"`
	ExpireAt   time.Time         `json:"expire_at"`
	CreatedAt  time.Time         `json:"created_at"`
	UpdatedAt  time.Time         `json:"updated_at"`
	FinishedAt *time.Time        `json:"finished_at"`
}

// ListSessions 分页查询会话实例（status 为空查全部）。
func (s *Service) ListSessions(status string, limit, offset int) ([]sessionView, int64, error) {
	q := s.db.Model(&Session{})
	if status = strings.TrimSpace(status); status != "" {
		q = q.Where("status = ?", status)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("flow: 统计会话失败: %w", err)
	}
	if limit <= 0 {
		limit = 20
	}
	var list []Session
	if err := q.Order("id DESC").Limit(limit).Offset(offset).Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("flow: 查询会话失败: %w", err)
	}
	out := make([]sessionView, 0, len(list))
	for _, r := range list {
		out = append(out, sessionView{
			ID: r.ID, BotID: r.BotID, UserID: r.UserID, Scene: r.Scene, PeerID: r.PeerID,
			GroupID: r.GroupID, FlowID: r.FlowID, FlowName: r.FlowName,
			StepIndex: r.StepIndex, Status: r.Status, Vars: r.VarMap(), LastMsg: r.LastMsg,
			ExpireAt: r.ExpireAt, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt, FinishedAt: r.FinishedAt,
		})
	}
	return out, total, nil
}

// CancelSession 管理端取消会话（仅等待中的会话可取消）。
func (s *Service) CancelSession(id uint64) error {
	var sess Session
	if err := s.db.First(&sess, id).Error; err != nil {
		return fmt.Errorf("flow: 会话不存在")
	}
	if !s.finishSession(&sess, StatusCanceled, "") {
		return fmt.Errorf("flow: 会话不在等待中，无法取消")
	}
	return nil
}
