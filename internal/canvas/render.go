package canvas

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/fogleman/gg"
	qrcode "github.com/skip2/go-qrcode"
	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
)

// renderTimeout 单次渲染超时（调用方未设置 deadline 时生效）。
const renderTimeout = 3 * time.Second

// Render 渲染模板为 PNG 字节。
func (s *Service) Render(ctx context.Context, tpl *Template, bindings map[string]string) ([]byte, error) {
	if tpl == nil {
		return nil, fmt.Errorf("canvas: 模板为空")
	}
	if tpl.Width < MinSide || tpl.Width > MaxSide || tpl.Height < MinSide || tpl.Height > MaxSide {
		return nil, fmt.Errorf("canvas: 画布尺寸需在 %d~%d 之间", MinSide, MaxSide)
	}
	if ctx == nil {
		ctx = context.Background()
	}
	tpl.Normalize()
	if _, ok := ctx.Deadline(); !ok {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, renderTimeout)
		defer cancel()
	}
	// 变量替换后再绘制；浅拷贝模板，避免把展开结果写回缓存中的模板
	// 先执行模板脚本，脚本算出的变量可被背景、图层内容、条件与数值表达式引用
	env := buildEnv(bindings, tpl.Script)
	rep := newReplacer(env)
	local := *tpl
	local.Background = expandText(tpl.Background, rep, env)
	tpl = &local
	dc := gg.NewContext(tpl.Width, tpl.Height)
	if err := s.drawBackground(ctx, dc, tpl); err != nil {
		return nil, err
	}
	for _, l := range tpl.Layers {
		if err := ctx.Err(); err != nil {
			return nil, fmt.Errorf("canvas: 渲染超时")
		}
		// 图层脚本在模板脚本之上叠加，只影响本图层
		layerEnv := buildEnv(env, l.Script)
		// 数值表达式先覆盖 x / y / w / h / progress 等字段
		applyValueOverrides(&l, layerEnv)
		// 显示条件不满足时跳过该图层（求值失败按显示处理，避免半成品条件导致空图）
		if !conditionVisible(l.Condition, layerEnv) {
			continue
		}
		expandLayerFields(&l, rep, layerEnv)
		var err error
		switch l.Type {
		case LayerText:
			err = s.drawText(dc, l, tpl)
		case LayerImage:
			err = s.drawImage(ctx, dc, l, tpl)
		case LayerRect:
			err = drawRect(dc, l, tpl)
		case LayerEllipse:
			err = drawEllipse(dc, l, tpl)
		case LayerLine:
			err = drawLine(dc, l, tpl)
		case LayerQRCode:
			err = s.drawQRCode(dc, l, tpl)
		case LayerProgress:
			err = drawProgress(dc, l, tpl)
		case LayerRing:
			err = drawRing(dc, l, tpl)
		}
		if err != nil {
			return nil, err
		}
	}
	var buf bytes.Buffer
	if err := dc.EncodePNG(&buf); err != nil {
		return nil, fmt.Errorf("canvas: PNG 编码失败: %w", err)
	}
	return buf.Bytes(), nil
}

// drawBackground 铺背景：色值 / 素材图 / 远程图，图片按 cover 铺满画布。
func (s *Service) drawBackground(ctx context.Context, dc *gg.Context, tpl *Template) error {
	bg := strings.TrimSpace(tpl.Background)
	if bg == "" {
		dc.SetColor(color.White)
		dc.Clear()
		return nil
	}
	if c, ok := parseColor(bg); ok {
		dc.SetColor(c)
		dc.Clear()
		return nil
	}
	// 背景是未解析变量（调用方没提供该值）时退回白底，避免整张卡片渲染失败
	if isUnresolvedVar(bg) {
		dc.SetColor(color.White)
		dc.Clear()
		return nil
	}
	img, err := s.loadImage(ctx, bg)
	if err != nil {
		// 远程背景偶发失败时退回白底，保证卡片仍能发出去
		dc.SetColor(color.White)
		dc.Clear()
		return nil
	}
	composed := composeImage(img, tpl.Width, tpl.Height, "cover", 0, false, 1)
	dst, ok := dc.Image().(*image.RGBA)
	if !ok {
		return fmt.Errorf("canvas: 画布像素格式异常")
	}
	draw.Draw(dst, dst.Bounds(), composed, image.Point{}, draw.Over)
	return nil
}

// drawText 绘制文本图层：换行、对齐、描边、伪粗体、旋转。
func (s *Service) drawText(dc *gg.Context, l Layer, tpl *Template) error {
	if strings.TrimSpace(l.Text) == "" {
		return nil
	}
	face, err := s.fonts.faceFor(l)
	if err != nil {
		return err
	}
	cw, ch := float64(tpl.Width), float64(tpl.Height)
	wrapW := pxOf(l.W, l.WUnit, cw)
	lay := layoutText(l.Text, face, wrapW, l.FontSize, l.LineHeight, l.MaxLines, l.Ellipsis)
	r := rectOf(l, cw, ch, lay.height)

	rotated := l.Rotate != 0
	if rotated {
		dc.Push()
		defer dc.Pop()
		dc.RotateAbout(l.Rotate*math.Pi/180, r.X+r.W/2, r.Y+r.H/2)
	}
	dc.SetFontFace(face)
	col := withAlpha(mustColor(l.Color), l.Opacity)
	ax := alignAnchor(l.Align)
	x := r.X + ax*r.W

	strokeW := l.StrokeWidth
	strokeCol := withAlpha(mustColor(l.StrokeColor), l.Opacity)
	hasStroke := strokeW > 0 && strings.TrimSpace(l.StrokeColor) != ""
	bold := strings.EqualFold(strings.TrimSpace(l.Weight), "bold")

	for i, line := range lay.lines {
		baseline := r.Y + lay.ascent + float64(i)*lay.lineH
		if hasStroke {
			for _, off := range ringOffsets(strokeW) {
				drawTextLine(dc, line, x+off[0], baseline+off[1], ax, face, strokeCol, rotated)
			}
		}
		if bold && !hasStroke {
			for _, off := range ringOffsets(0.7) {
				drawTextLine(dc, line, x+off[0], baseline+off[1], ax, face, col, rotated)
			}
		}
		drawTextLine(dc, line, x, baseline, ax, face, col, rotated)
	}
	return nil
}

// drawTextLine 单行文字：未旋转时直接用 font.Drawer 输出（字形清晰），
// 旋转时交给 gg（需要矩阵变换）。
func drawTextLine(dc *gg.Context, line string, x, baseline, ax float64, face font.Face, col color.NRGBA, rotated bool) {
	dst, ok := dc.Image().(*image.RGBA)
	if rotated || !ok {
		dc.SetColor(col)
		dc.DrawStringAnchored(line, x, baseline, ax, 0)
		return
	}
	d := &font.Drawer{
		Dst:  dst,
		Src:  image.NewUniform(col),
		Face: face,
		Dot:  fixed.P(int(math.Round(x-ax*measure(face, line))), int(math.Round(baseline))),
	}
	d.DrawString(line)
}

// drawImage 绘制图片图层：填充模式、圆角/圆形、边框、旋转。
func (s *Service) drawImage(ctx context.Context, dc *gg.Context, l Layer, tpl *Template) error {
	// 头像等变量在调用方未提供时跳过该图层，不阻断整张图
	if isUnresolvedVar(l.Src) {
		return nil
	}
	img, err := s.loadImage(ctx, l.Src)
	if err != nil {
		// 头像 / 远程图偶发下载失败时跳过该图层，避免整张卡片发送失败
		return nil
	}
	cw, ch := float64(tpl.Width), float64(tpl.Height)
	w := pxOf(l.W, l.WUnit, cw)
	h := pxOf(l.H, l.HUnit, ch)
	if w <= 0 || h <= 0 {
		b := img.Bounds()
		w, h = float64(b.Dx()), float64(b.Dy())
	}
	r := rectOf(l, cw, ch, h)
	composed := composeImage(img, int(w+0.5), int(h+0.5), l.Fit, l.Radius, l.Circle, l.Opacity)

	if l.Rotate != 0 {
		dc.Push()
		defer dc.Pop()
		dc.RotateAbout(l.Rotate*math.Pi/180, r.X+r.W/2, r.Y+r.H/2)
	}
	dc.DrawImageAnchored(composed, int(r.X), int(r.Y), 0, 0)

	if l.BorderWidth > 0 && strings.TrimSpace(l.BorderColor) != "" {
		dc.SetColor(withAlpha(mustColor(l.BorderColor), l.Opacity))
		dc.SetLineWidth(l.BorderWidth)
		if l.Circle {
			dc.DrawCircle(r.X+r.W/2, r.Y+r.H/2, math.Max(math.Min(r.W, r.H)/2-l.BorderWidth/2, 0))
		} else {
			dc.DrawRoundedRectangle(r.X, r.Y, r.W, r.H, l.Radius)
		}
		dc.Stroke()
	}
	return nil
}

// drawEllipse 绘制椭圆图层（支持竖向渐变、描边与旋转）。
func drawEllipse(dc *gg.Context, l Layer, tpl *Template) error {
	cw, ch := float64(tpl.Width), float64(tpl.Height)
	r := rectOf(l, cw, ch, 0)
	if r.W <= 0 || r.H <= 0 {
		return nil
	}
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	if l.Rotate != 0 {
		dc.Push()
		defer dc.Pop()
		dc.RotateAbout(l.Rotate*math.Pi/180, cx, cy)
	}
	if len(l.Gradient) >= 2 {
		img := ellipseGradientImage(int(r.W+0.5), int(r.H+0.5), l.Gradient, l.Opacity)
		dc.DrawImageAnchored(img, int(r.X), int(r.Y), 0, 0)
	} else {
		dc.SetColor(withAlpha(mustColor(l.Fill), l.Opacity))
		dc.DrawEllipse(cx, cy, r.W/2, r.H/2)
		dc.Fill()
	}
	if l.BorderWidth > 0 && strings.TrimSpace(l.BorderColor) != "" {
		dc.SetColor(withAlpha(mustColor(l.BorderColor), l.Opacity))
		dc.SetLineWidth(l.BorderWidth)
		dc.DrawEllipse(cx, cy, math.Max(r.W/2-l.BorderWidth/2, 0), math.Max(r.H/2-l.BorderWidth/2, 0))
		dc.Stroke()
	}
	return nil
}

// drawRing 绘制圆环进度：轨道整圆 + 已完成弧线（起点自 12 点方向顺时针）。
func drawRing(dc *gg.Context, l Layer, tpl *Template) error {
	cw, ch := float64(tpl.Width), float64(tpl.Height)
	r := rectOf(l, cw, ch, 0)
	if r.W <= 0 || r.H <= 0 {
		return nil
	}
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	size := math.Min(r.W, r.H)
	thickness := l.Thickness
	if thickness <= 0 {
		thickness = math.Max(size*0.12, 2)
	}
	thickness = math.Min(thickness, size/2)
	radius := size/2 - thickness/2
	if radius <= 0 {
		return nil
	}
	if l.Rotate != 0 {
		dc.Push()
		defer dc.Pop()
		dc.RotateAbout(l.Rotate*math.Pi/180, cx, cy)
	}
	dc.SetLineWidth(thickness)
	dc.SetLineCapRound()
	dc.SetColor(withAlpha(mustColor(l.Fill), l.Opacity))
	dc.DrawCircle(cx, cy, radius)
	dc.Stroke()

	p := math.Max(0, math.Min(1, l.Progress))
	if p <= 0 {
		return nil
	}
	dc.SetColor(withAlpha(mustColor(l.ProgressColor), l.Opacity))
	if p >= 1 {
		dc.DrawCircle(cx, cy, radius)
		dc.Stroke()
		return nil
	}
	start := (l.StartAngle - 90) * math.Pi / 180
	dc.DrawArc(cx, cy, radius, start, start+p*2*math.Pi)
	dc.Stroke()
	return nil
}

// ellipseGradientImage 生成椭圆裁剪的竖向渐变图层（带不透明度）。
func ellipseGradientImage(w, h int, stops []GradientStop, opacity float64) *image.RGBA {
	w, h = maxInt(w, 1), maxInt(h, 1)
	img := gradientImage(w, h, stops, 0, 1)
	if opacity <= 0 {
		opacity = 1
	}
	if opacity > 1 {
		opacity = 1
	}
	rx, ry := float64(w)/2, float64(h)/2
	edge := math.Min(rx, ry)
	if edge <= 0 {
		return img
	}
	for y := 0; y < h; y++ {
		dy := (float64(y) + 0.5 - ry) / ry
		for x := 0; x < w; x++ {
			dx := (float64(x) + 0.5 - rx) / rx
			d := math.Hypot(dx, dy)
			// 距边界不足 1px 时线性过渡，得到平滑的抗锯齿边缘
			cov := (1 - d) * edge
			if cov > 1 {
				cov = 1
			}
			if cov <= 0 {
				i := img.PixOffset(x, y)
				img.Pix[i+3] = 0
				continue
			}
			i := img.PixOffset(x, y)
			img.Pix[i+3] = clampByte(float64(img.Pix[i+3]) * cov * opacity)
		}
	}
	return img
}

// drawRect 绘制矩形图层（支持竖向渐变与圆角）。
func drawRect(dc *gg.Context, l Layer, tpl *Template) error {
	cw, ch := float64(tpl.Width), float64(tpl.Height)
	r := rectOf(l, cw, ch, 0)
	if r.W <= 0 || r.H <= 0 {
		return nil
	}
	if l.Rotate != 0 {
		dc.Push()
		defer dc.Pop()
		dc.RotateAbout(l.Rotate*math.Pi/180, r.X+r.W/2, r.Y+r.H/2)
	}
	if len(l.Gradient) >= 2 {
		img := gradientImage(int(r.W+0.5), int(r.H+0.5), l.Gradient, l.Radius, l.Opacity)
		dc.DrawImageAnchored(img, int(r.X), int(r.Y), 0, 0)
	} else {
		dc.SetColor(withAlpha(mustColor(l.Fill), l.Opacity))
		dc.DrawRoundedRectangle(r.X, r.Y, r.W, r.H, l.Radius)
		dc.Fill()
	}
	if l.BorderWidth > 0 && strings.TrimSpace(l.BorderColor) != "" {
		dc.SetColor(withAlpha(mustColor(l.BorderColor), l.Opacity))
		dc.SetLineWidth(l.BorderWidth)
		dc.DrawRoundedRectangle(r.X, r.Y, r.W, r.H, l.Radius)
		dc.Stroke()
	}
	return nil
}

// drawLine 绘制横线图层（线宽取 H 或边框宽度中的较大者）。
func drawLine(dc *gg.Context, l Layer, tpl *Template) error {
	cw, ch := float64(tpl.Width), float64(tpl.Height)
	r := rectOf(l, cw, ch, 0)
	if r.W <= 0 {
		return nil
	}
	width := l.BorderWidth
	if w := pxOf(l.H, l.HUnit, ch); w > width {
		width = w
	}
	if width <= 0 {
		width = 1
	}
	y := r.Y + width/2
	if l.Rotate != 0 {
		dc.Push()
		defer dc.Pop()
		dc.RotateAbout(l.Rotate*math.Pi/180, r.X+r.W/2, y)
	}
	dc.SetColor(withAlpha(mustColor(l.Fill), l.Opacity))
	dc.SetLineWidth(width)
	dc.DrawLine(r.X, y, r.X+r.W, y)
	dc.Stroke()
	return nil
}

// drawQRCode 绘制二维码图层：内容支持变量替换，始终按正方形绘制（边长取宽高较小值）。
func (s *Service) drawQRCode(dc *gg.Context, l Layer, tpl *Template) error {
	text := strings.TrimSpace(l.QRText)
	if text == "" {
		return nil
	}
	cw, ch := float64(tpl.Width), float64(tpl.Height)
	w := pxOf(l.W, l.WUnit, cw)
	h := pxOf(l.H, l.HUnit, ch)
	side := math.Min(w, h)
	if side <= 0 {
		side = math.Max(w, h)
	}
	if side <= 0 {
		side = 240
	}
	if side < 10 {
		return nil
	}
	qr, err := qrcode.New(text, qrRecoveryLevel(l.QRLevel))
	if err != nil {
		return fmt.Errorf("canvas: 二维码内容无效: %w", err)
	}
	qr.DisableBorder = l.QRMargin <= 0
	qr.ForegroundColor = mustColor(l.QRFGColor)
	qr.BackgroundColor = mustColor(l.QRBGColor)
	img := qr.Image(int(side + 0.5))
	r := rect{
		X: pxOf(l.X, l.XUnit, cw) - anchorX(side, l.AX),
		Y: pxOf(l.Y, l.YUnit, ch) - anchorY(side, l.AY),
		W: side, H: side,
	}
	composed := composeImage(img, int(side+0.5), int(side+0.5), "fill", l.Radius, false, l.Opacity)
	if l.Rotate != 0 {
		dc.Push()
		defer dc.Pop()
		dc.RotateAbout(l.Rotate*math.Pi/180, r.X+r.W/2, r.Y+r.H/2)
	}
	dc.DrawImageAnchored(composed, int(r.X), int(r.Y), 0, 0)
	return nil
}

// qrRecoveryLevel 纠错级别字符串 → go-qrcode 常量（非法值按 M 处理）。
func qrRecoveryLevel(v string) qrcode.RecoveryLevel {
	switch strings.ToUpper(strings.TrimSpace(v)) {
	case QRLevelLow:
		return qrcode.Low
	case QRLevelQuartile:
		return qrcode.High
	case QRLevelHigh:
		return qrcode.Highest
	}
	return qrcode.Medium
}

// drawProgress 绘制进度条图层：轨道 + 已完成部分，支持圆角、边框与旋转。
func drawProgress(dc *gg.Context, l Layer, tpl *Template) error {
	cw, ch := float64(tpl.Width), float64(tpl.Height)
	r := rectOf(l, cw, ch, 0)
	if r.W <= 0 || r.H <= 0 {
		return nil
	}
	radius := math.Min(l.Radius, r.H/2)
	if l.Rotate != 0 {
		dc.Push()
		defer dc.Pop()
		dc.RotateAbout(l.Rotate*math.Pi/180, r.X+r.W/2, r.Y+r.H/2)
	}
	dc.SetColor(withAlpha(mustColor(l.Fill), l.Opacity))
	dc.DrawRoundedRectangle(r.X, r.Y, r.W, r.H, radius)
	dc.Fill()

	p := math.Max(0, math.Min(1, l.Progress))
	if p > 0 {
		bw := r.W * p
		// 进度很小时保留最小可见宽度，避免圆角条被压成尖点
		if radius > 0 && bw < 2*radius {
			bw = math.Min(r.W, 2*radius)
		}
		dc.SetColor(withAlpha(mustColor(l.ProgressColor), l.Opacity))
		dc.DrawRoundedRectangle(r.X, r.Y, bw, r.H, radius)
		dc.Fill()
	}
	if l.BorderWidth > 0 && strings.TrimSpace(l.BorderColor) != "" {
		dc.SetColor(withAlpha(mustColor(l.BorderColor), l.Opacity))
		dc.SetLineWidth(l.BorderWidth)
		dc.DrawRoundedRectangle(r.X, r.Y, r.W, r.H, radius)
		dc.Stroke()
	}
	return nil
}

// gradientImage 生成竖向线性渐变图层（带圆角与不透明度）。
func gradientImage(w, h int, stops []GradientStop, radius, opacity float64) *image.RGBA {
	w, h = maxInt(w, 1), maxInt(h, 1)
	stops = append([]GradientStop(nil), stops...)
	sort.SliceStable(stops, func(i, j int) bool { return stops[i].Offset < stops[j].Offset })
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		t := 0.0
		if h > 1 {
			t = float64(y) / float64(h-1)
		}
		c := gradientAt(stops, t)
		for x := 0; x < w; x++ {
			i := img.PixOffset(x, y)
			img.Pix[i] = c.R
			img.Pix[i+1] = c.G
			img.Pix[i+2] = c.B
			img.Pix[i+3] = c.A
		}
	}
	if radius > 0 || opacity < 1 {
		applyMask(img, radius, false, opacity)
	}
	return img
}

// gradientAt 取 t（0~1）处的颜色。
func gradientAt(stops []GradientStop, t float64) color.NRGBA {
	if len(stops) == 0 {
		return color.NRGBA{A: 255}
	}
	if t <= stops[0].Offset {
		return mustColor(stops[0].Color)
	}
	last := stops[len(stops)-1]
	if t >= last.Offset {
		return mustColor(last.Color)
	}
	for i := 1; i < len(stops); i++ {
		if t > stops[i].Offset {
			continue
		}
		from, to := stops[i-1], stops[i]
		span := to.Offset - from.Offset
		k := 0.0
		if span > 0 {
			k = (t - from.Offset) / span
		}
		a := mustColor(from.Color)
		b := mustColor(to.Color)
		lerp := func(x, y uint8) uint8 { return clampByte(float64(x) + (float64(y)-float64(x))*k) }
		return color.NRGBA{R: lerp(a.R, b.R), G: lerp(a.G, b.G), B: lerp(a.B, b.B), A: lerp(a.A, b.A)}
	}
	return mustColor(last.Color)
}

// alignAnchor 文本水平对齐 → gg 的锚点比例。
func alignAnchor(align string) float64 {
	switch strings.ToLower(strings.TrimSpace(align)) {
	case AnchorMid, "middle":
		return 0.5
	case AnchorHigh, "end":
		return 1
	}
	return 0
}

// ringOffsets 描边/伪粗体的偏移环（8 方向）。
func ringOffsets(r float64) [][2]float64 {
	if r <= 0 {
		return nil
	}
	out := make([][2]float64, 0, 8)
	for i := 0; i < 8; i++ {
		a := float64(i) * math.Pi / 4
		out = append(out, [2]float64{math.Cos(a) * r, math.Sin(a) * r})
	}
	return out
}

// newReplacer 把 bindings 变成 {key} → value 的替换器（键排序保证结果稳定）。
func newReplacer(bindings map[string]string) *strings.Replacer {
	if len(bindings) == 0 {
		return strings.NewReplacer()
	}
	keys := make([]string, 0, len(bindings))
	for k, v := range bindings {
		if strings.TrimSpace(k) == "" || v == "" {
			continue
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)
	pairs := make([]string, 0, len(keys)*2)
	for _, k := range keys {
		pairs = append(pairs, "{"+k+"}", bindings[k])
	}
	return strings.NewReplacer(pairs...)
}
