package canvas

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"gorm.io/gorm"

	"lqbot/internal/model"
	"lqbot/internal/storage"
)

// 服务级错误。
var (
	// ErrNotFound 模板不存在。
	ErrNotFound = errors.New("canvas: 模板不存在")
	// ErrVersionConflict 乐观锁冲突（模板已被其它窗口保存）。
	ErrVersionConflict = errors.New("canvas: 模板已被其他窗口修改，请刷新后重试")
)

// 默认画布尺寸（新建时未填尺寸）。
const (
	DefaultWidth  = 1080
	DefaultHeight = 1440
)

// Input 新建 / 保存模板入参。
type Input struct {
	Name       string  `json:"name"`
	Width      int     `json:"width"`
	Height     int     `json:"height"`
	Background string  `json:"background"`
	Script     string  `json:"script"`
	Layers     []Layer `json:"layers"`
	Enabled    bool    `json:"enabled"`
	Remark     string  `json:"remark"`
	Version    int     `json:"version"`
}

// UsageRef 引用模板的一条规则。
type UsageRef struct {
	ID      uint64 `json:"id"`
	Name    string `json:"name"`
	Enabled bool   `json:"enabled"`
}

// Service 画布模板服务：持久化 + 渲染 + 结果投递。
type Service struct {
	store      storage.SQLStore
	log        *slog.Logger
	fonts      *fontManager
	httpClient *http.Client
	now        func() time.Time

	mu        sync.RWMutex
	mediaPath func(id uint64) (string, bool)
	publish   func(name string, data []byte) (ref string, err error)
	cache     map[uint64]*Template
}

// New 创建服务并建表。
func New(store storage.SQLStore, log *slog.Logger) (*Service, error) {
	if store == nil {
		return nil, fmt.Errorf("canvas: 存储未就绪")
	}
	if log == nil {
		log = slog.Default()
	}
	if err := store.GORM().AutoMigrate(&model.CanvasTemplate{}); err != nil {
		return nil, fmt.Errorf("canvas: 建表失败: %w", err)
	}
	s := &Service{store: store, log: log, cache: map[uint64]*Template{}, now: time.Now}
	s.fonts = newFontManager(func(id uint64) (string, bool) { return s.mediaFilePath(id) })
	return s, nil
}

// SetMediaPath 注入素材库路径解析（素材 id → 本机文件路径）。
func (s *Service) SetMediaPath(fn func(id uint64) (string, bool)) {
	s.mu.Lock()
	s.mediaPath = fn
	s.mu.Unlock()
}

// SetPublisher 注入渲染结果投递（写入素材库并返回 media://<id>）。
func (s *Service) SetPublisher(fn func(name string, data []byte) (string, error)) {
	s.mu.Lock()
	s.publish = fn
	s.mu.Unlock()
}

// SetHTTPClient 注入远程图片下载客户端（默认走 egress 受限客户端）。
func (s *Service) SetHTTPClient(c *http.Client) {
	s.mu.Lock()
	s.httpClient = c
	s.mu.Unlock()
}

// mediaFilePath 取素材库文件路径。
func (s *Service) mediaFilePath(id uint64) (string, bool) {
	s.mu.RLock()
	fn := s.mediaPath
	s.mu.RUnlock()
	if fn == nil || id == 0 {
		return "", false
	}
	return fn(id)
}

// List 模板列表（按更新时间倒序）。
func (s *Service) List(keyword string, enabled *bool, limit, offset int) ([]model.CanvasTemplate, int64, error) {
	like := "%" + strings.TrimSpace(keyword) + "%"
	build := func() *gorm.DB {
		q := s.store.GORM().Model(&model.CanvasTemplate{})
		if strings.TrimSpace(keyword) != "" {
			q = q.Where("name LIKE ? OR remark LIKE ?", like, like)
		}
		if enabled != nil {
			q = q.Where("enabled = ?", *enabled)
		}
		return q
	}
	var total int64
	if err := build().Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("canvas: 统计模板失败: %w", err)
	}
	if limit <= 0 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	rows := make([]model.CanvasTemplate, 0, limit)
	if err := build().Order("updated_at DESC, id DESC").Limit(limit).Offset(offset).Find(&rows).Error; err != nil {
		return nil, 0, fmt.Errorf("canvas: 查询模板失败: %w", err)
	}
	return rows, total, nil
}

// Get 取模板记录。
func (s *Service) Get(id uint64) (*model.CanvasTemplate, error) {
	var m model.CanvasTemplate
	if err := s.store.GORM().Where("id = ?", id).First(&m).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("canvas: 查询模板失败: %w", err)
	}
	return &m, nil
}

// Template 取运行期模板（进程内按 id 缓存，保存/删除时失效）。
func (s *Service) Template(id uint64) (*Template, error) {
	s.mu.RLock()
	if t, ok := s.cache[id]; ok {
		s.mu.RUnlock()
		return t, nil
	}
	s.mu.RUnlock()
	m, err := s.Get(id)
	if err != nil {
		return nil, err
	}
	t, err := ParseTemplate(m)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	s.cache[id] = t
	s.mu.Unlock()
	return t, nil
}

// FindByName 按名称查找启用中的模板（重名取最新）。
func (s *Service) FindByName(name string) (*model.CanvasTemplate, error) {
	var m model.CanvasTemplate
	err := s.store.GORM().Where("name = ? AND enabled = ?", strings.TrimSpace(name), true).
		Order("updated_at DESC, id DESC").First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("canvas: 查询模板失败: %w", err)
	}
	return &m, nil
}

// Resolve 把「模板 id 或名称」解析为运行期模板。
func (s *Service) Resolve(ref string) (*Template, error) {
	v := strings.TrimSpace(ref)
	if v == "" {
		return nil, fmt.Errorf("canvas: 模板不能为空")
	}
	if id, err := strconv.ParseUint(v, 10, 64); err == nil && id > 0 {
		return s.Template(id)
	}
	m, err := s.FindByName(v)
	if err != nil {
		return nil, err
	}
	return s.Template(m.ID)
}

// TemplateSize 返回模板画布的原始宽高（供动作层生成 Markdown 图片的 #宽px #高px 标记）。
func (s *Service) TemplateSize(ref string) (int, int, error) {
	tpl, err := s.Resolve(ref)
	if err != nil {
		return 0, 0, err
	}
	if tpl.Width <= 0 || tpl.Height <= 0 {
		return 0, 0, fmt.Errorf("canvas: 模板尺寸无效")
	}
	return tpl.Width, tpl.Height, nil
}


// Create 新建模板；字段校验不通过时返回 FieldError 列表。
func (s *Service) Create(in Input) (*model.CanvasTemplate, []FieldError, error) {
	tpl := templateOf(in, nil)
	if fe := Validate(tpl); len(fe) > 0 {
		return nil, fe, nil
	}
	raw, err := MarshalLayers(tpl.Layers)
	if err != nil {
		return nil, nil, err
	}
	m := &model.CanvasTemplate{
		Name: tpl.Name, Width: tpl.Width, Height: tpl.Height, Background: tpl.Background,
		Script: tpl.Script, Layers: raw, Version: 1, Enabled: tpl.Enabled, Remark: tpl.Remark,
	}
	if err := s.store.GORM().Create(m).Error; err != nil {
		return nil, nil, fmt.Errorf("canvas: 创建模板失败: %w", err)
	}
	return m, nil, nil
}

// Update 保存模板：version 不一致返回 ErrVersionConflict。
func (s *Service) Update(id uint64, in Input) (*model.CanvasTemplate, []FieldError, error) {
	cur, err := s.Get(id)
	if err != nil {
		return nil, nil, err
	}
	if in.Version != 0 && in.Version != cur.Version {
		return nil, nil, ErrVersionConflict
	}
	tpl := templateOf(in, cur)
	if fe := Validate(tpl); len(fe) > 0 {
		return nil, fe, nil
	}
	raw, err := MarshalLayers(tpl.Layers)
	if err != nil {
		return nil, nil, err
	}
	res := s.store.GORM().Model(&model.CanvasTemplate{}).
		Where("id = ? AND version = ?", id, cur.Version).
		Updates(map[string]any{
			"name": tpl.Name, "width": tpl.Width, "height": tpl.Height,
			"background": tpl.Background, "script": tpl.Script, "layers": raw,
			"enabled": tpl.Enabled, "remark": tpl.Remark,
			"version": cur.Version + 1,
		})
	if res.Error != nil {
		return nil, nil, fmt.Errorf("canvas: 保存模板失败: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return nil, nil, ErrVersionConflict
	}
	s.invalidate(id)
	m, err := s.Get(id)
	return m, nil, err
}

// Delete 删除模板。
func (s *Service) Delete(id uint64) error {
	res := s.store.GORM().Where("id = ?", id).Delete(&model.CanvasTemplate{})
	if res.Error != nil {
		return fmt.Errorf("canvas: 删除模板失败: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	s.invalidate(id)
	return nil
}

// SetEnabled 启用 / 停用模板。
func (s *Service) SetEnabled(id uint64, on bool) error {
	res := s.store.GORM().Model(&model.CanvasTemplate{}).Where("id = ?", id).
		Updates(map[string]any{"enabled": on, "version": gorm.Expr("version + 1")})
	if res.Error != nil {
		return fmt.Errorf("canvas: 更新状态失败: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	s.invalidate(id)
	return nil
}

// Usage 查询引用该模板的规则。
func (s *Service) Usage(id uint64) ([]UsageRef, error) {
	var rules []model.Rule
	quoted := fmt.Sprintf("%%\"template_id\":\"%d\"%%", id)
	plain := fmt.Sprintf("%%\"template_id\": %d%%", id)
	if err := s.store.GORM().Model(&model.Rule{}).
		Select("id", "name", "enabled").
		Where("actions_json LIKE ? OR actions_json LIKE ?", quoted, plain).
		Limit(50).Find(&rules).Error; err != nil {
		return nil, fmt.Errorf("canvas: 查询模板引用失败: %w", err)
	}
	out := make([]UsageRef, 0, len(rules))
	for _, r := range rules {
		out = append(out, UsageRef{ID: r.ID, Name: r.Name, Enabled: r.Enabled})
	}
	return out, nil
}

// RenderRef 渲染模板并把结果写入素材库，返回 media://<id> 引用。
func (s *Service) RenderRef(ctx context.Context, ref string, bindings map[string]string) (string, error) {
	tpl, err := s.Resolve(ref)
	if err != nil {
		return "", err
	}
	png, err := s.Render(ctx, tpl, bindings)
	if err != nil {
		return "", err
	}
	s.mu.RLock()
	pub := s.publish
	s.mu.RUnlock()
	if pub == nil {
		return "", fmt.Errorf("canvas: 结果投递未配置（素材库未就绪）")
	}
	return pub(resultName(tpl), png)
}

// invalidate 失效进程内模板缓存。
func (s *Service) invalidate(id uint64) {
	s.mu.Lock()
	delete(s.cache, id)
	s.mu.Unlock()
}

// templateOf 把入参组装为运行期模板（cur 非空时缺失字段沿用原值）。
func templateOf(in Input, cur *model.CanvasTemplate) *Template {
	tpl := &Template{
		Name:       strings.TrimSpace(in.Name),
		Width:      in.Width,
		Height:     in.Height,
		Background: strings.TrimSpace(in.Background),
		Script:     trimScript(in.Script),
		Layers:     in.Layers,
		Enabled:    in.Enabled,
		Remark:     strings.TrimSpace(in.Remark),
	}
	if tpl.Layers == nil {
		tpl.Layers = []Layer{}
	}
	if cur != nil {
		if tpl.Width == 0 {
			tpl.Width = cur.Width
		}
		if tpl.Height == 0 {
			tpl.Height = cur.Height
		}
	}
	if tpl.Width == 0 {
		tpl.Width = DefaultWidth
	}
	if tpl.Height == 0 {
		tpl.Height = DefaultHeight
	}
	for i := range tpl.Layers {
		tpl.Layers[i].normalize()
	}
	return tpl
}

// resultName 渲染结果在素材库里的文件名。
func resultName(tpl *Template) string {
	name := strings.TrimSpace(tpl.Name)
	if name == "" {
		name = "template"
	}
	return "canvas-" + name + ".png"
}
