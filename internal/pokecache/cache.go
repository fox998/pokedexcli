package pokecache

import (
	"sync"
	"time"
)

type cacheEntry struct {
	createdAt time.Time
	bytes     []byte
}

type Cache struct {
	data   map[string]cacheEntry
	mtx    *sync.RWMutex
	ticker *time.Ticker
}

func NewCache(interval time.Duration) Cache {
	cache := Cache{
		data:   make(map[string]cacheEntry),
		mtx:    &sync.RWMutex{},
		ticker: time.NewTicker(interval),
	}

	go cache.reapLoop(interval)
	return cache
}

func (c *Cache) Close() {
	c.ticker.Stop()
}

func (c *Cache) reapLoop(interval time.Duration) {
	for now := range c.ticker.C {
		for key, value := range c.data {
			expire := value.createdAt.Add(interval)

			if !expire.After(now) {
				c.mtx.Lock()
				delete(c.data, key)
				c.mtx.Unlock()
			}
		}
	}
}

func (c *Cache) Add(key string, value []byte) {
	c.mtx.Lock()
	defer c.mtx.Unlock()

	c.data[key] = cacheEntry{createdAt: time.Now(), bytes: value}
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mtx.RLock()
	defer c.mtx.RUnlock()

	val, found := c.data[key]
	return val.bytes, found
}
