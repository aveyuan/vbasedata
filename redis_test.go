package vbasedata

import (
	"crypto/tls"
	"testing"
	"time"
)

func TestNewRedis_RejectsEmptyAddresses(t *testing.T) {
	cases := []*RedisConfig{
		{},
		{Addr: []string{""}},
		{Addr: []string{"  "}},
	}
	for _, cfg := range cases {
		client, closeFn, err := NewRedis(cfg, discardLogger())
		if err == nil {
			t.Errorf("NewRedis(%+v) returned nil error", cfg)
		}
		if client != nil || closeFn != nil {
			t.Errorf("NewRedis(%+v) returned resources on validation failure", cfg)
		}
	}
}

func TestBuildRedisUniversalOptions(t *testing.T) {
	if _, err := buildRedisUniversalOptions(nil); err == nil {
		t.Fatal("expected error for nil config")
	}

	opts, err := buildRedisUniversalOptions(&RedisConfig{
		Addr:                  []string{" 127.0.0.1:6379 ", "127.0.0.1:6380"},
		Username:              "appuser",
		Auth:                  "secret",
		DialTimeout:           3,
		ReadTimeout:           4,
		WriteTimeout:          5,
		MaxIdleTime:           60,
		TLS:                   true,
		TLSInsecureSkipVerify: true,
	})
	if err != nil {
		t.Fatalf("buildRedisUniversalOptions: %v", err)
	}
	if len(opts.Addrs) != 2 || opts.Addrs[0] != "127.0.0.1:6379" {
		t.Errorf("Addrs = %v, want trimmed addresses", opts.Addrs)
	}
	if opts.Username != "appuser" || opts.Password != "secret" {
		t.Errorf("credentials = (%q, %q), want (appuser, secret)", opts.Username, opts.Password)
	}
	if opts.DialTimeout != 3*time.Second || opts.ReadTimeout != 4*time.Second || opts.WriteTimeout != 5*time.Second {
		t.Errorf("timeouts = (%v, %v, %v)", opts.DialTimeout, opts.ReadTimeout, opts.WriteTimeout)
	}
	if opts.TLSConfig == nil || opts.TLSConfig.MinVersion != tls.VersionTLS12 || !opts.TLSConfig.InsecureSkipVerify {
		t.Errorf("unexpected TLSConfig: %+v", opts.TLSConfig)
	}
}
