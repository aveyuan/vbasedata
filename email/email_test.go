package email

import (
	"os"
	"strings"
	"testing"

	"github.com/aveyuan/vbasedata/v2/internal/testenv"
)

func TestEmail_SendMsg(t *testing.T) {
	testenv.RequireIntegration(t)
	host, d1 := testenv.EnvDefault("VB_TEST_SMTP_HOST", "127.0.0.1")
	port, d2 := testenv.EnvDefault("VB_TEST_SMTP_PORT", "25")
	from, d3 := testenv.EnvDefault("VB_TEST_SMTP_FROM", "test@example.com")
	to, d4 := testenv.EnvDefault("VB_TEST_SMTP_TO", "test@example.com")
	user := os.Getenv("VB_TEST_SMTP_USER")
	pass := os.Getenv("VB_TEST_SMTP_PASS")
	tlsEnv := strings.TrimSpace(os.Getenv("VB_TEST_SMTP_TLS"))
	useTLS := tlsEnv == "1" || strings.EqualFold(tlsEnv, "true")
	usingDefault := d1 || d2 || d3 || d4

	e := New(&Config{
		Username: user,
		Password: pass,
		Host:     host,
		Port:     port,
		From:     from,
		Tls:      useTLS,
	}, testenv.DiscardLogger())

	err := e.SendMsg(&Msg{
		Title:    "vbasedata v2 SMTP test",
		Body:     "this is a test message from vbasedata v2",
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

	eNilCfg := New(nil, testenv.DiscardLogger())
	if err := eNilCfg.SendMsg(&Msg{}); err == nil {
		t.Error("expected error for nil Config")
	}

	e := New(&Config{Host: "smtp.example.com", From: "a@example.com"}, testenv.DiscardLogger())
	if err := e.SendMsg(nil); err == nil {
		t.Error("expected error for nil Msg")
	}

	eEmptyHost := New(&Config{Host: "  ", From: "a@example.com"}, testenv.DiscardLogger())
	if err := eEmptyHost.SendMsg(&Msg{To: "b@example.com"}); err == nil {
		t.Error("expected error for empty SMTP host")
	}

	eBadPort := New(&Config{Host: "smtp.example.com", Port: "invalid", From: "a@example.com"}, testenv.DiscardLogger())
	if err := eBadPort.SendMsg(&Msg{To: "b@example.com", Title: "t", Body: "b"}); err == nil {
		t.Error("expected error for invalid SMTP port")
	}

	eNoRecipient := New(&Config{Host: "smtp.example.com", From: "a@example.com"}, testenv.DiscardLogger())
	if err := eNoRecipient.SendMsg(&Msg{Title: "t", Body: "b"}); err == nil {
		t.Error("expected error when no recipient is provided")
	}
}

func TestConfig_FromFallbackAndTimeout(t *testing.T) {
	cfg := &Config{Form: "legacy@example.com"}
	if got := cfg.fromAddress(); got != "legacy@example.com" {
		t.Errorf("fromAddress fallback = %q, want legacy@example.com", got)
	}
	cfg.From = "modern@example.com"
	if got := cfg.fromAddress(); got != "modern@example.com" {
		t.Errorf("fromAddress prefers From = %q, want modern@example.com", got)
	}
	if got := cfg.sendTimeout(); got != defaultTimeout {
		t.Errorf("default sendTimeout = %v, want %v", got, defaultTimeout)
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
