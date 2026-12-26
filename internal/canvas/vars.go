// 模板变量扫描：动作层在渲染前用它找出模板里出现的 {变量}，
// 再由规则引擎逐个展开后作为 bindings 传入渲染器。
package canvas

import (
	"regexp"
	"sort"
	"strings"
)

// canvasVarPattern 匹配 {变量名}：允许字母、数字、下划线、点、中划线，长度 1~64。
var canvasVarPattern = regexp.MustCompile(`\{([^{}\s]{1,64})\}`)

// Variables 返回模板中出现的变量名（去重、排序）。
// 覆盖文本内容、图片源、二维码内容与背景地址；未命中模板时返回错误。
func (s *Service) Variables(ref string) ([]string, error) {
	tpl, err := s.Resolve(ref)
	if err != nil {
		return nil, err
	}
	return templateVariables(tpl), nil
}

// templateVariables 扫描模板内所有可能含变量的字段。
func templateVariables(tpl *Template) []string {
	if tpl == nil {
		return nil
	}
	seen := make(map[string]struct{})
	collect := func(v string) {
		for _, m := range canvasVarPattern.FindAllStringSubmatch(v, -1) {
			name := strings.TrimSpace(m[1])
			if name != "" {
				seen[name] = struct{}{}
			}
		}
	}
	collect(tpl.Background)
	collect(tpl.Script)
	for _, l := range tpl.Layers {
		collect(l.Text)
		collect(l.Src)
		collect(l.QRText)
		collect(l.Condition)
		collect(l.Script)
		for _, expr := range l.Values {
			collect(expr)
		}
	}
	out := make([]string, 0, len(seen))
	for name := range seen {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}
