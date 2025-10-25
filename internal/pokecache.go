package internal

import (
	"sync"
	"time"
)

type Cache struct {
	memory map[string]cacheEntry
	mu     sync.Mutex
}

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

func NewCache(interval time.Duration) *Cache {

	var c Cache
	c.memory = make(map[string]cacheEntry)

	go c.reapLoop(interval)
	return &c

}

func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.memory[key] = cacheEntry{
		createdAt: time.Now(),
		val:       val,
	}
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	val := c.memory[key].val
	//fmt.Printf("%s", val)
	if val != nil {
		return val, true
	}
	return nil, false
}

func (c *Cache) reapLoop(interval time.Duration) {

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for range ticker.C {
		c.mu.Lock()
		for key, val := range c.memory {
			if time.Since(val.createdAt) > interval {
				delete(c.memory, key)
			}
		}
		c.mu.Unlock()
	}
}
