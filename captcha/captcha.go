package captcha

import (
	"errors"
	"image/color"
	"time"

	"github.com/aveyuan/base64Captcha"
	"github.com/aveyuan/vbasedata/v2/cache"
)

type Config struct {
	Width   int         `json:"width" yaml:"width"`
	Height  int         `json:"height" yaml:"height"`
	Fonts   []string    `json:"fonts" yaml:"fonts"`
	BgColor *color.RGBA `json:"bg_color" yaml:"bg_color"`
}

type Captcha struct {
	stor    base64Captcha.Store
	captcha *base64Captcha.Captcha
}

func normalizeConfig(c *Config) Config {
	var cfg Config
	if c != nil {
		cfg = *c
		if len(c.Fonts) > 0 {
			cfg.Fonts = append([]string(nil), c.Fonts...)
		}
		if c.BgColor != nil {
			bg := *c.BgColor
			cfg.BgColor = &bg
		}
	}
	if cfg.Width <= 0 {
		cfg.Width = 320
	}
	if cfg.Height <= 0 {
		cfg.Height = 120
	}
	if len(cfg.Fonts) == 0 {
		cfg.Fonts = []string{"actionj.ttf"}
	}
	if cfg.BgColor == nil {
		cfg.BgColor = &color.RGBA{R: 255, G: 255, B: 255, A: 255}
	}
	return cfg
}

// New 创建数学验证码实例（不会修改调用方传入的 Config）。
// 当 stor 为 nil 时，默认使用内存 LRU 缓存。
func New(c *Config, stor base64Captcha.Store) *Captcha {
	cfg := normalizeConfig(c)
	if stor == nil {
		stor = cache.NewLru(1000, 5*time.Minute)
	}

	driver := (&base64Captcha.DriverMath{
		Width:   cfg.Width,
		Height:  cfg.Height,
		Fonts:   cfg.Fonts,
		BgColor: cfg.BgColor,
	}).ConvertFonts()

	return &Captcha{
		stor:    stor,
		captcha: base64Captcha.NewCaptcha(driver, stor),
	}
}

// Generate creates a captcha image and stores its answer. The answer is never
// returned to callers, preventing accidental disclosure in an API response.
func (c *Captcha) Generate() (id, image string, err error) {
	if c == nil || c.captcha == nil {
		return "", "", errors.New("captcha is not initialized")
	}
	id, image, _, err = c.captcha.Generate()
	return id, image, err
}

// Verify validates and consumes a captcha answer.
func (c *Captcha) Verify(id, value string) bool {
	if c == nil || c.stor == nil {
		return false
	}
	return c.stor.Verify(id, value, true)
}
