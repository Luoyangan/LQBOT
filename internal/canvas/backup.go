// 画布模板的全量备份导入导出（挂到 backup.Service 的 extras 扩展点）。
//
// 导出保留模板 ID：规则动作里的 template_id 与模板 ID 关联，保留 ID 才能在
// 导入后继续命中同一模板。导入时按 ID 覆盖本地同 ID 模板，本地不存在则按原 ID 新建。
package canvas

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"

	"lqbot/internal/model"
)

// ExportRecords 导出全部画布模板（按 id 排序，供 backup 扩展点调用）。
func (s *Service) ExportRecords() (any, error) {
	rows := make([]model.CanvasTemplate, 0, 16)
	if err := s.store.GORM().Order("id").Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("canvas: 导出模板失败: %w", err)
	}
	return rows, nil
}

// ImportRecords 导入模板记录：先整体校验，再在事务内写入。
// tx 由 backup 导入主流程传入，保证与其他模块同事务；为 nil 时自建事务（单元测试用）。
// 返回写入条数；任一条校验失败会整体回滚并返回带序号的错误。
func (s *Service) ImportRecords(tx *gorm.DB, raw json.RawMessage) (int, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return 0, nil
	}
	var rows []model.CanvasTemplate
	if err := json.Unmarshal(raw, &rows); err != nil {
		return 0, fmt.Errorf("canvas: 解析模板数据失败: %w", err)
	}
	if len(rows) == 0 {
		return 0, nil
	}

	// 先校验并归一化（补齐默认值、拒绝非法模板），避免写一半才发现错误。
	normalized := make([]model.CanvasTemplate, 0, len(rows))
	for i, r := range rows {
		tpl := &Template{
			Name:       strings.TrimSpace(r.Name),
			Width:      r.Width,
			Height:     r.Height,
			Background: r.Background,
			Script:     r.Script,
			Enabled:    r.Enabled,
			Remark:     r.Remark,
		}
		if rawLayers := strings.TrimSpace(r.Layers); rawLayers != "" {
			if err := json.Unmarshal([]byte(rawLayers), &tpl.Layers); err != nil {
				return 0, fmt.Errorf("canvas: 第 %d 个模板（%s）图层 JSON 无效: %w", i+1, r.Name, err)
			}
		}
		tpl.Normalize()
		if fe := Validate(tpl); len(fe) > 0 {
			return 0, fmt.Errorf("canvas: 第 %d 个模板（%s）校验失败: %s", i+1, r.Name, fe[0].Message)
		}
		layers, err := MarshalLayers(tpl.Layers)
		if err != nil {
			return 0, fmt.Errorf("canvas: 第 %d 个模板（%s）图层序列化失败: %w", i+1, r.Name, err)
		}
		r.Name = tpl.Name
		r.Script = tpl.Script
		r.Layers = layers
		if r.Version <= 0 {
			r.Version = 1
		}
		r.UpdatedAt = time.Now()
		normalized = append(normalized, r)
	}

	count := 0
	write := func(tx *gorm.DB) error {
		for _, r := range normalized {
			if r.ID > 0 {
				var exist model.CanvasTemplate
				err := tx.Select("id").First(&exist, r.ID).Error
				switch {
				case err == nil:
					res := tx.Model(&model.CanvasTemplate{}).Where("id = ?", r.ID).
						Select("name", "width", "height", "background", "script", "layers", "version", "enabled", "remark", "updated_at").
						Updates(&r)
					if res.Error != nil {
						return fmt.Errorf("canvas: 覆盖模板 #%d 失败: %w", r.ID, res.Error)
					}
				case errors.Is(err, gorm.ErrRecordNotFound):
					if err := tx.Create(&r).Error; err != nil {
						return fmt.Errorf("canvas: 导入模板 #%d 失败: %w", r.ID, err)
					}
				default:
					return fmt.Errorf("canvas: 查询模板 #%d 失败: %w", r.ID, err)
				}
			} else if err := tx.Create(&r).Error; err != nil {
				return fmt.Errorf("canvas: 导入模板（%s）失败: %w", r.Name, err)
			}
			count++
		}
		return nil
	}
	var err error
	if tx != nil {
		err = write(tx)
	} else {
		err = s.store.GORM().Transaction(write)
	}
	if err != nil {
		return 0, err
	}
	s.InvalidateAll()
	return count, nil
}

// InvalidateAll 清空进程内模板缓存（批量导入后调用）。
func (s *Service) InvalidateAll() {
	s.mu.Lock()
	s.cache = map[uint64]*Template{}
	s.mu.Unlock()
}
