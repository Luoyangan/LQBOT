package canvas

import (
	"strings"

	"golang.org/x/image/font"
)

// textLayout 文本排版结果（像素单位）。
type textLayout struct {
	lines  []string
	width  float64
	height float64
	lineH  float64
	ascent float64
}

// measure 文本宽度（像素）。
func measure(face font.Face, s string) float64 {
	if face == nil || s == "" {
		return 0
	}
	return float64(font.MeasureString(face, s)) / 64
}

// layoutText 按最大宽度换行并计算整体高度；maxLines > 0 时截断（可加省略号）。
func layoutText(text string, face font.Face, wrapW, size, lineHeight float64, maxLines int, ellipsis bool) textLayout {
	if lineHeight <= 0 {
		lineHeight = 1.3
	}
	if size <= 0 {
		size = 24
	}
	lineH := size * lineHeight
	lines := wrapText(text, face, wrapW)
	if maxLines > 0 && len(lines) > maxLines {
		lines = lines[:maxLines]
		if ellipsis {
			lines[maxLines-1] = truncateWithEllipsis(lines[maxLines-1], face, wrapW, true)
		}
	}
	width := 0.0
	for _, l := range lines {
		if w := measure(face, l); w > width {
			width = w
		}
	}
	return textLayout{
		lines:  lines,
		width:  width,
		height: float64(len(lines)) * lineH,
		lineH:  lineH,
		ascent: faceAscent(face),
	}
}

// wrapText 按换行符分段后逐段折行。
func wrapText(text string, face font.Face, wrapW float64) []string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	paras := strings.Split(text, "\n")
	out := make([]string, 0, len(paras))
	for _, p := range paras {
		out = append(out, wrapParagraph(p, face, wrapW)...)
	}
	if len(out) == 0 {
		out = []string{""}
	}
	return out
}

// wrapParagraph 单段折行：优先在空格处断行，否则按字符断（中文场景即按字断）。
func wrapParagraph(p string, face font.Face, wrapW float64) []string {
	if p == "" {
		return []string{""}
	}
	if wrapW <= 0 || measure(face, p) <= wrapW {
		return []string{p}
	}
	runes := []rune(p)
	lines := make([]string, 0, len(runes)/8+1)
	start := 0
	lastSpace := -1
	for i := start; i < len(runes); i++ {
		if runes[i] == ' ' || runes[i] == '\t' || runes[i] == '\u3000' {
			lastSpace = i
		}
		if measure(face, string(runes[start:i+1])) <= wrapW {
			continue
		}
		cut := i
		if lastSpace > start {
			cut = lastSpace
			lines = append(lines, strings.TrimRight(string(runes[start:cut]), " \t\u3000"))
			start = cut + 1
		} else {
			if cut <= start {
				cut = start + 1 // 单个字符就超宽时也要前进，避免死循环
			}
			lines = append(lines, string(runes[start:cut]))
			start = cut
		}
		lastSpace = -1
		i = start - 1
	}
	if start < len(runes) {
		lines = append(lines, strings.TrimRight(string(runes[start:]), " \t\u3000"))
	}
	if len(lines) == 0 {
		lines = []string{p}
	}
	return lines
}

// truncateWithEllipsis 截断到最大宽度并追加省略号（二分找最长可容纳前缀）。
// force 为 true 时即使原文本未超宽也追加省略号（用于「已丢弃后续行」的场景）。
func truncateWithEllipsis(s string, face font.Face, maxW float64, force bool) string {
	if maxW <= 0 {
		return s
	}
	if !force && measure(face, s) <= maxW {
		return s
	}
	const ell = "…"
	ew := measure(face, ell)
	runes := []rune(s)
	lo, hi := 0, len(runes)
	for lo < hi {
		mid := (lo + hi + 1) / 2
		if measure(face, string(runes[:mid]))+ew <= maxW {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	if lo <= 0 {
		return ell
	}
	return string(runes[:lo]) + ell
}
