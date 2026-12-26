package canvas

import (
	"image/color"
	"strconv"
	"strings"
)

// namedColors 常用颜色名（避免为几个基础色引入额外依赖）。
var namedColors = map[string]color.NRGBA{
	"black":       {R: 0, G: 0, B: 0, A: 255},
	"white":       {R: 255, G: 255, B: 255, A: 255},
	"red":         {R: 220, G: 38, B: 38, A: 255},
	"green":       {R: 22, G: 163, B: 74, A: 255},
	"blue":        {R: 37, G: 99, B: 235, A: 255},
	"yellow":      {R: 234, G: 179, B: 8, A: 255},
	"orange":      {R: 217, G: 119, B: 6, A: 255},
	"purple":      {R: 147, G: 51, B: 234, A: 255},
	"gray":        {R: 156, G: 163, B: 175, A: 255},
	"grey":        {R: 156, G: 163, B: 175, A: 255},
	"transparent": {A: 0},
}

// parseColor 解析颜色：#rgb / #rgba / #rrggbb / #rrggbbaa / rgb() / rgba() / 颜色名。
// 空串视为无效（默认值由 normalize 补齐）。
func parseColor(s string) (color.NRGBA, bool) {
	v := strings.ToLower(strings.TrimSpace(s))
	if v == "" {
		return color.NRGBA{}, false
	}
	if c, ok := namedColors[v]; ok {
		return c, true
	}
	if strings.HasPrefix(v, "#") {
		return parseHexColor(v[1:])
	}
	if strings.HasPrefix(v, "rgb(") || strings.HasPrefix(v, "rgba(") {
		open := strings.Index(v, "(")
		end := strings.LastIndex(v, ")")
		if open < 0 || end <= open {
			return color.NRGBA{}, false
		}
		parts := strings.Split(v[open+1:end], ",")
		if len(parts) != 3 && len(parts) != 4 {
			return color.NRGBA{}, false
		}
		nums := make([]float64, 4)
		nums[3] = 1
		for i, p := range parts {
			f, err := strconv.ParseFloat(strings.TrimSpace(p), 64)
			if err != nil {
				return color.NRGBA{}, false
			}
			nums[i] = f
		}
		a := nums[3]
		if a > 1 {
			a /= 255
		}
		return color.NRGBA{
			R: clampByte(nums[0]), G: clampByte(nums[1]), B: clampByte(nums[2]),
			A: clampByte(a * 255),
		}, true
	}
	return color.NRGBA{}, false
}

// parseHexColor 解析 # 之后的十六进制片段。
func parseHexColor(h string) (color.NRGBA, bool) {
	switch len(h) {
	case 3:
		r, ok1 := hexByte(h[0])
		g, ok2 := hexByte(h[1])
		b, ok3 := hexByte(h[2])
		if !ok1 || !ok2 || !ok3 {
			return color.NRGBA{}, false
		}
		return color.NRGBA{R: r * 17, G: g * 17, B: b * 17, A: 255}, true
	case 4:
		r, ok1 := hexByte(h[0])
		g, ok2 := hexByte(h[1])
		b, ok3 := hexByte(h[2])
		a, ok4 := hexByte(h[3])
		if !ok1 || !ok2 || !ok3 || !ok4 {
			return color.NRGBA{}, false
		}
		return color.NRGBA{R: r * 17, G: g * 17, B: b * 17, A: a * 17}, true
	case 6, 8:
		n, err := strconv.ParseUint(h, 16, 32)
		if err != nil {
			return color.NRGBA{}, false
		}
		if len(h) == 6 {
			return color.NRGBA{R: byte(n >> 16), G: byte(n >> 8), B: byte(n), A: 255}, true
		}
		return color.NRGBA{R: byte(n >> 24), G: byte(n >> 16), B: byte(n >> 8), A: byte(n)}, true
	}
	return color.NRGBA{}, false
}

func hexByte(c byte) (byte, bool) {
	n, err := strconv.ParseUint(string(c), 16, 8)
	if err != nil {
		return 0, false
	}
	return byte(n), true
}

func clampByte(v float64) uint8 {
	if v <= 0 {
		return 0
	}
	if v >= 255 {
		return 255
	}
	return uint8(v + 0.5)
}

// withAlpha 按不透明度缩放 alpha 通道。
func withAlpha(c color.NRGBA, opacity float64) color.NRGBA {
	if opacity <= 0 {
		opacity = 1
	}
	if opacity > 1 {
		opacity = 1
	}
	c.A = clampByte(float64(c.A) * opacity)
	return c
}

// mustColor 取颜色，解析失败回落到黑色（调用前已由 Validate 校验）。
func mustColor(s string) color.NRGBA {
	if c, ok := parseColor(s); ok {
		return c
	}
	return color.NRGBA{A: 255}
}
