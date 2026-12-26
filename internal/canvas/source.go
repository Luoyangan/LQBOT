package canvas

import (
	"context"
	"fmt"
	"image"
	"image/draw"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"

	xdraw "golang.org/x/image/draw"
	_ "golang.org/x/image/webp"

	"lqbot/internal/egress"
)

// maxImageBytes 单张图片上限（远程下载 / 本地读取）。
const maxImageBytes = 20 << 20

// mediaScheme 素材库引用前缀。
const mediaScheme = "media://"

// parseMediaRef 解析 media://<id>，返回素材 id。
func parseMediaRef(src string) (uint64, bool) {
	v := strings.TrimSpace(src)
	if !strings.HasPrefix(strings.ToLower(v), mediaScheme) {
		return 0, false
	}
	id, err := strconv.ParseUint(strings.TrimSpace(v[len(mediaScheme):]), 10, 64)
	if err != nil || id == 0 {
		return 0, false
	}
	return id, true
}

// loadImage 按图片源加载图片：素材库引用或 http(s) 远程地址。
func (s *Service) loadImage(ctx context.Context, src string) (image.Image, error) {
	v := strings.TrimSpace(src)
	if v == "" {
		return nil, fmt.Errorf("canvas: 图片源为空")
	}
	if id, ok := parseMediaRef(v); ok {
		path, ok := s.mediaFilePath(id)
		if !ok {
			return nil, fmt.Errorf("canvas: 素材 %d 不存在", id)
		}
		f, err := os.Open(filepath.Clean(path))
		if err != nil {
			return nil, fmt.Errorf("canvas: 读取素材文件失败: %w", err)
		}
		defer func() { _ = f.Close() }()
		img, _, err := image.Decode(io.LimitReader(f, maxImageBytes))
		if err != nil {
			return nil, fmt.Errorf("canvas: 素材不是可识别的图片: %w", err)
		}
		return img, nil
	}
	lower := strings.ToLower(v)
	if !strings.HasPrefix(lower, "http://") && !strings.HasPrefix(lower, "https://") {
		return nil, fmt.Errorf("canvas: 不支持的图片源（只允许 media:// 或 http(s)）")
	}
	if _, err := egress.CheckURL(v, false); err != nil {
		return nil, fmt.Errorf("canvas: 图片地址不可访问: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, v, nil)
	if err != nil {
		return nil, fmt.Errorf("canvas: 图片请求构造失败: %w", err)
	}
	client := s.httpClient
	if client == nil {
		client = egress.NewClient(5*time.Second, false)
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("canvas: 下载图片失败: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("canvas: 下载图片失败（HTTP %d）", resp.StatusCode)
	}
	if ct := strings.ToLower(resp.Header.Get("Content-Type")); ct != "" && !strings.HasPrefix(ct, "image/") {
		return nil, fmt.Errorf("canvas: 远程资源不是图片（%s）", ct)
	}
	img, _, err := image.Decode(io.LimitReader(resp.Body, maxImageBytes))
	if err != nil {
		return nil, fmt.Errorf("canvas: 远程图片解析失败: %w", err)
	}
	return img, nil
}

// composeImage 把源图按填充方式缩放到目标尺寸，并按圆角/圆形与不透明度做遮罩。
func composeImage(src image.Image, w, h int, fit string, radius float64, circle bool, alpha float64) *image.RGBA {
	w, h = maxInt(w, 1), maxInt(h, 1)
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	if src == nil {
		return dst
	}
	scaleInto(dst, src, fit)
	if alpha < 1 || circle || radius > 0 {
		applyMask(dst, radius, circle, alpha)
	}
	return dst
}

// scaleInto 按 cover / contain / fill 把源图绘制到目标 RGBA。
func scaleInto(dst *image.RGBA, src image.Image, fit string) {
	sb := src.Bounds()
	sw, sh := float64(sb.Dx()), float64(sb.Dy())
	if sw <= 0 || sh <= 0 {
		return
	}
	dw := float64(dst.Bounds().Dx())
	dh := float64(dst.Bounds().Dy())
	switch strings.ToLower(strings.TrimSpace(fit)) {
	case "fill":
		scaleRGBA(dst, dst.Bounds(), src, sb)
	case "contain":
		s := math.Min(dw/sw, dh/sh)
		w, h := int(sw*s+0.5), int(sh*s+0.5)
		ox := (int(dw) - w) / 2
		oy := (int(dh) - h) / 2
		scaleRGBA(dst, image.Rect(ox, oy, ox+w, oy+h), src, sb)
	default: // cover
		s := math.Max(dw/sw, dh/sh)
		cw, ch := dw/s, dh/s
		sx := float64(sb.Min.X) + (sw-cw)/2
		sy := float64(sb.Min.Y) + (sh-ch)/2
		srcRect := image.Rect(int(sx), int(sy), int(sx+cw+0.5), int(sy+ch+0.5)).Intersect(sb)
		scaleRGBA(dst, dst.Bounds(), src, srcRect)
	}
}

// scaleRGBA 高质量缩放（CatmullRom）；目标区域与画布取交集，避免越界。
func scaleRGBA(dst *image.RGBA, dr image.Rectangle, src image.Image, sr image.Rectangle) {
	dr = dr.Intersect(dst.Bounds())
	sr = sr.Intersect(src.Bounds())
	if dr.Empty() || sr.Empty() {
		return
	}
	xdraw.CatmullRom.Scale(dst, dr, src, sr, draw.Over, nil)
}

// applyMask 按圆形/圆角与不透明度调整 alpha 通道。
func applyMask(img *image.RGBA, radius float64, circle bool, alpha float64) {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if circle {
		radius = float64(minInt(w, h)) / 2
	} else {
		radius = math.Min(radius, float64(minInt(w, h))/2)
	}
	if alpha <= 0 {
		alpha = 1
	}
	if alpha > 1 {
		alpha = 1
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			cov := shapeCoverage(x, y, w, h, radius, circle)
			if cov >= 1 && alpha >= 1 {
				continue
			}
			i := img.PixOffset(x, y)
			img.Pix[i+3] = clampByte(float64(img.Pix[i+3]) * cov * alpha)
		}
	}
}

// shapeCoverage 像素的覆盖度（0~1），带 1px 抗锯齿；radius<=0 且非圆形时恒为 1。
func shapeCoverage(x, y, w, h int, radius float64, circle bool) float64 {
	fx := float64(x) + 0.5
	fy := float64(y) + 0.5
	if circle {
		cx, cy := float64(w)/2, float64(h)/2
		d := math.Hypot(fx-cx, fy-cy)
		return clamp01(float64(minInt(w, h))/2 - d + 0.5)
	}
	if radius <= 0 {
		return 1
	}
	qx := math.Min(math.Max(fx, radius), float64(w)-radius)
	qy := math.Min(math.Max(fy, radius), float64(h)-radius)
	d := math.Hypot(fx-qx, fy-qy)
	return clamp01(radius - d + 0.5)
}

func clamp01(v float64) float64 {
	if v <= 0 {
		return 0
	}
	if v >= 1 {
		return 1
	}
	return v
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
