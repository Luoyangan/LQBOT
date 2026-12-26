// Package canvas 画布模板渲染：背景 + 图层（文字/图片/形状）+ 变量 → PNG。
// 模板数据存库（model.CanvasTemplate），渲染结果可写入素材库供消息投递使用。
package canvas

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"

	"lqbot/internal/model"
)

// 画布与图层的边界约束（与 specs/canvas-render/spec.md 一致）。
const (
	MinSide      = 100
	MaxSide      = 4096
	MaxLayers    = 50
	MaxTextLen   = 2000
	MaxJSONBytes = 256 << 10
	MaxSrcLen    = 1024
	MaxFontSize  = 300
)

// 图层类型。
const (
	LayerText     = "text"
	LayerImage    = "image"
	LayerRect     = "rect"
	LayerLine     = "line"
	LayerQRCode   = "qrcode"
	LayerProgress = "progress"
	LayerEllipse  = "ellipse"
	LayerRing     = "ring"
)

// 二维码纠错级别（skip2/go-qrcode 的对应常量）。
const (
	QRLevelLow      = "L"
	QRLevelMedium   = "M"
	QRLevelQuartile = "Q"
	QRLevelHigh     = "H"
)

// 单位与锚点。
const (
	UnitPx     = "px"
	UnitPct    = "%"
	AnchorLow  = "left"
	AnchorMid  = "center"
	AnchorHigh = "right"
)

// GradientStop 渐变节点（offset 0~1）。
type GradientStop struct {
	Offset float64 `json:"offset"`
	Color  string  `json:"color"`
}

// Layer 单个图层。ID 仅供编辑器稳定引用，渲染时忽略。
type Layer struct {
	ID   string `json:"id,omitempty"`
	Type string `json:"type"` // text / image / rect / ellipse / line / ring / qrcode / progress

	// 定位：数值 + 单位 + 锚点；百分比按画布宽高换算。
	X     float64 `json:"x"`
	Y     float64 `json:"y"`
	W     float64 `json:"w"`
	H     float64 `json:"h"`
	XUnit string  `json:"x_unit,omitempty"`
	YUnit string  `json:"y_unit,omitempty"`
	WUnit string  `json:"w_unit,omitempty"`
	HUnit string  `json:"h_unit,omitempty"`
	AX    string  `json:"ax,omitempty"` // left / center / right
	AY    string  `json:"ay,omitempty"` // top / middle / bottom

	Opacity float64 `json:"opacity,omitempty"` // 0~1；缺省按 1 处理
	Rotate  float64 `json:"rotate,omitempty"`  // 顺时针角度

	// 显示条件（表达式，空表示始终显示；求值失败按显示处理）
	Condition string `json:"condition,omitempty"`
	// 图层脚本：逐行 `变量 = 表达式`，只在本图层内生效
	Script string `json:"script,omitempty"`
	// 数值表达式：覆盖 x / y / w / h / progress 等数值字段（键见 numericFields）
	Values map[string]string `json:"values,omitempty"`

	// 文本
	Text        string  `json:"text,omitempty"` // 支持 {变量}
	FontID      uint64  `json:"font_id,omitempty"`
	FontSize    float64 `json:"font_size,omitempty"`
	Weight      string  `json:"weight,omitempty"` // regular / bold
	Color       string  `json:"color,omitempty"`
	LineHeight  float64 `json:"line_height,omitempty"` // 倍数
	Align       string  `json:"align,omitempty"`       // left / center / right
	MaxLines    int     `json:"max_lines,omitempty"`   // 0 = 不限
	Ellipsis    bool    `json:"ellipsis,omitempty"`
	StrokeColor string  `json:"stroke_color,omitempty"`
	StrokeWidth float64 `json:"stroke_width,omitempty"`

	// 图片
	Src         string  `json:"src,omitempty"` // media://<id> / http(s):// / {变量}
	Fit         string  `json:"fit,omitempty"` // cover / contain / fill
	Radius      float64 `json:"radius,omitempty"`
	Circle      bool    `json:"circle,omitempty"`
	BorderColor string  `json:"border_color,omitempty"`
	BorderWidth float64 `json:"border_width,omitempty"`

	// 形状
	Fill     string         `json:"fill,omitempty"`
	Gradient []GradientStop `json:"gradient,omitempty"`

	// 二维码（QRText 支持 {变量}；二维码始终按正方形绘制，边长取 W/H 的较小值）
	QRText    string `json:"qr_text,omitempty"`
	QRLevel   string `json:"qr_level,omitempty"` // L / M / Q / H
	QRFGColor string `json:"qr_fg_color,omitempty"`
	QRBGColor string `json:"qr_bg_color,omitempty"`
	QRMargin  int    `json:"qr_margin,omitempty"` // 静默区模块数（0~10）

	// 进度条 / 圆环（Progress 取 0~1；Fill 为轨道底色，ProgressColor 为已完成部分）
	Progress      float64 `json:"progress,omitempty"`
	ProgressColor string  `json:"progress_color,omitempty"`
	Thickness     float64 `json:"thickness,omitempty"`   // 圆环线宽（0 = 按尺寸推算）
	StartAngle    float64 `json:"start_angle,omitempty"` // 圆环起点，自 12 点方向顺时针的角度
}

// Template 运行期模板（库表 + 解析后的图层）。
type Template struct {
	ID         uint64
	Name       string
	Width      int
	Height     int
	Background string
	Script     string // 模板脚本：逐行 `变量 = 表达式`，所有图层共享
	Layers     []Layer
	Version    int
	Enabled    bool
	Remark     string
}

// Normalize 补齐图层默认值（外部直接构造 Template 时调用，幂等）。
func (t *Template) Normalize() {
	if t == nil {
		return
	}
	t.Script = trimScript(t.Script)
	for i := range t.Layers {
		t.Layers[i].normalize()
	}
}

// trimScript 去掉脚本首尾空白并截断到长度上限。
func trimScript(s string) string {
	v := strings.TrimSpace(s)
	if n := len([]rune(v)); n > MaxScriptLen {
		v = string([]rune(v)[:MaxScriptLen])
	}
	return v
}

// FieldError 字段级校验错误（后台按 layers[i].xxx 定位到具体图层）。
type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// ParseTemplate 把库表记录解析为运行期模板。
func ParseTemplate(m *model.CanvasTemplate) (*Template, error) {
	if m == nil {
		return nil, fmt.Errorf("canvas: 模板为空")
	}
	t := &Template{
		ID: m.ID, Name: m.Name, Width: m.Width, Height: m.Height,
		Background: m.Background, Script: trimScript(m.Script), Version: m.Version,
		Enabled: m.Enabled, Remark: m.Remark,
	}
	if raw := strings.TrimSpace(m.Layers); raw != "" {
		if err := json.Unmarshal([]byte(raw), &t.Layers); err != nil {
			return nil, fmt.Errorf("canvas: 图层 JSON 无效: %w", err)
		}
	}
	if t.Layers == nil {
		t.Layers = []Layer{}
	}
	for i := range t.Layers {
		t.Layers[i].normalize()
	}
	return t, nil
}

// MarshalLayers 图层序列化为库表存储的 JSON 原文。
func MarshalLayers(layers []Layer) (string, error) {
	if layers == nil {
		layers = []Layer{}
	}
	raw, err := json.Marshal(layers)
	if err != nil {
		return "", fmt.Errorf("canvas: 图层序列化失败: %w", err)
	}
	if len(raw) > MaxJSONBytes {
		return "", fmt.Errorf("canvas: 图层数据超过 %d 字节上限", MaxJSONBytes)
	}
	return string(raw), nil
}

// normalize 补默认值，渲染与保存共用（保证编辑器未填的字段有确定行为）。
func (l *Layer) normalize() {
	l.Type = strings.ToLower(strings.TrimSpace(l.Type))
	if l.Type == "" {
		l.Type = LayerText
	}
	if l.XUnit == "" {
		l.XUnit = UnitPx
	}
	if l.YUnit == "" {
		l.YUnit = UnitPx
	}
	if l.WUnit == "" {
		l.WUnit = UnitPx
	}
	if l.HUnit == "" {
		l.HUnit = UnitPx
	}
	if l.AX == "" {
		l.AX = AnchorLow
	}
	if l.AY == "" {
		l.AY = "top"
	}
	if l.Opacity <= 0 {
		l.Opacity = 1
	}
	if l.Opacity > 1 {
		l.Opacity = 1
	}
	switch l.Type {
	case LayerText:
		if l.FontSize <= 0 {
			l.FontSize = 24
		}
		if l.LineHeight <= 0 {
			l.LineHeight = 1.3
		}
		if l.Align == "" {
			l.Align = AnchorLow
		}
		if l.Color == "" {
			l.Color = "#111827"
		}
		if l.Weight == "" {
			l.Weight = "regular"
		}
	case LayerImage:
		if l.Fit == "" {
			l.Fit = "cover"
		}
	case LayerRect:
		if l.Fill == "" {
			l.Fill = "#e5e7eb"
		}
	case LayerLine:
		if l.Fill == "" {
			l.Fill = l.Color
		}
		if l.Fill == "" {
			l.Fill = "#9ca3af"
		}
	case LayerQRCode:
		l.QRLevel = strings.ToUpper(strings.TrimSpace(l.QRLevel))
		switch l.QRLevel {
		case QRLevelLow, QRLevelMedium, QRLevelQuartile, QRLevelHigh:
		default:
			l.QRLevel = QRLevelMedium
		}
		if l.QRFGColor == "" {
			l.QRFGColor = "#111827"
		}
		if l.QRBGColor == "" {
			l.QRBGColor = "#ffffff"
		}
		if l.QRMargin < 0 {
			l.QRMargin = 0
		}
		if l.QRMargin > 10 {
			l.QRMargin = 10
		}
		if l.QRMargin == 0 {
			l.QRMargin = 2
		}
	case LayerProgress:
		if l.Fill == "" {
			l.Fill = "#e5e7eb"
		}
		if l.ProgressColor == "" {
			l.ProgressColor = "#2563eb"
		}
		if l.Progress < 0 {
			l.Progress = 0
		}
		if l.Progress > 1 {
			l.Progress = 1
		}
	case LayerEllipse:
		if l.Fill == "" {
			l.Fill = "#e5e7eb"
		}
	case LayerRing:
		if l.Fill == "" {
			l.Fill = "#e5e7eb"
		}
		if l.ProgressColor == "" {
			l.ProgressColor = "#2563eb"
		}
		if l.Progress < 0 {
			l.Progress = 0
		}
		if l.Progress > 1 {
			l.Progress = 1
		}
		if l.Thickness < 0 {
			l.Thickness = 0
		}
		l.StartAngle = math.Mod(l.StartAngle, 360)
		if l.StartAngle < 0 {
			l.StartAngle += 360
		}
	}
	l.Condition = strings.TrimSpace(l.Condition)
	if n := len([]rune(l.Condition)); n > MaxConditionLen {
		l.Condition = string([]rune(l.Condition)[:MaxConditionLen])
	}
	l.Script = trimScript(l.Script)
	if len(l.Values) > 0 {
		clean := make(map[string]string, len(l.Values))
		for k, v := range l.Values {
			key := strings.TrimSpace(k)
			expr := strings.TrimSpace(v)
			if key == "" || expr == "" {
				continue
			}
			if n := len([]rune(expr)); n > MaxExprLen {
				expr = string([]rune(expr)[:MaxExprLen])
			}
			clean[key] = expr
		}
		if len(clean) == 0 {
			l.Values = nil
		} else {
			l.Values = clean
		}
	}
}

// Validate 模板校验；返回空切片表示通过。
func Validate(t *Template) []FieldError {
	out := make([]FieldError, 0, 4)
	if t == nil {
		return append(out, FieldError{Field: "template", Message: "模板不存在"})
	}
	if strings.TrimSpace(t.Name) == "" {
		out = append(out, FieldError{Field: "name", Message: "模板名称不能为空"})
	} else if len([]rune(t.Name)) > 64 {
		out = append(out, FieldError{Field: "name", Message: "模板名称不超过 64 字"})
	}
	if t.Width < MinSide || t.Width > MaxSide {
		out = append(out, FieldError{Field: "width", Message: fmt.Sprintf("宽度需在 %d~%d 之间", MinSide, MaxSide)})
	}
	if t.Height < MinSide || t.Height > MaxSide {
		out = append(out, FieldError{Field: "height", Message: fmt.Sprintf("高度需在 %d~%d 之间", MinSide, MaxSide)})
	}
	if msg := checkBackground(t.Background); msg != "" {
		out = append(out, FieldError{Field: "background", Message: msg})
	}
	if len(t.Layers) > MaxLayers {
		out = append(out, FieldError{Field: "layers", Message: fmt.Sprintf("图层数不能超过 %d", MaxLayers)})
	}
	if n := len([]rune(t.Script)); n > MaxScriptLen {
		out = append(out, FieldError{Field: "script", Message: fmt.Sprintf("模板脚本不能超过 %d 字（当前 %d）", MaxScriptLen, n)})
	}
	if raw, err := json.Marshal(t.Layers); err == nil && len(raw) > MaxJSONBytes {
		out = append(out, FieldError{Field: "layers", Message: fmt.Sprintf("图层数据不能超过 %d 字节", MaxJSONBytes)})
	}
	for i, l := range t.Layers {
		out = append(out, validateLayer(i, l)...)
	}
	return out
}

// validateLayer 单图层校验，字段名带 layers[i]. 前缀，便于前端定位。
func validateLayer(i int, l Layer) []FieldError {
	prefix := fmt.Sprintf("layers[%d].", i)
	out := make([]FieldError, 0, 2)
	add := func(field, msg string) {
		out = append(out, FieldError{Field: prefix + field, Message: msg})
	}
	switch l.Type {
	case LayerText, LayerImage, LayerRect, LayerLine, LayerQRCode, LayerProgress, LayerEllipse, LayerRing:
	default:
		add("type", "图层类型只能是 text / image / rect / line / qrcode / progress / ellipse / ring")
		return out
	}
	if n := len([]rune(l.Condition)); n > MaxConditionLen {
		add("condition", fmt.Sprintf("显示条件不能超过 %d 字（当前 %d）", MaxConditionLen, n))
	}
	if n := len([]rune(l.Script)); n > MaxScriptLen {
		add("script", fmt.Sprintf("图层脚本不能超过 %d 字（当前 %d）", MaxScriptLen, n))
	}
	for key, expr := range l.Values {
		if _, ok := numericFields[key]; !ok {
			add(fmt.Sprintf("values.%s", key), "不支持的数值表达式字段（可用 x/y/w/h/opacity/rotate/font_size/line_height/radius/border_width/stroke_width/progress/thickness/start_angle）")
			continue
		}
		if n := len([]rune(expr)); n > MaxExprLen {
			add(fmt.Sprintf("values.%s", key), fmt.Sprintf("表达式不能超过 %d 字", MaxExprLen))
		}
	}
	for _, f := range []struct {
		name string
		v    float64
	}{{"x", l.X}, {"y", l.Y}, {"w", l.W}, {"h", l.H}, {"opacity", l.Opacity}, {"rotate", l.Rotate}} {
		if math.IsNaN(f.v) || math.IsInf(f.v, 0) {
			add(f.name, "数值无效")
		}
	}
	if l.Opacity > 1 {
		add("opacity", "透明度需在 0~1 之间")
	}
	if l.Type == LayerText {
		if n := len([]rune(l.Text)); n > MaxTextLen {
			add("text", fmt.Sprintf("单个图层文字不能超过 %d 字（当前 %d）", MaxTextLen, n))
		}
		if l.FontSize <= 0 || l.FontSize > MaxFontSize {
			add("font_size", fmt.Sprintf("字号需在 0~%d 之间", MaxFontSize))
		}
		if l.LineHeight <= 0 || l.LineHeight > 5 {
			add("line_height", "行高倍数需在 0~5 之间")
		}
		if l.MaxLines < 0 || l.MaxLines > 50 {
			add("max_lines", "最大行数需在 0~50 之间")
		}
		if _, ok := parseColor(l.Color); !ok {
			add("color", "文字颜色格式无效")
		}
		if l.StrokeWidth < 0 || l.StrokeWidth > 20 {
			add("stroke_width", "描边宽度需在 0~20 之间")
		}
		if l.StrokeWidth > 0 && l.StrokeColor != "" {
			if _, ok := parseColor(l.StrokeColor); !ok {
				add("stroke_color", "描边颜色格式无效")
			}
		}
	}
	if l.Type == LayerImage {
		if msg := checkSource(l.Src, true); msg != "" {
			add("src", msg)
		}
		if l.Radius < 0 {
			add("radius", "圆角不能为负")
		}
	}
	if l.Type == LayerQRCode {
		if n := len([]rune(l.QRText)); n > MaxTextLen {
			add("qr_text", fmt.Sprintf("二维码内容不能超过 %d 字（当前 %d）", MaxTextLen, n))
		}
		switch strings.ToUpper(strings.TrimSpace(l.QRLevel)) {
		case QRLevelLow, QRLevelMedium, QRLevelQuartile, QRLevelHigh:
		default:
			add("qr_level", "纠错级别只能是 L / M / Q / H")
		}
		if _, ok := parseColor(l.QRFGColor); !ok {
			add("qr_fg_color", "二维码前景色格式无效")
		}
		if _, ok := parseColor(l.QRBGColor); !ok {
			add("qr_bg_color", "二维码背景色格式无效")
		}
		if l.QRMargin < 0 || l.QRMargin > 10 {
			add("qr_margin", "静默区需在 0~10 之间")
		}
		if l.W <= 0 && l.H <= 0 {
			add("w", "二维码需要设置宽或高")
		}
	}
	if l.Type == LayerProgress {
		if l.Progress < 0 || l.Progress > 1 {
			add("progress", "进度需在 0~1 之间")
		}
		if _, ok := parseColor(l.ProgressColor); !ok {
			add("progress_color", "进度颜色格式无效")
		}
		if l.Radius < 0 {
			add("radius", "圆角不能为负")
		}
		if l.W <= 0 || l.H <= 0 {
			add("w", "进度条需要设置宽高")
		}
	}
	if l.Type == LayerRing {
		if l.Progress < 0 || l.Progress > 1 {
			add("progress", "进度需在 0~1 之间")
		}
		if _, ok := parseColor(l.ProgressColor); !ok {
			add("progress_color", "进度颜色格式无效")
		}
		if l.Thickness < 0 {
			add("thickness", "圆环线宽不能为负")
		}
		if l.W <= 0 && l.H <= 0 {
			add("w", "圆环需要设置宽或高")
		}
	}
	if l.Fill != "" {
		if _, ok := parseColor(l.Fill); !ok {
			add("fill", "填充颜色格式无效")
		}
	}
	for j, g := range l.Gradient {
		if g.Offset < 0 || g.Offset > 1 {
			add(fmt.Sprintf("gradient[%d].offset", j), "渐变位置需在 0~1 之间")
		}
		if _, ok := parseColor(g.Color); !ok {
			add(fmt.Sprintf("gradient[%d].color", j), "渐变颜色格式无效")
		}
	}
	return out
}

// checkBackground 校验背景：允许空、色值、素材引用与远程图。
func checkBackground(src string) string {
	v := strings.TrimSpace(src)
	if v == "" {
		return ""
	}
	if _, ok := parseColor(v); ok {
		return ""
	}
	return checkSource(v, false)
}

// checkSource 校验图片源：空值仅在允许为空时通过；只放行 media://、http(s):// 与 {变量}。
func checkSource(src string, required bool) string {
	s := strings.TrimSpace(src)
	if s == "" {
		if required {
			return "图片源不能为空"
		}
		return ""
	}
	if len(s) > MaxSrcLen {
		return "图片源过长"
	}
	lower := strings.ToLower(s)
	switch {
	case strings.HasPrefix(lower, "media://"):
		return ""
	case strings.HasPrefix(lower, "http://"), strings.HasPrefix(lower, "https://"):
		return ""
	case strings.HasPrefix(s, "{") && strings.HasSuffix(s, "}"):
		return ""
	}
	return "图片源只支持 media:// 素材、http(s) 链接或 {变量}"
}

// isUnresolvedVar 判断变量替换后仍残留 {xxx}（调用方没有提供该变量）。
// 图片 / 背景遇到未解析变量时跳过绘制，而不是让整张卡片渲染失败。
func isUnresolvedVar(v string) bool {
	s := strings.TrimSpace(v)
	return strings.HasPrefix(s, "{") && strings.HasSuffix(s, "}") && !strings.Contains(s, "\n")
}

// pxOf 带单位的数值换算为像素。
func pxOf(v float64, unit string, base float64) float64 {
	if strings.EqualFold(strings.TrimSpace(unit), UnitPct) {
		return v / 100 * base
	}
	return v
}

// anchorX / anchorY 锚点 → 尺寸方向偏移（用于把锚点换算成左上角坐标）。
func anchorX(size float64, anchor string) float64 {
	switch strings.ToLower(strings.TrimSpace(anchor)) {
	case AnchorMid:
		return size / 2
	case AnchorHigh:
		return size
	}
	return 0
}

func anchorY(size float64, anchor string) float64 {
	switch strings.ToLower(strings.TrimSpace(anchor)) {
	case "middle", "center":
		return size / 2
	case "bottom":
		return size
	}
	return 0
}

// rect 画布内的像素矩形。
type rect struct {
	X, Y, W, H float64
}

// rectOf 计算图层矩形；contentH > 0 时覆盖高度（文本按排版结果）。
func rectOf(l Layer, cw, ch, contentH float64) rect {
	w := pxOf(l.W, l.WUnit, cw)
	h := pxOf(l.H, l.HUnit, ch)
	if contentH > 0 {
		h = contentH
	}
	x := pxOf(l.X, l.XUnit, cw) - anchorX(w, l.AX)
	y := pxOf(l.Y, l.YUnit, ch) - anchorY(h, l.AY)
	return rect{X: x, Y: y, W: w, H: h}
}
