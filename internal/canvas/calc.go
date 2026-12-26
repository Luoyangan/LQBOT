// 模板脚本与字段计算：把「脚本变量 / 表达式」接入渲染流程。
//
// 脚本是一段逐行执行的赋值语句（不是通用 JS）：
//
//	# 注释
//	total = round(score / 10)
//	label = total >= 9 ? '大佬' : '新人'
//
// 每行 `变量 = 表达式`，可用 let / var 前缀，行尾 ; 可选。
// 计算出的变量会叠加到绑定上，供后续 {{表达式}}、显示条件与图层「数值表达式」使用。
// 语句出错时跳过该行（fail-open），保证半成品脚本不会让整张卡片渲染失败。
package canvas

import (
	"math"
	"strconv"
	"strings"
)

// 脚本长度上限。
const (
	MaxScriptLen = 4000
	MaxExprLen   = 200
)

// buildEnv 复制绑定并执行脚本，返回新的求值环境（不修改入参）。
func buildEnv(base map[string]string, script string) map[string]string {
	env := make(map[string]string, len(base)+4)
	for k, v := range base {
		env[k] = v
	}
	runScript(script, env)
	return env
}

// runScript 逐行执行 `变量 = 表达式`，结果写入 env；出错的行直接跳过。
func runScript(script string, env map[string]string) {
	src := strings.TrimSpace(script)
	if src == "" {
		return
	}
	for _, raw := range strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "//") {
			continue
		}
		line = strings.TrimSuffix(line, ";")
		name, expr, ok := cutAssign(line)
		if !ok {
			continue
		}
		// 脚本里允许直接写 {变量}，按字面量带入表达式
		if strings.Contains(expr, "{") {
			expr = quoteBindings(expr, env)
		}
		v, err := evalExpr(expr, env)
		if err != nil {
			continue
		}
		env[name] = v.toString()
	}
}

// cutAssign 切分赋值语句，支持 let / var / const 前缀。
func cutAssign(line string) (string, string, bool) {
	for _, prefix := range []string{"let ", "var ", "const "} {
		if strings.HasPrefix(line, prefix) {
			line = strings.TrimSpace(strings.TrimPrefix(line, prefix))
			break
		}
	}
	name, expr, ok := strings.Cut(line, "=")
	if !ok {
		return "", "", false
	}
	name = strings.TrimSpace(name)
	expr = strings.TrimSpace(expr)
	// 排除 == / >= / <= / != 这类比较（赋值左边必须是合法标识符）
	if expr == "" || !validIdent(name) {
		return "", "", false
	}
	return name, expr, true
}

// validIdent 标识符合法性：字母 / 下划线开头，允许字母数字下划线与点。
func validIdent(s string) bool {
	if s == "" || len(s) > 64 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '.' {
			continue
		}
		return false
	}
	// 不允许 == 之类的残留
	return !strings.Contains(s, "=")
}

// numericField 图层里可用「数值表达式」覆盖的字段。
var numericFields = map[string]func(l *Layer) *float64{
	"x": func(l *Layer) *float64 { return &l.X },
	"y": func(l *Layer) *float64 { return &l.Y },
	"w": func(l *Layer) *float64 { return &l.W },
	"h": func(l *Layer) *float64 { return &l.H },

	"opacity":      func(l *Layer) *float64 { return &l.Opacity },
	"rotate":       func(l *Layer) *float64 { return &l.Rotate },
	"font_size":    func(l *Layer) *float64 { return &l.FontSize },
	"line_height":  func(l *Layer) *float64 { return &l.LineHeight },
	"radius":       func(l *Layer) *float64 { return &l.Radius },
	"border_width": func(l *Layer) *float64 { return &l.BorderWidth },
	"stroke_width": func(l *Layer) *float64 { return &l.StrokeWidth },
	"progress":     func(l *Layer) *float64 { return &l.Progress },
	"thickness":    func(l *Layer) *float64 { return &l.Thickness },
	"start_angle":  func(l *Layer) *float64 { return &l.StartAngle },
}

// valueOverrideKeys 对外文档化的数值表达式键（校验与编辑器共用）。
func valueOverrideKeys() []string {
	return []string{
		"x", "y", "w", "h", "opacity", "rotate", "font_size", "line_height",
		"radius", "border_width", "stroke_width", "progress", "thickness", "start_angle",
	}
}

// applyValueOverrides 按「数值表达式」覆盖图层数值字段；表达式出错时保留原值。
func applyValueOverrides(l *Layer, env map[string]string) {
	if len(l.Values) == 0 {
		return
	}
	for key, expr := range l.Values {
		setter, ok := numericFields[key]
		if !ok {
			continue
		}
		v, err := evalExpr(expr, env)
		if err != nil {
			continue
		}
		*setter(l) = v.toNumber()
	}
	// 覆盖后重新夹取取值范围，避免表达式算出越界值
	if l.Progress < 0 {
		l.Progress = 0
	}
	if l.Progress > 1 {
		l.Progress = 1
	}
	if l.Opacity <= 0 {
		l.Opacity = 1
	}
	if l.Opacity > 1 {
		l.Opacity = 1
	}
}

// expandLayerFields 展开图层里所有可含 {{表达式}} / {变量} 的文本字段。
func expandLayerFields(l *Layer, rep *strings.Replacer, env map[string]string) {
	l.Text = expandText(l.Text, rep, env)
	l.Src = expandText(l.Src, rep, env)
	l.QRText = expandText(l.QRText, rep, env)
	l.Color = expandText(l.Color, rep, env)
	l.StrokeColor = expandText(l.StrokeColor, rep, env)
	l.BorderColor = expandText(l.BorderColor, rep, env)
	l.Fill = expandText(l.Fill, rep, env)
	l.ProgressColor = expandText(l.ProgressColor, rep, env)
	l.QRFGColor = expandText(l.QRFGColor, rep, env)
	l.QRBGColor = expandText(l.QRBGColor, rep, env)
	for i := range l.Gradient {
		l.Gradient[i].Color = expandText(l.Gradient[i].Color, rep, env)
	}
}

// numberText 数字转脚本可读文本（去掉多余小数位）。
func numberText(n float64) string {
	if math.IsNaN(n) || math.IsInf(n, 0) {
		return "0"
	}
	return strconv.FormatFloat(n, 'f', -1, 64)
}
