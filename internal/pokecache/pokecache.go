package pokecache

import (
	"sync"
	"time"
)

type Cache struct {
	cache map[string]cacheEntry
	mu    sync.Mutex
}

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

func NewCache(interval time.Duration) *Cache {
	ticks := time.NewTicker(interval)
	c := &Cache{cache: make(map[string]cacheEntry)}
	go c.reapLoop(interval, ticks.C)
	return c
}

func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.cache[key] = cacheEntry{createdAt: time.Now(), val: val}
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	v, ok := c.cache[key]
	if !ok {
		return nil, false
	}
	return v.val, true
}

func (c *Cache) reapLoop(interval time.Duration, tick <-chan time.Time) {
	for range tick {
		c.mu.Lock()
		for k, v := range c.cache {
			timeSince := time.Since(v.createdAt)
			if timeSince > interval {
				delete(c.cache, k)
			}
		}
		c.mu.Unlock()
	}
}
