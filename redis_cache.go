package vbasedata

import (
	"context"
	"errors"
	"log/slog"
	"time"

	redis "github.com/redis/go-redis/v9"
)

const defaultRedisCacheTimeout = 5 * time.Second

var errRedisCacheClientNil = errors.New("redis cache client is nil")

// RedisCacheOption configures optional behaviors on RedisCache.
type RedisCacheOption func(*RedisCache)

// WithRedisCachePrefix adds a key prefix to isolate keys in a shared Redis DB.
func WithRedisCachePrefix(prefix string) RedisCacheOption {
	return func(c *RedisCache) {
		c.prefix = prefix
	}
}

// WithRedisCacheLogger configures a logger used to report unexpected Redis errors.
func WithRedisCacheLogger(logger *slog.Logger) RedisCacheOption {
	return func(c *RedisCache) {
		c.logger = logger
	}
}

// WithRedisCacheTimeout sets the per-operation timeout for Redis commands.
func WithRedisCacheTimeout(timeout time.Duration) RedisCacheOption {
	return func(c *RedisCache) {
		if timeout > 0 {
			c.timeout = timeout
		}
	}
}

// RedisCache stores short-lived values in Redis. Expiration is renewed on Set
// and Incr, matching LruCache's write behavior.
type RedisCache struct {
	client     redis.UniversalClient
	expiration time.Duration
	prefix     string
	timeout    time.Duration
	logger     *slog.Logger
}

var _ Cache = (*RedisCache)(nil)

func NewRedisCache(client redis.UniversalClient, expiration time.Duration, opts ...RedisCacheOption) *RedisCache {
	c := &RedisCache{
		client:     client,
		expiration: expiration,
		timeout:    defaultRedisCacheTimeout,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(c)
		}
	}
	return c
}

func (c *RedisCache) fullKey(id string) string {
	if c.prefix == "" {
		return id
	}
	return c.prefix + id
}

func (c *RedisCache) opContext() (context.Context, context.CancelFunc) {
	timeout := c.timeout
	if timeout <= 0 {
		timeout = defaultRedisCacheTimeout
	}
	return context.WithTimeout(context.Background(), timeout)
}

func (c *RedisCache) logError(op, key string, err error) {
	if err == nil || errors.Is(err, redis.Nil) {
		return
	}
	if c.logger != nil {
		c.logger.Warn("redis cache operation failed", "op", op, "key", key, "error", err)
	}
}

func (c *RedisCache) Set(id, value string) error {
	if c == nil || c.client == nil {
		return errRedisCacheClientNil
	}
	ctx, cancel := c.opContext()
	defer cancel()
	key := c.fullKey(id)
	err := c.client.Set(ctx, key, value, c.expiration).Err()
	c.logError("set", key, err)
	return err
}

func (c *RedisCache) getString(id string, clear bool) (string, error) {
	ctx, cancel := c.opContext()
	defer cancel()
	key := c.fullKey(id)

	if clear {
		// 使用 Lua 原子实现 GET+DEL，兼容 Redis < 6.2（GETDEL 自 6.2 才引入）。
		val, err := redisCacheGetDel.Run(ctx, c.client, []string{key}).Text()
		c.logError("getdel", key, err)
		return val, err
	}
	val, err := c.client.Get(ctx, key).Result()
	c.logError("get", key, err)
	return val, err
}

func (c *RedisCache) Get(id string, clear bool) string {
	if c == nil || c.client == nil {
		return ""
	}
	value, err := c.getString(id, clear)
	if err != nil {
		return ""
	}
	return value
}

func (c *RedisCache) Incr(id string) error {
	if c == nil || c.client == nil {
		return errRedisCacheClientNil
	}
	ctx, cancel := c.opContext()
	defer cancel()
	key := c.fullKey(id)
	_, err := redisCacheIncr.Run(ctx, c.client, []string{key}, c.expirationMilliseconds()).Result()
	c.logError("incr", key, err)
	return err
}

func (c *RedisCache) Verify(id, answer string, clear bool) bool {
	if c == nil || c.client == nil {
		return false
	}
	value, err := c.getString(id, clear)
	return err == nil && value == answer
}

func (c *RedisCache) expirationMilliseconds() int64 {
	if c.expiration <= 0 {
		return 0
	}
	if c.expiration < time.Millisecond {
		return 1
	}
	return c.expiration.Milliseconds()
}

var redisCacheGetDel = redis.NewScript(`
local value = redis.call('GET', KEYS[1])
if value then
  redis.call('DEL', KEYS[1])
end
return value
`)

var redisCacheIncr = redis.NewScript(`
local result = redis.pcall('INCR', KEYS[1])
if type(result) == 'table' and result.err then
  result = 1
  if ARGV[1] == '0' then
    redis.call('SET', KEYS[1], result)
  else
    redis.call('SET', KEYS[1], result, 'PX', ARGV[1])
  end
  return result
end
if ARGV[1] ~= '0' then
  redis.call('PEXPIRE', KEYS[1], ARGV[1])
end
return result
`)
