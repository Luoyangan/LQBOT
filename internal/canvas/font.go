package canvas

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/font/sfnt"
)

// defaultFontEnv 覆盖默认中文字体路径（优先级最高）。
const defaultFontEnv = "LQBOT_CANVAS_FONT"

// fontCandidates 平台默认字体候选（按顺序探测，第一个存在的胜出）。
var fontCandidates = []string{
	// Windows
	`C:\Windows\Fonts\msyh.ttc`,
	`C:\Windows\Fonts\msyh.ttf`,
	`C:\Windows\Fonts\simhei.ttf`,
	`C:\Windows\Fonts\simsun.ttc`,
	// Linux
	"/usr/share/fonts/truetype/noto/NotoSansCJK-Regular.ttc",
	"/usr/share/fonts/opentype/noto/NotoSansCJK-Regular.ttc",
	"/usr/share/fonts/truetype/wqy/wqy-microhei.ttc",
	"/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
	// Android
	"/system/fonts/NotoSansCJK-Regular.ttc",
	"/system/fonts/DroidSansFallback.ttf",
	// macOS
	"/System/Library/Fonts/PingFang.ttc",
	"/System/Library/Fonts/STHeiti Light.ttc",
}

// goregularFont 兜底字体（无中文，缺字显示方框，避免完全无法渲染）。
var (
	fallbackOnce sync.Once
	fallbackFont *sfnt.Font
)

// fallback 返回内置兜底字体。
func fallback() *sfnt.Font {
	fallbackOnce.Do(func() {
		f, err := opentype.Parse(goregular.TTF)
		if err == nil {
			fallbackFont = f
		}
	})
	return fallbackFont
}

// fontManager 加载字体文件并缓存 face（按 文件 + 字号）。
type fontManager struct {
	// resolve 把素材库字体 id 解析为本机文件路径（未注入时只走默认字体）。
	resolve func(id uint64) (string, bool)

	mu    sync.Mutex
	fonts map[string]*sfnt.Font
	faces map[string]font.Face

	defOnce sync.Once
	defPath string
}

func newFontManager(resolve func(uint64) (string, bool)) *fontManager {
	return &fontManager{
		resolve: resolve,
		fonts:   map[string]*sfnt.Font{},
		faces:   map[string]font.Face{},
	}
}

// defaultPath 平台默认字体路径（可用环境变量覆盖）；未找到返回空串。
func (m *fontManager) defaultPath() string {
	m.defOnce.Do(func() {
		if p := strings.TrimSpace(os.Getenv(defaultFontEnv)); p != "" {
			if st, err := os.Stat(p); err == nil && !st.IsDir() {
				m.defPath = p
				return
			}
		}
		// 优先探测当前平台的候选，其余平台候选也兜底试一遍（容器/交叉运行场景）。
		for _, p := range orderedCandidates() {
			if st, err := os.Stat(p); err == nil && !st.IsDir() {
				m.defPath = p
				return
			}
		}
	})
	return m.defPath
}

// orderedCandidates 当前平台的候选排前面。
func orderedCandidates() []string {
	prefix := map[string][]string{
		"windows": {`C:\Windows\Fonts\`},
		"linux":   {"/usr/share/fonts/", "/system/fonts/"},
		"android": {"/system/fonts/"},
		"darwin":  {"/System/Library/Fonts/"},
	}[runtime.GOOS]
	if len(prefix) == 0 {
		return fontCandidates
	}
	out := make([]string, 0, len(fontCandidates))
	for _, p := range fontCandidates {
		for _, pre := range prefix {
			if strings.HasPrefix(p, pre) {
				out = append(out, p)
				break
			}
		}
	}
	for _, p := range fontCandidates {
		matched := false
		for _, pre := range prefix {
			if strings.HasPrefix(p, pre) {
				matched = true
				break
			}
		}
		if !matched {
			out = append(out, p)
		}
	}
	return out
}

// fontFile 读取并解析字体文件（带缓存）；解析失败返回 nil。
func (m *fontManager) fontFile(path string) *sfnt.Font {
	m.mu.Lock()
	defer m.mu.Unlock()
	if f, ok := m.fonts[path]; ok {
		return f
	}
	f := loadFontFile(path)
	if f != nil {
		m.fonts[path] = f
	}
	return f
}

// loadFontFile 解析字体文件，支持 ttc/otc 集合（取第 0 个字体）。
func loadFontFile(path string) *sfnt.Font {
	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return nil
	}
	if f, err := opentype.Parse(data); err == nil {
		return f
	}
	if coll, err := opentype.ParseCollection(data); err == nil && coll.NumFonts() > 0 {
		if f, err := coll.Font(0); err == nil {
			return f
		}
	}
	return nil
}

// faceFor 按图层取字体 face：图层字体 → 默认字体 → 内置兜底。
func (m *fontManager) faceFor(l Layer) (font.Face, error) {
	size := l.FontSize
	if size <= 0 {
		size = 24
	}
	if l.FontID > 0 && m.resolve != nil {
		if p, ok := m.resolve(l.FontID); ok && p != "" {
			if face := m.faceAt(p, size); face != nil {
				return face, nil
			}
		}
	}
	if p := m.defaultPath(); p != "" {
		if face := m.faceAt(p, size); face != nil {
			return face, nil
		}
	}
	if f := fallback(); f != nil {
		if face := m.faceOf("builtin:goregular", f, size); face != nil {
			return face, nil
		}
	}
	return nil, fmt.Errorf("canvas: 没有可用字体（可通过环境变量 %s 指定字体文件）", defaultFontEnv)
}

// faceAt 按文件路径取 face（解析失败返回 nil）。
func (m *fontManager) faceAt(path string, size float64) font.Face {
	f := m.fontFile(path)
	if f == nil {
		return nil
	}
	return m.faceOf(path, f, size)
}

// faceOf 创建/复用 face。
func (m *fontManager) faceOf(key string, f *sfnt.Font, size float64) font.Face {
	ck := key + "|" + strconv.FormatFloat(size, 'f', 2, 64)
	m.mu.Lock()
	defer m.mu.Unlock()
	if face, ok := m.faces[ck]; ok {
		return face
	}
	face, err := opentype.NewFace(f, &opentype.FaceOptions{
		Size:    size,
		DPI:     72,
		Hinting: font.HintingFull,
	})
	if err != nil {
		return nil
	}
	m.faces[ck] = face
	return face
}

// faceHeight 返回 face 的行高（像素）。
func faceHeight(f font.Face) float64 {
	if f == nil {
		return 0
	}
	return float64(f.Metrics().Height) / 64
}

// faceAscent 返回 face 的 ascent（像素，基线上方高度）。
func faceAscent(f font.Face) float64 {
	if f == nil {
		return 0
	}
	return float64(f.Metrics().Ascent) / 64
}
