// 表达式与条件求值：让画布图层支持简单计算（{{a+b}}）与显示条件（condition）。
//
// 语法（递归下降，运算符优先级从低到高）：
//   三元    cond ? a : b
//   逻辑或  ||
//   逻辑与  &&
//   比较    == != < <= > >=
//   加减    + -
//   乘除模  * / %
//   一元    ! - +
//   原子    数字 / 字符串（单双引号）/ true / false / null / 标识符（含 a.b）/ 函数调用 / 括号
//
// 标识符从 bindings 取值（变量展开后的字符串），可用于规则里的 {user.id} 这类键。
// 求值失败时由调用方 fail-open（保留原文 / 继续绘制图层）。
package canvas

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

// MaxConditionLen 显示条件最大长度（与字段校验一致）。
const MaxConditionLen = 300

// maxExprDepth 解析 / 求值递归深度上限，避免异常输入耗尽栈。
const maxExprDepth = 64

type exprKind int

const (
	exprNull exprKind = iota
	exprNumber
	exprString
	exprBool
)

// exprValue 表达式求值结果。
type exprValue struct {
	kind exprKind
	num  float64
	str  string
	b    bool
}

func numberValue(n float64) exprValue { return exprValue{kind: exprNumber, num: n} }
func stringValue(s string) exprValue  { return exprValue{kind: exprString, str: s} }
func boolValue(b bool) exprValue      { return exprValue{kind: exprBool, b: b} }
func nullValue() exprValue            { return exprValue{kind: exprNull} }

// toNumber 转数字：布尔按 0/1，字符串尝试解析（失败为 0），空值为 0。
func (v exprValue) toNumber() float64 {
	switch v.kind {
	case exprNumber:
		return v.num
	case exprBool:
		if v.b {
			return 1
		}
		return 0
	case exprString:
		n, err := strconv.ParseFloat(strings.TrimSpace(v.str), 64)
		if err != nil {
			return 0
		}
		return n
	}
	return 0
}

// toBool 转布尔：空值 false，数字非 0，字符串非空且不是 false/no/0。
func (v exprValue) toBool() bool {
	switch v.kind {
	case exprNumber:
		return v.num != 0
	case exprBool:
		return v.b
	case exprString:
		s := strings.ToLower(strings.TrimSpace(v.str))
		return s != "" && s != "false" && s != "no" && s != "0"
	}
	return false
}

// toString 转展示文本：数字去掉多余小数位，空值为空串。
func (v exprValue) toString() string {
	switch v.kind {
	case exprNumber:
		return strconv.FormatFloat(v.num, 'f', -1, 64)
	case exprBool:
		if v.b {
			return "true"
		}
		return "false"
	case exprString:
		return v.str
	}
	return ""
}

// isEmpty 空值判断（null / 空串）。
func (v exprValue) isEmpty() bool {
	return v.kind == exprNull || (v.kind == exprString && strings.TrimSpace(v.str) == "")
}

// ---- 词法 ----

type exprToken struct {
	kind string // num / str / ident / op / eof
	text string
	num  float64
}

func (t exprToken) isOp(op string) bool { return t.kind == "op" && t.text == op }

type exprLexer struct {
	src string
	pos int
}

func (l *exprLexer) tokens() ([]exprToken, error) {
	out := make([]exprToken, 0, 16)
	for {
		l.skipSpace()
		if l.pos >= len(l.src) {
			out = append(out, exprToken{kind: "eof"})
			return out, nil
		}
		c := l.src[l.pos]
		switch {
		case c >= '0' && c <= '9', c == '.' && l.peekDigit():
			tok, err := l.number()
			if err != nil {
				return nil, err
			}
			out = append(out, tok)
		case c == '\'' || c == '"':
			tok, err := l.str()
			if err != nil {
				return nil, err
			}
			out = append(out, tok)
		case isIdentStart(c):
			out = append(out, l.ident())
		default:
			tok, err := l.op()
			if err != nil {
				return nil, err
			}
			out = append(out, tok)
		}
	}
}

func (l *exprLexer) skipSpace() {
	for l.pos < len(l.src) {
		switch l.src[l.pos] {
		case ' ', '\t', '\r', '\n':
			l.pos++
		default:
			return
		}
	}
}

func (l *exprLexer) peekDigit() bool {
	if l.pos+1 >= len(l.src) {
		return false
	}
	c := l.src[l.pos+1]
	return c >= '0' && c <= '9'
}

func (l *exprLexer) number() (exprToken, error) {
	start := l.pos
	for l.pos < len(l.src) && (l.src[l.pos] >= '0' && l.src[l.pos] <= '9') {
		l.pos++
	}
	if l.pos < len(l.src) && l.src[l.pos] == '.' {
		l.pos++
		for l.pos < len(l.src) && l.src[l.pos] >= '0' && l.src[l.pos] <= '9' {
			l.pos++
		}
	}
	raw := l.src[start:l.pos]
	n, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return exprToken{}, fmt.Errorf("canvas: 数字 %q 无效", raw)
	}
	return exprToken{kind: "num", num: n, text: raw}, nil
}

func (l *exprLexer) str() (exprToken, error) {
	quote := l.src[l.pos]
	l.pos++
	var b strings.Builder
	for l.pos < len(l.src) {
		c := l.src[l.pos]
		if c == '\\' && l.pos+1 < len(l.src) {
			b.WriteByte(l.src[l.pos+1])
			l.pos += 2
			continue
		}
		if c == quote {
			l.pos++
			return exprToken{kind: "str", text: b.String()}, nil
		}
		b.WriteByte(c)
		l.pos++
	}
	return exprToken{}, fmt.Errorf("canvas: 字符串缺少结束引号")
}

func (l *exprLexer) ident() exprToken {
	start := l.pos
	for l.pos < len(l.src) {
		c := l.src[l.pos]
		if isIdentPart(c) || c == '.' {
			l.pos++
			continue
		}
		break
	}
	return exprToken{kind: "ident", text: l.src[start:l.pos]}
}

func (l *exprLexer) op() (exprToken, error) {
	rest := l.src[l.pos:]
	for _, two := range []string{"==", "!=", "<=", ">=", "&&", "||"} {
		if strings.HasPrefix(rest, two) {
			l.pos += 2
			return exprToken{kind: "op", text: two}, nil
		}
	}
	switch rest[0] {
	case '+', '-', '*', '/', '%', '!', '<', '>', '(', ')', ',', '?', ':':
		l.pos++
		return exprToken{kind: "op", text: string(rest[0])}, nil
	}
	return exprToken{}, fmt.Errorf("canvas: 无法识别的字符 %q", string(rest[0]))
}

func isIdentStart(c byte) bool {
	return c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func isIdentPart(c byte) bool {
	return isIdentStart(c) || (c >= '0' && c <= '9')
}

// ---- 语法与求值 ----

type exprParser struct {
	tokens   []exprToken
	pos      int
	depth    int
	bindings map[string]string
}

// evalExpr 求值表达式；出错返回 error（调用方 fail-open）。
func evalExpr(src string, bindings map[string]string) (exprValue, error) {
	trimmed := strings.TrimSpace(src)
	if trimmed == "" {
		return nullValue(), fmt.Errorf("canvas: 表达式为空")
	}
	lex := &exprLexer{src: trimmed}
	tokens, err := lex.tokens()
	if err != nil {
		return nullValue(), err
	}
	p := &exprParser{tokens: tokens, bindings: bindings}
	v, err := p.parseExpr()
	if err != nil {
		return nullValue(), err
	}
	if tok := p.peek(); tok.kind != "eof" {
		return nullValue(), fmt.Errorf("canvas: 表达式存在多余内容 %q", tok.text)
	}
	return v, nil
}

// evalCondition 求值显示条件：返回 (是否显示, 是否成功)。
func evalCondition(cond string, bindings map[string]string) (bool, bool) {
	v, err := evalExpr(cond, bindings)
	if err != nil {
		return true, false
	}
	return v.toBool(), true
}

func (p *exprParser) peek() exprToken {
	if p.pos >= len(p.tokens) {
		return exprToken{kind: "eof"}
	}
	return p.tokens[p.pos]
}

func (p *exprParser) next() exprToken {
	tok := p.peek()
	if p.pos < len(p.tokens) {
		p.pos++
	}
	return tok
}

func (p *exprParser) accept(op string) bool {
	if p.peek().isOp(op) {
		p.pos++
		return true
	}
	return false
}

func (p *exprParser) enter() error {
	p.depth++
	if p.depth > maxExprDepth {
		return fmt.Errorf("canvas: 表达式嵌套过深")
	}
	return nil
}

func (p *exprParser) leave() { p.depth-- }

func (p *exprParser) parseExpr() (exprValue, error) {
	if err := p.enter(); err != nil {
		return nullValue(), err
	}
	defer p.leave()
	return p.parseTernary()
}

func (p *exprParser) parseTernary() (exprValue, error) {
	cond, err := p.parseOr()
	if err != nil {
		return nullValue(), err
	}
	if !p.accept("?") {
		return cond, nil
	}
	yes, err := p.parseExpr()
	if err != nil {
		return nullValue(), err
	}
	if !p.accept(":") {
		return nullValue(), fmt.Errorf("canvas: 三元表达式缺少冒号")
	}
	no, err := p.parseExpr()
	if err != nil {
		return nullValue(), err
	}
	if cond.toBool() {
		return yes, nil
	}
	return no, nil
}

func (p *exprParser) parseOr() (exprValue, error) {
	left, err := p.parseAnd()
	if err != nil {
		return nullValue(), err
	}
	for p.accept("||") {
		right, err := p.parseAnd()
		if err != nil {
			return nullValue(), err
		}
		left = boolValue(left.toBool() || right.toBool())
	}
	return left, nil
}

func (p *exprParser) parseAnd() (exprValue, error) {
	left, err := p.parseCompare()
	if err != nil {
		return nullValue(), err
	}
	for p.accept("&&") {
		right, err := p.parseCompare()
		if err != nil {
			return nullValue(), err
		}
		left = boolValue(left.toBool() && right.toBool())
	}
	return left, nil
}

func (p *exprParser) parseCompare() (exprValue, error) {
	left, err := p.parseAdd()
	if err != nil {
		return nullValue(), err
	}
	for {
		tok := p.peek()
		if tok.kind != "op" {
			return left, nil
		}
		switch tok.text {
		case "==", "!=", "<", "<=", ">", ">=":
			p.pos++
		default:
			return left, nil
		}
		right, err := p.parseAdd()
		if err != nil {
			return nullValue(), err
		}
		left = boolValue(compareValues(tok.text, left, right))
	}
}

// compareValues 比较两个值：都是数字则按数字比，否则按字符串比。
func compareValues(op string, a, b exprValue) bool {
	if a.kind == exprNumber || b.kind == exprNumber {
		x, y := a.toNumber(), b.toNumber()
		switch op {
		case "==":
			return x == y
		case "!=":
			return x != y
		case "<":
			return x < y
		case "<=":
			return x <= y
		case ">":
			return x > y
		case ">=":
			return x >= y
		}
		return false
	}
	x, y := a.toString(), b.toString()
	switch op {
	case "==":
		return x == y
	case "!=":
		return x != y
	case "<":
		return x < y
	case "<=":
		return x <= y
	case ">":
		return x > y
	case ">=":
		return x >= y
	}
	return false
}

func (p *exprParser) parseAdd() (exprValue, error) {
	left, err := p.parseMul()
	if err != nil {
		return nullValue(), err
	}
	for {
		tok := p.peek()
		if !tok.isOp("+") && !tok.isOp("-") {
			return left, nil
		}
		p.pos++
		right, err := p.parseMul()
		if err != nil {
			return nullValue(), err
		}
		// 字符串参与加法时按拼接处理，方便 {{'{a}' + x}} 这类模板拼接
		if tok.text == "+" && (left.kind == exprString || right.kind == exprString) {
			left = stringValue(left.toString() + right.toString())
			continue
		}
		if tok.text == "+" {
			left = numberValue(left.toNumber() + right.toNumber())
		} else {
			left = numberValue(left.toNumber() - right.toNumber())
		}
	}
}

func (p *exprParser) parseMul() (exprValue, error) {
	left, err := p.parseUnary()
	if err != nil {
		return nullValue(), err
	}
	for {
		tok := p.peek()
		if !tok.isOp("*") && !tok.isOp("/") && !tok.isOp("%") {
			return left, nil
		}
		p.pos++
		right, err := p.parseUnary()
		if err != nil {
			return nullValue(), err
		}
		switch tok.text {
		case "*":
			left = numberValue(left.toNumber() * right.toNumber())
		case "/":
			y := right.toNumber()
			if y == 0 {
				return nullValue(), fmt.Errorf("canvas: 除数为 0")
			}
			left = numberValue(left.toNumber() / y)
		default:
			y := right.toNumber()
			if y == 0 {
				return nullValue(), fmt.Errorf("canvas: 取模除数为 0")
			}
			left = numberValue(math.Mod(left.toNumber(), y))
		}
	}
}

func (p *exprParser) parseUnary() (exprValue, error) {
	if p.accept("!") {
		v, err := p.parseUnary()
		if err != nil {
			return nullValue(), err
		}
		return boolValue(!v.toBool()), nil
	}
	if p.accept("-") {
		v, err := p.parseUnary()
		if err != nil {
			return nullValue(), err
		}
		return numberValue(-v.toNumber()), nil
	}
	if p.accept("+") {
		v, err := p.parseUnary()
		if err != nil {
			return nullValue(), err
		}
		return numberValue(v.toNumber()), nil
	}
	return p.parsePrimary()
}

func (p *exprParser) parsePrimary() (exprValue, error) {
	tok := p.next()
	switch tok.kind {
	case "num":
		return numberValue(tok.num), nil
	case "str":
		return stringValue(tok.text), nil
	case "ident":
		if p.peek().isOp("(") {
			return p.parseCall(tok.text)
		}
		return p.lookup(tok.text), nil
	case "op":
		if tok.text == "(" {
			v, err := p.parseExpr()
			if err != nil {
				return nullValue(), err
			}
			if !p.accept(")") {
				return nullValue(), fmt.Errorf("canvas: 缺少右括号")
			}
			return v, nil
		}
	}
	return nullValue(), fmt.Errorf("canvas: 表达式语法错误（%q）", tok.text)
}

// parseCall 解析函数调用（当前 token 后的左括号已被 peek 命中）。
func (p *exprParser) parseCall(name string) (exprValue, error) {
	p.accept("(")
	args := make([]exprValue, 0, 2)
	if !p.peek().isOp(")") {
		for {
			v, err := p.parseExpr()
			if err != nil {
				return nullValue(), err
			}
			args = append(args, v)
			if !p.accept(",") {
				break
			}
		}
	}
	if !p.accept(")") {
		return nullValue(), fmt.Errorf("canvas: 函数 %s 缺少右括号", name)
	}
	return callFunction(name, args)
}

// lookup 标识符取值：true / false / null 关键字优先，其次查 bindings。
func (p *exprParser) lookup(name string) exprValue {
	switch strings.ToLower(name) {
	case "true":
		return boolValue(true)
	case "false":
		return boolValue(false)
	case "null", "nil":
		return nullValue()
	}
	if v, ok := p.bindings[name]; ok {
		return stringValue(v)
	}
	return nullValue()
}

// callFunction 内置函数：min / max / round / floor / ceil / abs / len / default / upper / lower。
func callFunction(name string, args []exprValue) (exprValue, error) {
	need := func(n int) error {
		if len(args) < n {
			return fmt.Errorf("canvas: 函数 %s 需要 %d 个参数", name, n)
		}
		return nil
	}
	switch strings.ToLower(name) {
	case "min":
		if err := need(1); err != nil {
			return nullValue(), err
		}
		out := args[0].toNumber()
		for _, a := range args[1:] {
			out = math.Min(out, a.toNumber())
		}
		return numberValue(out), nil
	case "max":
		if err := need(1); err != nil {
			return nullValue(), err
		}
		out := args[0].toNumber()
		for _, a := range args[1:] {
			out = math.Max(out, a.toNumber())
		}
		return numberValue(out), nil
	case "round":
		if err := need(1); err != nil {
			return nullValue(), err
		}
		digits := 0
		if len(args) > 1 {
			digits = int(args[1].toNumber())
		}
		pow := math.Pow(10, float64(digits))
		return numberValue(math.Round(args[0].toNumber()*pow) / pow), nil
	case "floor":
		if err := need(1); err != nil {
			return nullValue(), err
		}
		return numberValue(math.Floor(args[0].toNumber())), nil
	case "ceil":
		if err := need(1); err != nil {
			return nullValue(), err
		}
		return numberValue(math.Ceil(args[0].toNumber())), nil
	case "abs":
		if err := need(1); err != nil {
			return nullValue(), err
		}
		return numberValue(math.Abs(args[0].toNumber())), nil
	case "len":
		if err := need(1); err != nil {
			return nullValue(), err
		}
		return numberValue(float64(len([]rune(args[0].toString())))), nil
	case "default":
		if err := need(2); err != nil {
			return nullValue(), err
		}
		if args[0].isEmpty() {
			return args[1], nil
		}
		return args[0], nil
	case "upper":
		if err := need(1); err != nil {
			return nullValue(), err
		}
		return stringValue(strings.ToUpper(args[0].toString())), nil
	case "lower":
		if err := need(1); err != nil {
			return nullValue(), err
		}
		return stringValue(strings.ToLower(args[0].toString())), nil
	}
	return nullValue(), fmt.Errorf("canvas: 未知函数 %s", name)
}

// expandText 展开文本里的 {{表达式}} 与 {变量}。
// 表达式求值失败时保留原文（fail-open），避免编辑器里的半成品表达式让整张图渲染失败。
func expandText(s string, rep *strings.Replacer, bindings map[string]string) string {
	if !strings.Contains(s, "{") {
		return s
	}
	var b strings.Builder
	rest := s
	for {
		i := strings.Index(rest, "{{")
		if i < 0 {
			break
		}
		j := strings.Index(rest[i+2:], "}}")
		if j < 0 {
			break
		}
		end := i + 2 + j
		b.WriteString(rep.Replace(rest[:i]))
		raw := rest[i : end+2]
		inner := strings.TrimSpace(rest[i+2 : end])
		if v, err := evalExpr(inner, bindings); err == nil {
			b.WriteString(v.toString())
		} else {
			b.WriteString(raw)
		}
		rest = rest[end+2:]
	}
	b.WriteString(rep.Replace(rest))
	return b.String()
}

// conditionVisible 判断图层是否显示：空条件恒显示，求值失败按显示处理。
func conditionVisible(cond string, bindings map[string]string) bool {
	c := strings.TrimSpace(cond)
	if c == "" {
		return true
	}
	if strings.HasPrefix(c, "{{") && strings.HasSuffix(c, "}}") {
		c = strings.TrimSpace(c[2 : len(c)-2])
	}
	// 条件里允许直接写 {变量}：替换成带引号的字面量，兼顾数字与文本比较
	if strings.Contains(c, "{") {
		c = quoteBindings(c, bindings)
	}
	show, ok := evalCondition(c, bindings)
	if !ok {
		return true
	}
	return show
}

// quoteBindings 把条件里的 {变量} 替换成带单引号的字面量。
func quoteBindings(cond string, bindings map[string]string) string {
	if len(bindings) == 0 {
		return cond
	}
	keys := make([]string, 0, len(bindings))
	for k := range bindings {
		if strings.TrimSpace(k) != "" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	pairs := make([]string, 0, len(keys)*2)
	for _, k := range keys {
		val := strings.ReplaceAll(bindings[k], "\\", "\\\\")
		val = strings.ReplaceAll(val, "'", "\\'")
		pairs = append(pairs, "{"+k+"}", "'"+val+"'")
	}
	return strings.NewReplacer(pairs...).Replace(cond)
}
