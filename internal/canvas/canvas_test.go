package canvas

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"math"
	"strings"
	"testing"
)

// newTestService 渲染测试用的服务（不需要存储，只用到字体与渲染）。
func newTestService() *Service {
	s := &Service{cache: map[uint64]*Template{}}
	s.fonts = newFontManager(nil)
	return s
}

func TestParseColor(t *testing.T) {
	cases := []struct {
		in   string
		want color.NRGBA
		ok   bool
	}{
		{"#fff", color.NRGBA{R: 255, G: 255, B: 255, A: 255}, true},
		{"#00000080", color.NRGBA{R: 0, G: 0, B: 0, A: 128}, true},
		{"#1a2b3c", color.NRGBA{R: 0x1a, G: 0x2b, B: 0x3c, A: 255}, true},
		{"rgb(10, 20, 30)", color.NRGBA{R: 10, G: 20, B: 30, A: 255}, true},
		{"rgba(10,20,30,0.5)", color.NRGBA{R: 10, G: 20, B: 30, A: 128}, true},
		{"transparent", color.NRGBA{}, true},
		{"white", color.NRGBA{R: 255, G: 255, B: 255, A: 255}, true},
		{"", color.NRGBA{}, false},
		{"#xyz", color.NRGBA{}, false},
		{"not-a-color", color.NRGBA{}, false},
	}
	for _, c := range cases {
		got, ok := parseColor(c.in)
		if ok != c.ok {
			t.Fatalf("parseColor(%q) ok=%v, want %v", c.in, ok, c.ok)
		}
		if ok && got != c.want {
			t.Fatalf("parseColor(%q) = %+v, want %+v", c.in, got, c.want)
		}
	}
}

func TestValidateTemplate(t *testing.T) {
	ok := &Template{
		Name: "签到卡", Width: 1080, Height: 1440, Background: "#f4f6fa",
		Layers: []Layer{
			{Type: LayerText, Text: "你好", X: 10, Y: 10, W: 500, FontSize: 40, Color: "#111827"},
			{Type: LayerImage, Src: "media://3", X: 10, Y: 100, W: 80, H: 80, Circle: true},
			{Type: LayerRect, X: 0, Y: 0, W: 100, H: 100, Fill: "#fff"},
		},
	}
	for i := range ok.Layers {
		ok.Layers[i].normalize()
	}
	if fe := Validate(ok); len(fe) != 0 {
		t.Fatalf("合法模板被拒绝: %+v", fe)
	}

	bad := *ok
	bad.Width = 10
	bad.Background = "file:///etc/passwd"
	bad.Layers = []Layer{{Type: LayerText, Text: "x", FontSize: 20, Color: "nope"}}
	fe := Validate(&bad)
	if len(fe) < 3 {
		t.Fatalf("非法模板应返回多个字段错误，实际 %+v", fe)
	}
}

func TestRenderProducesPNG(t *testing.T) {
	s := newTestService()
	tpl := &Template{
		Width: 400, Height: 300, Background: "#ffffff",
		Layers: []Layer{
			{Type: LayerRect, X: 20, Y: 20, W: 120, H: 60, Fill: "#2563eb", Radius: 8},
			{Type: LayerText, Text: "签到成功 {name}", X: 20, Y: 100, W: 360, FontSize: 24, Color: "#111827", LineHeight: 1.4},
			{Type: LayerLine, X: 20, Y: 200, W: 200, H: 2, Fill: "#cccccc"},
		},
	}
	for i := range tpl.Layers {
		tpl.Layers[i].normalize()
	}
	pngBytes, err := s.Render(context.Background(), tpl, map[string]string{"name": "小明"})
	if err != nil {
		t.Fatalf("渲染失败: %v", err)
	}
	img, err := png.Decode(bytes.NewReader(pngBytes))
	if err != nil {
		t.Fatalf("PNG 解码失败: %v", err)
	}
	if b := img.Bounds(); b.Dx() != 400 || b.Dy() != 300 {
		t.Fatalf("输出尺寸错误: %v", b)
	}
	// 矩形内部像素应为蓝色（圆形/圆角不影响中心点）
	r, g, b, _ := img.At(80, 50).RGBA()
	if r>>8 > 200 || g>>8 > 200 || b>>8 < 150 {
		t.Fatalf("矩形未绘制在预期位置，取到颜色 r=%d g=%d b=%d", r>>8, g>>8, b>>8)
	}
	// 文字区域应有非纯白像素
	found := false
	for y := 100; y < 160 && !found; y++ {
		for x := 20; x < 380; x++ {
			cr, cg, cb, _ := img.At(x, y).RGBA()
			if cr>>8 < 240 || cg>>8 < 240 || cb>>8 < 240 {
				found = true
				break
			}
		}
	}
	if !found {
		t.Fatalf("文字层没有任何可见像素（可能字体加载失败）")
	}
}

func TestWrapParagraph(t *testing.T) {
	face, err := newTestService().fonts.faceFor(Layer{FontSize: 20})
	if err != nil {
		t.Skipf("无可用字体，跳过折行测试: %v", err)
	}
	text := "这是一段用于验证自动换行的中文文本，宽度受限时应当被拆成多行显示。"
	lines := wrapText(text, face, 120)
	if len(lines) < 3 {
		t.Fatalf("折行结果过少: %d 行 (%v)", len(lines), lines)
	}
	for _, l := range lines {
		if w := measure(face, l); w > 120.5 {
			t.Fatalf("折行后仍超宽: %.1f > 120 (%q)", w, l)
		}
	}
}

func TestLayoutEllipsis(t *testing.T) {
	face, err := newTestService().fonts.faceFor(Layer{FontSize: 20})
	if err != nil {
		t.Skipf("无可用字体，跳过省略号测试: %v", err)
	}
	lay := layoutText("一二三四五六七八九十", face, 60, 20, 1.5, 1, true)
	if len(lay.lines) != 1 {
		t.Fatalf("最大行数限制失效: %v", lay.lines)
	}
	if got := lay.lines[0]; got[len(got)-3:] != "…" && got != "…" {
		t.Fatalf("应带省略号: %q", got)
	}
}

func TestPercentPosition(t *testing.T) {
	l := Layer{X: 50, XUnit: UnitPct, W: 20, WUnit: UnitPct, AX: AnchorMid, Y: 10, YUnit: UnitPct, H: 10, HUnit: UnitPct}
	r := rectOf(l, 1000, 500, 0)
	if r.X != 400 || r.W != 200 {
		t.Fatalf("百分比定位错误: %+v", r)
	}
	if r.Y != 50 {
		t.Fatalf("纵向定位错误: %+v", r)
	}
	// 验收：同一百分比模板在 1080×1440 与 720×960 下保持相同相对位置
	a := rectOf(l, 1080, 1440, 0)
	b := rectOf(l, 720, 960, 0)
	if math.Abs(a.X/1080-b.X/720) > 1e-9 || math.Abs(a.W/1080-b.W/720) > 1e-9 {
		t.Fatalf("横向相对位置不一致: %+v vs %+v", a, b)
	}
	if math.Abs(a.Y/1440-b.Y/960) > 1e-9 {
		t.Fatalf("纵向相对位置不一致: %+v vs %+v", a, b)
	}
}

func TestReplacerOnlyReplacesKnownKeys(t *testing.T) {
	rep := newReplacer(map[string]string{"name": "小明"})
	if got := rep.Replace("{name} 你好，{unknown}"); got != "小明 你好，{unknown}" {
		t.Fatalf("变量替换结果异常: %q", got)
	}
}

func TestComposeImageCircleMask(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 40, 40))
	for i := range src.Pix {
		src.Pix[i] = 255
	}
	out := composeImage(src, 20, 20, "fill", 0, true, 1)
	// 四角应被圆形遮罩抹掉
	if a := out.Pix[out.PixOffset(0, 0)+3]; a != 0 {
		t.Fatalf("圆形遮罩未生效，左上角 alpha=%d", a)
	}
	if a := out.Pix[out.PixOffset(10, 10)+3]; a != 255 {
		t.Fatalf("圆心 alpha 应为 255，实际 %d", a)
	}
}

// TestVariablesScansTemplate 变量扫描覆盖文本 / 图片 / 二维码 / 背景，去重并排序。
func TestVariablesScansTemplate(t *testing.T) {
	tpl := &Template{
		Background: "{bg.url}",
		Layers: []Layer{
			{Type: LayerText, Text: "你好 {user.nickname}", FontSize: 20, X: 10, Y: 10, W: 200, Color: "#000000"},
			{Type: LayerImage, Src: "{user.avatar}", X: 0, Y: 0, W: 50, H: 50},
			{Type: LayerQRCode, QRText: "https://example.com/{now.date}", X: 100, Y: 100, W: 80, H: 80},
		},
	}
	vars := templateVariables(tpl)
	want := []string{"bg.url", "now.date", "user.avatar", "user.nickname"}
	if strings.Join(vars, ",") != strings.Join(want, ",") {
		t.Fatalf("变量列表不匹配: got=%v want=%v", vars, want)
	}
}

// TestRenderQRCodeAndProgress 新增图层类型：二维码成功生成、进度条按比例着色。
func TestRenderQRCodeAndProgress(t *testing.T) {
	s := newTestService()
	tpl := &Template{
		Name: "二维码与进度条", Width: 320, Height: 320, Background: "#ffffff",
		Layers: []Layer{
			{Type: LayerQRCode, QRText: "https://example.com/{id}", QRLevel: "M", QRFGColor: "#111827", QRBGColor: "#ffffff", QRMargin: 2, X: 20, Y: 20, W: 200, H: 200},
			{Type: LayerProgress, X: 20, Y: 250, W: 280, H: 20, Fill: "#e5e7eb", Progress: 0.5, ProgressColor: "#2563eb", Radius: 8},
		},
	}
	for i := range tpl.Layers {
		tpl.Layers[i].normalize()
	}
	if fe := Validate(tpl); len(fe) != 0 {
		t.Fatalf("新图层模板校验失败: %+v", fe)
	}
	data, err := s.Render(context.Background(), tpl, map[string]string{"id": "42"})
	if err != nil {
		t.Fatalf("渲染失败: %v", err)
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("PNG 解码失败: %v", err)
	}
	// 二维码区域应有深色模块
	foundDark := false
	for y := 30; y < 180 && !foundDark; y++ {
		for x := 30; x < 180; x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			if r>>8 < 100 && g>>8 < 100 && b>>8 < 100 {
				foundDark = true
				break
			}
		}
	}
	if !foundDark {
		t.Fatalf("二维码区域没有深色模块，可能未绘制")
	}
	// 进度条：前半段蓝、后半段灰
	if r, g, b, _ := img.At(40, 260).RGBA(); b>>8 < 150 || r>>8 > 120 {
		t.Fatalf("进度条已完成部分颜色异常 r=%d g=%d b=%d", r>>8, g>>8, b>>8)
	}
	if r, g, b, _ := img.At(280, 260).RGBA(); r>>8 < 180 || g>>8 < 180 || b>>8 < 180 {
		t.Fatalf("进度条轨道颜色异常 r=%d g=%d b=%d", r>>8, g>>8, b>>8)
	}
}

// TestEvalExpr 表达式求值：算术、比较、逻辑、三元、函数与字符串。
func TestEvalExpr(t *testing.T) {
	bindings := map[string]string{
		"level": "12", "exp": "40", "user.nickname": "小明", "vip": "true", "empty": "",
	}
	cases := []struct {
		expr string
		want string
	}{
		{"1 + 2 * 3", "7"},
		{"(1 + 2) * 3", "9"},
		{"level", "12"},
		{"level * 2 + 1", "25"},
		{"level > 10", "true"},
		{"level > 10 && vip", "true"},
		{"level < 10 || vip", "true"},
		{"!vip", "false"},
		{"level >= 12 ? '满级' : '未满'", "满级"},
		{"min(level, exp)", "12"},
		{"max(level, exp) + 1", "41"},
		{"round(level / 5, 1)", "2.4"},
		{"floor(level / 5)", "2"},
		{"ceil(level / 5)", "3"},
		{"len(user.nickname)", "2"},
		{"default(empty, '匿名')", "匿名"},
		{"'等级' + level", "等级12"},
		{"% 3", ""},
	}
	for _, c := range cases {
		v, err := evalExpr(c.expr, bindings)
		if c.want == "" {
			if err == nil {
				t.Fatalf("evalExpr(%q) 期望报错，实际 %q", c.expr, v.toString())
			}
			continue
		}
		if err != nil {
			t.Fatalf("evalExpr(%q) 报错: %v", c.expr, err)
		}
		if got := v.toString(); got != c.want {
			t.Fatalf("evalExpr(%q) = %q, 期望 %q", c.expr, got, c.want)
		}
	}
}

// TestExpandText 表达式与变量混合展开，表达式出错时保留原文。
func TestExpandText(t *testing.T) {
	bindings := map[string]string{"user.nickname": "小明", "level": "8"}
	rep := newReplacer(bindings)
	cases := map[string]string{
		"你好 {user.nickname}":            "你好 小明",
		"等级 {{level * 10}} 分":           "等级 80 分",
		"{{level > 5 ? '老手' : '新手'}}":  "老手",
		"{{未知函数(1)}}":                  "{{未知函数(1)}}",
		"{user.nickname} 的等级 {{level}}": "小明 的等级 8",
	}
	for in, want := range cases {
		if got := expandText(in, rep, bindings); got != want {
			t.Fatalf("expandText(%q) = %q, 期望 %q", in, got, want)
		}
	}
}

// TestConditionSkipsLayer 条件为假时图层整体跳过，求值失败按显示处理。
func TestConditionSkipsLayer(t *testing.T) {
	s := newTestService()
	tpl := &Template{
		Name: "条件图层", Width: 200, Height: 200, Background: "#ffffff",
		Layers: []Layer{
			{Type: LayerRect, X: 0, Y: 0, W: 200, H: 200, Fill: "#ff0000", Condition: "show == 1"},
		},
	}
	for i := range tpl.Layers {
		tpl.Layers[i].normalize()
	}
	if fe := Validate(tpl); len(fe) != 0 {
		t.Fatalf("条件图层校验失败: %+v", fe)
	}
	hidden := renderPixel(t, s, tpl, map[string]string{"show": "0"}, 100, 100)
	if !isWhite(hidden) {
		t.Fatalf("条件为假时图层仍然绘制: %+v", hidden)
	}
	shown := renderPixel(t, s, tpl, map[string]string{"show": "1"}, 100, 100)
	if !isRed(shown) {
		t.Fatalf("条件为真时图层未绘制: %+v", shown)
	}
	// 求值失败（表达式语法错误）fail-open：仍然绘制
	broken := &Template{
		Name: "条件语法错误", Width: 200, Height: 200, Background: "#ffffff",
		Layers: []Layer{
			{Type: LayerRect, X: 0, Y: 0, W: 200, H: 200, Fill: "#ff0000", Condition: "show >"},
		},
	}
	for i := range broken.Layers {
		broken.Layers[i].normalize()
	}
	if got := renderPixel(t, s, broken, nil, 100, 100); !isRed(got) {
		t.Fatalf("条件语法错误时应按显示处理: %+v", got)
	}
}

// TestRenderEllipseAndRing 新增椭圆与圆环图层可正常渲染。
func TestRenderEllipseAndRing(t *testing.T) {
	s := newTestService()
	tpl := &Template{
		Name: "椭圆与圆环", Width: 320, Height: 320, Background: "#ffffff",
		Layers: []Layer{
			{Type: LayerEllipse, X: 20, Y: 20, W: 120, H: 120, Fill: "#ff0000"},
			{Type: LayerRing, X: 200, Y: 40, W: 100, H: 100, Fill: "#e5e7eb", Progress: 1, ProgressColor: "#0000ff", Thickness: 10},
		},
	}
	for i := range tpl.Layers {
		tpl.Layers[i].normalize()
	}
	if fe := Validate(tpl); len(fe) != 0 {
		t.Fatalf("椭圆/圆环校验失败: %+v", fe)
	}
	data, err := s.Render(context.Background(), tpl, nil)
	if err != nil {
		t.Fatalf("渲染失败: %v", err)
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("PNG 解码失败: %v", err)
	}
	// 椭圆中心应为红色，左上角保持白底（椭圆外）
	if c := pixelAt(img, 80, 80); !isRed(c) {
		t.Fatalf("椭圆中心颜色异常: %+v", c)
	}
	if c := pixelAt(img, 24, 24); !isWhite(c) {
		t.Fatalf("椭圆外应保持背景色: %+v", c)
	}
	// 圆环：正上方环带应是蓝色，圆心为白底（挖空）
	if c := pixelAt(img, 250, 45); !isBlue(c) {
		t.Fatalf("圆环进度颜色异常: %+v", c)
	}
	if c := pixelAt(img, 250, 90); !isWhite(c) {
		t.Fatalf("圆环中心应挖空: %+v", c)
	}
}

type rgba struct{ R, G, B, A uint8 }

func pixelAt(img image.Image, x, y int) rgba {
	r, g, b, a := img.At(x, y).RGBA()
	return rgba{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(b >> 8), A: uint8(a >> 8)}
}

func renderPixel(t *testing.T, s *Service, tpl *Template, bindings map[string]string, x, y int) rgba {
	t.Helper()
	data, err := s.Render(context.Background(), tpl, bindings)
	if err != nil {
		t.Fatalf("渲染失败: %v", err)
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("PNG 解码失败: %v", err)
	}
	return pixelAt(img, x, y)
}

func isWhite(c rgba) bool { return c.R > 240 && c.G > 240 && c.B > 240 }
func isRed(c rgba) bool   { return c.R > 200 && c.G < 80 && c.B < 80 }
func isBlue(c rgba) bool  { return c.B > 180 && c.R < 90 && c.G < 90 }

// TestScriptEnv 模板脚本逐行赋值：注释、let 前缀、字符串结果与出错行跳过。
func TestScriptEnv(t *testing.T) {
	env := buildEnv(map[string]string{"score": "80", "nickname": "小明"}, `
# 计算等级与标签
let rate = score / 100
rate2 = round(rate, 2);
label = rate >= 0.8 ? '优秀' : '普通'
who = '玩家' + nickname
bad = 未知(1)
`)
	cases := map[string]string{"rate": "0.8", "rate2": "0.8", "label": "优秀", "who": "玩家小明", "score": "80"}
	for k, want := range cases {
		if env[k] != want {
			t.Fatalf("脚本变量 %s = %q, 期望 %q", k, env[k], want)
		}
	}
	if _, ok := env["bad"]; ok {
		t.Fatalf("出错语句不应写入变量: %q", env["bad"])
	}
}

// TestScriptDrivesLayers 模板脚本 + 图层脚本 + 数值表达式 + 条件协同生效。
func TestScriptDrivesLayers(t *testing.T) {
	s := newTestService()
	base := func() *Template {
		return &Template{
			Name: "脚本驱动", Width: 200, Height: 200, Background: "#ffffff",
			Script: "rate = score / 100\nlabel = rate >= 0.5 ? '合格' : '不合格'",
			Layers: []Layer{
				{
					Type: LayerRect, X: 0, Y: 0, W: 200, H: 160, Fill: "#ff0000",
					Condition: "rate >= 0.5",
					Script:    "tone = '#00ff00'",
				},
				{
					Type: LayerProgress, X: 0, Y: 170, W: 200, H: 20,
					Fill: "#e5e7eb", ProgressColor: "#0000ff", Progress: 0,
					Values: map[string]string{"progress": "rate"},
				},
			},
		}
	}

	// score=80：条件成立，进度 80%
	pass := base()
	img := pass
	for i := range img.Layers {
		img.Layers[i].normalize()
	}
	if fe := Validate(img); len(fe) != 0 {
		t.Fatalf("脚本模板校验失败: %+v", fe)
	}
	if c := renderPixel(t, s, img, map[string]string{"score": "80"}, 100, 80); !isRed(c) {
		t.Fatalf("条件成立时图层应绘制: %+v", c)
	}
	if c := renderPixel(t, s, img, map[string]string{"score": "80"}, 150, 180); !isBlue(c) {
		t.Fatalf("数值表达式应把进度改到 80%%: %+v", c)
	}

	// score=20：条件不成立，进度 20%（右半段保持轨道色）
	fail := base()
	for i := range fail.Layers {
		fail.Layers[i].normalize()
	}
	if c := renderPixel(t, s, fail, map[string]string{"score": "20"}, 100, 80); !isWhite(c) {
		t.Fatalf("条件不成立时图层应跳过: %+v", c)
	}
	if c := renderPixel(t, s, fail, map[string]string{"score": "20"}, 150, 180); isBlue(c) {
		t.Fatalf("进度 20%% 时后半段不应着色: %+v", c)
	}
}

// TestScriptBraceVars 脚本里可用 {变量} 语法，且模板变量扫描覆盖脚本。
func TestScriptBraceVars(t *testing.T) {
	env := buildEnv(map[string]string{"exp": "120"}, "level = {exp} / 10\nname = 'Lv' + level")
	if env["level"] != "12" || env["name"] != "Lv12" {
		t.Fatalf("脚本 {变量} 展开异常: %v", env)
	}
	tpl := &Template{
		Script: "level = {exp} / 10",
		Layers: []Layer{{Type: LayerText, Text: "Lv{{level}}", Condition: "{vip} == '1'"}},
	}
	vars := templateVariables(tpl)
	want := "exp,level,vip"
	if strings.Join(vars, ",") != want {
		t.Fatalf("脚本变量扫描不匹配: got=%v want=%v", vars, want)
	}
}
