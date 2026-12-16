package redis

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/aveyuan/vbasedata/v2/cache"
	goredis "github.com/redis/go-redis/v9"
)

const defaultRedisTimeout = 5 * time.Second

var errRedisClientNil = errors.New("redis cache client is nil")

// Option configures optional behaviors on Cache.
type Option func(*Cache)

// WithPrefix adds a key prefix to isolate keys in a shared Redis DB.
func WithPrefix(prefix string) Option {
	return func(c *Cache) {
		c.prefix = prefix
	}
}

// WithLogger configures a logger used to report unexpected Redis errors.
func WithLogger(logger *slog.Logger) Option {
	return func(c *Cache) {
		c.logger = logger
	}
}

// WithTimeout sets the per-operation timeout for Redis commands.
func WithTimeout(timeout time.Duration) Option {
	return func(c *Cache) {
		if timeout > 0 {
			c.timeout = timeout
		}
	}
}

// Cache stores short-lived values in Redis. Expiration is renewed on Set
// and Incr, matching lru.Cache's write behavior.
type Cache struct {
	client     goredis.UniversalClient
	expiration time.Duration
	prefix     string
	timeout    time.Duration
	logger     *slog.Logger
}

var _ cache.Cache = (*Cache)(nil)

// New 创建基于 Redis 的短期缓存实现。
func New(client goredis.UniversalClient, expiration time.Duration, opts ...Option) *Cache {
	c := &Cache{
		client:     client,
		expiration: expiration,
		timeout:    defaultRedisTimeout,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(c)
		}
	}
	return c
}

func (c *Cache) fullKey(id string) string {
	if c.prefix == "" {
		return id
	}
	return c.prefix + id
}

func (c *Cache) opContext() (context.Context, context.CancelFunc) {
	timeout := c.timeout
	if timeout <= 0 {
		timeout = defaultRedisTimeout
	}
	return context.WithTimeout(context.Background(), timeout)
}

func (c *Cache) logError(op, key string, err error) {
	if err == nil || errors.Is(err, goredis.Nil) {
		return
	}
	if c.logger != nil {
		c.logger.Warn("redis cache operation failed", "op", op, "key", key, "error", err)
	}
}

func (c *Cache) Set(id, value string) error {
	if c == nil || c.client == nil {
		return errRedisClientNil
	}
	ctx, cancel := c.opContext()
	defer cancel()
	key := c.fullKey(id)
	err := c.client.Set(ctx, key, value, c.expiration).Err()
	c.logError("set", key, err)
	return err
}

func (c *Cache) getString(id string, clear bool) (string, error) {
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

func (c *Cache) Get(id string, clear bool) string {
	if c == nil || c.client == nil {
		return ""
	}
	value, err := c.getString(id, clear)
	if err != nil {
		return ""
	}
	return value
}

func (c *Cache) Incr(id string) error {
	if c == nil || c.client == nil {
		return errRedisClientNil
	}
	ctx, cancel := c.opContext()
	defer cancel()
	key := c.fullKey(id)
	_, err := redisCacheIncr.Run(ctx, c.client, []string{key}, c.expirationMilliseconds()).Result()
	c.logError("incr", key, err)
	return err
}

func (c *Cache) Verify(id, answer string, clear bool) bool {
	if c == nil || c.client == nil {
		return false
	}
	value, err := c.getString(id, clear)
	return err == nil && value == answer
}

func (c *Cache) expirationMilliseconds() int64 {
	if c.expiration <= 0 {
		return 0
	}
	if c.expiration < time.Millisecond {
		return 1
	}
	return c.expiration.Milliseconds()
}

var redisCacheGetDel = goredis.NewScript(`
local value = redis.call('GET', KEYS[1])
if value then
  redis.call('DEL', KEYS[1])
end
return value
`)

var redisCacheIncr = goredis.NewScript(`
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
