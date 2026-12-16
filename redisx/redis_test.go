package redisx

import (
	"context"
	"crypto/tls"
	"os"
	"testing"
	"time"

	"github.com/aveyuan/vbasedata/v2/internal/testenv"
)

func TestNew_RejectsEmptyAddresses(t *testing.T) {
	cases := []*Config{
		{},
		{Addr: []string{""}},
		{Addr: []string{"  "}},
	}
	for _, cfg := range cases {
		client, closeFn, err := New(cfg, testenv.DiscardLogger())
		if err == nil {
			t.Errorf("New(%+v) returned nil error", cfg)
		}
		if client != nil || closeFn != nil {
			t.Errorf("New(%+v) returned resources on validation failure", cfg)
		}
	}
}

func TestBuildUniversalOptions(t *testing.T) {
	if _, err := buildUniversalOptions(nil); err == nil {
		t.Fatal("expected error for nil config")
	}

	opts, err := buildUniversalOptions(&Config{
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
		t.Fatalf("buildUniversalOptions: %v", err)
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

func TestNew_LocalEnv(t *testing.T) {
	testenv.RequireIntegration(t)
	addr, usingDefault := testenv.EnvDefault("VB_TEST_REDIS_ADDR", "127.0.0.1:6379")
	auth := os.Getenv("VB_TEST_REDIS_AUTH")
	db := testenv.EnvIntDefault("VB_TEST_REDIS_DB", 0)

	rdb, closeFn, err := New(&Config{
		Addr:         []string{addr},
		Auth:         auth,
		DB:           db,
		PoolSize:     2,
		MaxIdle:      1,
		ReadTimeout:  2,
		WriteTimeout: 2,
		MaxIdleTime:  30,
	}, testenv.DiscardLogger())
	if err != nil {
		if usingDefault {
			t.Skipf("redis is not available at %s with default test credentials: %v", addr, err)
		}
		t.Fatalf("New: %v", err)
	}
	defer closeFn()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	key := "vbasedata:v2:test:redis-env"
	if err := rdb.Set(ctx, key, "ok", time.Minute).Err(); err != nil {
		t.Fatalf("redis set: %v", err)
	}
	t.Cleanup(func() {
		_ = rdb.Del(context.Background(), key).Err()
	})

	got, err := rdb.Get(ctx, key).Result()
	if err != nil {
		t.Fatalf("redis get: %v", err)
	}
	if got != "ok" {
		t.Fatalf("redis get = %q, want ok", got)
	}
}
