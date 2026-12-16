package captcha

import (
	"strings"
	"testing"
	"time"

	"github.com/aveyuan/vbasedata/v2/cache"
)

func TestNew_DoesNotMutateInputConfig(t *testing.T) {
	c := &Config{}
	New(c, cache.NewLru(10, time.Minute))

	if c.Width != 0 || c.Height != 0 || len(c.Fonts) != 0 || c.BgColor != nil {
		t.Errorf("New mutated caller config: %+v", c)
	}
}

func TestCaptcha_GenerateAndVerify(t *testing.T) {
	store := cache.NewLru(10, time.Minute)
	c := New(&Config{}, store)

	id, image, err := c.Generate()
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if id == "" {
		t.Fatal("empty captcha id")
	}
	if !strings.HasPrefix(image, "data:image") {
		t.Errorf("image does not look like a data URI: %.20q", image)
	}
	if c.Verify(id, "wrong") {
		t.Error("Verify should fail for a wrong answer")
	}
}

func TestCaptcha_VerifyConsumes(t *testing.T) {
	store := cache.NewLru(10, time.Minute)
	c := New(&Config{}, store)

	id, _, err := c.Generate()
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	answer := store.Get(id, false)
	if answer == "" {
		t.Fatal("captcha answer was not stored")
	}
	if !c.Verify(id, answer) {
		t.Fatal("Verify should succeed for the correct answer")
	}
	if c.Verify(id, answer) {
		t.Error("second Verify should fail (answer already consumed)")
	}
}

func TestNew_NilSafe(t *testing.T) {
	c := New(nil, nil)
	id, image, err := c.Generate()
	if err != nil {
		t.Fatalf("Generate with nil config/store: %v", err)
	}
	if id == "" || image == "" {
		t.Fatalf("expected non-empty id and image")
	}

	var nilCaptcha *Captcha
	if _, _, err := nilCaptcha.Generate(); err == nil {
		t.Error("expected error from nil Captcha.Generate")
	}
	if nilCaptcha.Verify("id", "val") {
		t.Error("expected false from nil Captcha.Verify")
	}
}
