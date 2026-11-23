// Package web 管理后台前端资源：
// Go html/template 输出页面外壳 + 原生 ES Module + 原生 CSS，
// embed.FS 打进二进制（无构建链、无 CDN 依赖、离线可用）。
package web

import (
	"bytes"
	"embed"
	"fmt"
	"html/template"
	"io/fs"
)

//go:generate go run ../cmd/genweb

//go:embed templates/*.html
var templatesFS embed.FS

//go:embed static
var staticFS embed.FS

// staticdist 为构建期混淆压缩后的 JS 副本（目录结构镜像 static，见 cmd/genweb）。
// 由 go generate ./web 生成；不存在 JS 时自动回退 static 原始版。
//
//go:embed all:staticdist
var distFS embed.FS

// ShellData 页面外壳渲染数据。
type ShellData struct {
	Nonce   string // CSP nonce（内联主题预读脚本）
	CSRF    string // 会话 CSRF 令牌（未登录为空）
	State   string // 引导状态（need_db / need_admin_password / ready）
	Version string // 版本号
}

var shellTpl = template.Must(template.ParseFS(templatesFS, "templates/*.html"))

// assetVer 构建标识：genweb 写入的 staticdist/.build 时间戳（缺省 dev）。
// 拼进 main.js?v= 查询参数，前端每次重新生成都强制浏览器拉新（含 ES Module 缓存）。
var assetVer = func() string {
	b, err := fs.ReadFile(distFS, "staticdist/.build")
	if err != nil || len(b) == 0 {
		return "dev"
	}
	return string(bytes.TrimSpace(b))
}()

// Shell 渲染页面外壳。Version 追加前端构建标识（v1.0.0-20260925xxxxxx），
// 让模块导入（?v=）在每次前端重新生成后都拿到新 URL，规避浏览器缓存。
func Shell(d ShellData) ([]byte, error) {
	d.Version = d.Version + "-" + assetVer
	var buf bytes.Buffer
	if err := shellTpl.Execute(&buf, d); err != nil {
		return nil, fmt.Errorf("web: 渲染外壳失败: %w", err)
	}
	return buf.Bytes(), nil
}

// Static 返回静态资源文件系统（根路径下直接是 css/ js/ img/）。
// staticdist 存在混淆版 JS 时优先返回它，否则回退 static 原始版。
func Static() fs.FS {
	entries, err := fs.ReadDir(distFS, "staticdist/js")
	if err == nil && len(entries) > 0 {
		sub, subErr := fs.Sub(distFS, "staticdist")
		if subErr == nil {
			return sub
		}
	}
	sub, _ := fs.Sub(staticFS, "static")
	return sub
}
