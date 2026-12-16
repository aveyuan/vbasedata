package cache

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/aveyuan/vbasedata/v2/internal/testenv"
	"github.com/aveyuan/vbasedata/v2/redisx"
)

func TestRedisCache_LocalEnv(t *testing.T) {
	testenv.RequireIntegration(t)
	addr, usingDefault := testenv.EnvDefault("VB_TEST_REDIS_ADDR", "127.0.0.1:6379")
	rdb, closeFn, err := redisx.New(&redisx.Config{
		Addr:         []string{addr},
		Auth:         os.Getenv("VB_TEST_REDIS_AUTH"),
		DB:           testenv.EnvIntDefault("VB_TEST_REDIS_DB", 0),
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
		t.Fatalf("redisx.New: %v", err)
	}
	defer closeFn()

	key := fmt.Sprintf("vbasedata:v2:test:cache:%d", time.Now().UnixNano())
	t.Cleanup(func() { _ = rdb.Del(context.Background(), key).Err() })

	c := New(rdb, 1, time.Minute)
	if _, ok := c.(*RedisCache); !ok {
		t.Fatalf("New returned %T, want *RedisCache", c)
	}
	if err := c.Set(key, "answer"); err != nil {
		t.Fatalf("Set: %v", err)
	}
	if !c.Verify(key, "answer", true) {
		t.Fatal("Verify did not accept stored answer")
	}
	if c.Verify(key, "answer", false) {
		t.Fatal("Verify accepted an already-consumed answer")
	}

	if err := c.Set(key, "invalid"); err != nil {
		t.Fatalf("Set invalid value: %v", err)
	}
	if err := c.Incr(key); err != nil {
		t.Fatalf("Incr invalid value: %v", err)
	}
	if got := c.Get(key, false); got != "1" {
		t.Fatalf("Incr invalid value = %q, want 1", got)
	}
	if err := c.Incr(key); err != nil {
		t.Fatalf("second Incr: %v", err)
	}
	if got := c.Get(key, false); got != "2" {
		t.Fatalf("second Incr = %q, want 2", got)
	}
}

func TestNew_FallsBackToLRU(t *testing.T) {
	c := New(nil, 1, time.Minute)
	if _, ok := c.(*LruCache); !ok {
		t.Fatalf("New(nil) returned %T, want *LruCache", c)
	}
}

func TestRedisCache_OptionsAndNilSafety(t *testing.T) {
	c := NewRedis(nil, time.Minute,
		WithPrefix("app:captcha:"),
		WithTimeout(2*time.Second),
		WithLogger(testenv.DiscardLogger()),
	)
	if got := c.fullKey("abc"); got != "app:captcha:abc" {
		t.Errorf("fullKey = %q, want app:captcha:abc", got)
	}
	if c.timeout != 2*time.Second {
		t.Errorf("timeout = %v, want 2s", c.timeout)
	}
	if err := c.Set("k", "v"); err == nil {
		t.Error("Set on nil client should return error")
	}
	if err := c.Incr("k"); err == nil {
		t.Error("Incr on nil client should return error")
	}
	if got := c.Get("k", true); got != "" {
		t.Errorf("Get on nil client = %q, want empty", got)
	}
	if c.Verify("k", "v", true) {
		t.Error("Verify on nil client should return false")
	}
}
