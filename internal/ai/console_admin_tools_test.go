package ai

import (
	"strings"
	"testing"
)

func TestConsoleAdminPath(t *testing.T) {
	ok, err := consoleAdminPath("/admin/api/rules", map[string]string{"keyword": "欢迎 语", "limit": "5"})
	if err != nil {
		t.Fatalf("普通接口不应被拒绝：%v", err)
	}
	if ok != "/admin/api/rules?keyword=%E6%AC%A2%E8%BF%8E+%E8%AF%AD&limit=5" {
		t.Fatalf("查询串拼装异常：%s", ok)
	}
	for _, bad := range []string{
		"/admin/api/ai/console/chat",
		"/admin/api/login",
		"/admin/api/setup/db",
		"/admin/api/system/shutdown",
		"/admin/api/stream",
		"/admin/api/media/1/raw",
		"/etc/passwd",
	} {
		if _, err := consoleAdminPath(bad, nil); err == nil {
			t.Fatalf("应拒绝：%s", bad)
		}
	}
}

func TestDecodeAdminWrite(t *testing.T) {
	m, p, body, err := decodeAdminWrite(`{"method":"post","path":"/admin/api/rules","body":{"name":"x"}}`)
	if err != nil || m != "POST" || p != "/admin/api/rules" || len(body) == 0 {
		t.Fatalf("解析失败：%v %s %s %s", err, m, p, body)
	}
	if _, _, _, err := decodeAdminWrite(`{"method":"GET","path":"/admin/api/rules"}`); err == nil {
		t.Fatal("GET 不应作为写操作")
	}
}

// TestMaskSensitiveJSON 校验接口返回中的敏感字段被递归脱敏。
func TestMaskSensitiveJSON(t *testing.T) {
	raw := []byte(`{"name":"bot","api_key":"sk-123","nested":{"token":"abc","keep":"ok"},"list":[{"password":"p"},{"value":1}]}`)
	out := maskSensitiveJSON(raw)
	for _, secret := range []string{"sk-123", `"abc"`, `"p"`} {
		if strings.Contains(out, secret) {
			t.Fatalf("敏感值未脱敏：%s", out)
		}
	}
	if !strings.Contains(out, `"keep":"ok"`) || !strings.Contains(out, `"name":"bot"`) {
		t.Fatalf("普通字段被误改：%s", out)
	}
	if maskSensitiveJSON([]byte("not-json")) != "not-json" {
		t.Fatal("非 JSON 应原样返回")
	}
}
