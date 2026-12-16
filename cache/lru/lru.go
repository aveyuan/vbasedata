package lru

import (
	"strconv"
	"sync"
	"time"

	"github.com/aveyuan/vbasedata/v2/cache"
	"github.com/hashicorp/golang-lru/v2/expirable"
)

var _ cache.Cache = (*Cache)(nil)

// Cache 是基于内存的带过期时间 LRU 缓存实现。
type Cache struct {
	lru *expirable.LRU[string, string]
	mu  sync.Mutex // 保护多步缓存操作的原子性
}

// New 创建带容量上限与过期时间的内存 LRU 缓存。
func New(size int, exp time.Duration) *Cache {
	return &Cache{
		lru: expirable.NewLRU[string, string](size, nil, exp),
	}
}

func (c *Cache) Set(id string, value string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.lru.Add(id, value)
	return nil
}

func (c *Cache) Get(id string, clear bool) string {
	c.mu.Lock()
	defer c.mu.Unlock()

	value, ok := c.lru.Get(id)
	if !ok {
		return ""
	}
	if clear {
		c.lru.Remove(id)
	}
	return value
}

func (c *Cache) Incr(id string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	value, ok := c.lru.Get(id)
	if !ok {
		c.lru.Add(id, "1")
		return nil
	}

	number, err := strconv.Atoi(value)
	if err != nil {
		c.lru.Add(id, "1")
		return nil
	}
	c.lru.Add(id, strconv.Itoa(number+1))
	return nil
}

func (c *Cache) Verify(id, answer string, clear bool) bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	value, ok := c.lru.Get(id)
	if !ok {
		return false
	}
	if clear {
		c.lru.Remove(id)
	}
	return value == answer
}
