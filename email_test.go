package vbasedata

import (
	"os"
	"strings"
	"testing"
)

// TestEmail_SendMsg 通过真实 SMTP 发送一封测试邮件。
// 优先使用 VB_TEST_SMTP_* 环境变量；未设置时回退到默认值，
// 若默认设置发送失败则跳过（视为本地无可用 SMTP），显式配置了才判定失败。
//
// 可用环境变量：
//
//	VB_TEST_SMTP_HOST  SMTP 主机（默认 127.0.0.1）
//	VB_TEST_SMTP_PORT  端口（默认 25）
//	VB_TEST_SMTP_FROM  发件人，对应 EmailConfig.Form（默认 test@example.com）
//	VB_TEST_SMTP_TO    收件人（默认 test@example.com）
//	VB_TEST_SMTP_USER  认证用户名（可选）
//	VB_TEST_SMTP_PASS  认证密码（可选）
//	VB_TEST_SMTP_TLS   置为 1/true 时启用隐式 SSL/TLS（可选）
func TestEmail_SendMsg(t *testing.T) {
	requireIntegration(t)
	host, d1 := testEnvDefault("VB_TEST_SMTP_HOST", "127.0.0.1")
	port, d2 := testEnvDefault("VB_TEST_SMTP_PORT", "25")
	from, d3 := testEnvDefault("VB_TEST_SMTP_FROM", "test@example.com")
	to, d4 := testEnvDefault("VB_TEST_SMTP_TO", "test@example.com")
	user := os.Getenv("VB_TEST_SMTP_USER")
	pass := os.Getenv("VB_TEST_SMTP_PASS")
	tlsEnv := strings.TrimSpace(os.Getenv("VB_TEST_SMTP_TLS"))
	tls := tlsEnv == "1" || strings.EqualFold(tlsEnv, "true")
	usingDefault := d1 || d2 || d3 || d4

	e := NewEmail(&EmailConfig{
		Username: user,
		Password: pass,
		Host:     host,
		Port:     port,
		Form:     from,
		Tls:      tls,
	}, discardLogger())

	err := e.SendMsg(&Msg{
		Title:    "vbasedata SMTP test",
		Body:     "this is a test message from vbasedata",
		To:       to,
		BodyType: TextBodyType,
	})
	if err != nil {
		if usingDefault {
			t.Skipf("smtp is not available at %s:%s with default test settings: %v", host, port, err)
		}
		t.Fatalf("SendMsg: %v", err)
	}
}

func TestEmail_Validation(t *testing.T) {
	var nilEmail *Email
	if err := nilEmail.SendMsg(&Msg{}); err == nil {
		t.Error("expected error for nil Email receiver")
	}

	eNilCfg := NewEmail(nil, discardLogger())
	if err := eNilCfg.SendMsg(&Msg{}); err == nil {
		t.Error("expected error for nil EmailConfig")
	}

	e := NewEmail(&EmailConfig{Host: "smtp.example.com", Form: "a@example.com"}, discardLogger())
	if err := e.SendMsg(nil); err == nil {
		t.Error("expected error for nil Msg")
	}

	eEmptyHost := NewEmail(&EmailConfig{Host: "  ", Form: "a@example.com"}, discardLogger())
	if err := eEmptyHost.SendMsg(&Msg{To: "b@example.com"}); err == nil {
		t.Error("expected error for empty SMTP host")
	}

	eBadPort := NewEmail(&EmailConfig{Host: "smtp.example.com", Port: "invalid", Form: "a@example.com"}, discardLogger())
	if err := eBadPort.SendMsg(&Msg{To: "b@example.com", Title: "t", Body: "b"}); err == nil {
		t.Error("expected error for invalid SMTP port")
	}

	eNoRecipient := NewEmail(&EmailConfig{Host: "smtp.example.com", From: "a@example.com"}, discardLogger())
	if err := eNoRecipient.SendMsg(&Msg{Title: "t", Body: "b"}); err == nil {
		t.Error("expected error when no recipient is provided")
	}
}

func TestEmailConfig_FromFallbackAndTimeout(t *testing.T) {
	cfg := &EmailConfig{Form: "legacy@example.com"}
	if got := cfg.fromAddress(); got != "legacy@example.com" {
		t.Errorf("fromAddress fallback = %q, want legacy@example.com", got)
	}
	cfg.From = "modern@example.com"
	if got := cfg.fromAddress(); got != "modern@example.com" {
		t.Errorf("fromAddress prefers From = %q, want modern@example.com", got)
	}
	if got := cfg.sendTimeout(); got != defaultEmailTimeout {
		t.Errorf("default sendTimeout = %v, want %v", got, defaultEmailTimeout)
	}
	cfg.Timeout = 25
	if got := cfg.sendTimeout().Seconds(); got != 25 {
		t.Errorf("custom sendTimeout = %vs, want 25s", got)
	}
}

func TestMsg_Recipients(t *testing.T) {
	m := &Msg{
		To:     "a@example.com",
		ToList: []string{" b@example.com ", "", "c@example.com"},
	}
	got := m.recipients()
	if len(got) != 3 || got[0] != "a@example.com" || got[1] != "b@example.com" || got[2] != "c@example.com" {
		t.Errorf("recipients = %v, want [a@example.com b@example.com c@example.com]", got)
	}
}
