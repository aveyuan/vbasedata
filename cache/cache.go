package cache

import (
	"time"

	redis "github.com/redis/go-redis/v9"
)

// Cache holds short-lived string values used for verification codes and
// rate-limiting counters. Get and Verify can consume the value atomically.
// When clear is true, Verify consumes (deletes) the key regardless of whether
// the answer matched, preventing brute-force retries against the same ID.
type Cache interface {
	Set(id, value string) error
	Get(id string, clear bool) string
	Incr(id string) error
	Verify(id, answer string, clear bool) bool
}

// New uses Redis when a client is configured; otherwise it keeps values
// in an in-process LRU cache.
func New(client redis.UniversalClient, size int, expiration time.Duration, opts ...RedisOption) Cache {
	if client != nil {
		return NewRedis(client, expiration, opts...)
	}
	return NewLru(size, expiration)
}
