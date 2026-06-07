package pokecache

import (
	"time"
	"sync"
	
)
type Cache struct {
	cache map[string]cacheEntry
	mu *sync.Mutex
	channel <-chan time.Time
	inter time.Duration
}

type cacheEntry struct {
	createdAt time.Time
	val []byte
}

func NewCache(interval time.Duration) Cache {
	c := Cache{
		mu: &sync.Mutex{},
	}
	tick := time.NewTicker(interval)
	c.channel = tick.C
	c.inter = interval 
	c.cache = make(map[string]cacheEntry)
	go c.reapLoop()
	return c
}

func (c Cache) Add(key string, val []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	_, ok := c.cache[key]
	if !ok {
		c.cache[key] = cacheEntry{
			createdAt: time.Now(),
			val: val,
			//friction point, might need to change var names
		}
		return
	}

} 

func (c Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	value, ok := c.cache[key]
	if !ok {
		
		return nil, false
	}
	return value.val, true
}
func (c Cache) reapLoop() {
	for t := range c.channel {
		c.mu.Lock()
		
		for key, value := range c.cache {
			if t.Sub(value.createdAt) > c.inter {
				delete(c.cache, key)
			}
		}
		c.mu.Unlock()
	}
}
	