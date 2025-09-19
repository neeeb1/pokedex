package pokecache

import (
	"sync"
	"time"
)

type Cache struct {
	entries      map[string]cacheEntry
	ticker       *time.Ticker
	mu           sync.RWMutex
	reapInterval time.Duration
}

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

func NewCache(interval time.Duration) *Cache {
	t := time.NewTicker(interval)

	cache := Cache{
		entries:      make(map[string]cacheEntry),
		mu:           sync.RWMutex{},
		ticker:       t,
		reapInterval: interval,
	}
	go cache.reapLoop()
	return &cache
}

func (cache *Cache) Add(key string, val []byte) {
	cache.mu.Lock()
	defer cache.mu.Unlock()

	entry := cacheEntry{
		createdAt: time.Now(),
		val:       val,
	}
	cache.entries[key] = entry
}

func (cache *Cache) Get(key string) ([]byte, bool) {
	cache.mu.RLock()
	defer cache.mu.RUnlock()

	entry, ok := cache.entries[key]
	if !ok {
		return nil, ok
	}
	return entry.val, ok
}

func (cache *Cache) reapLoop() {
	for {
		<-cache.ticker.C
		cache.mu.Lock()
		for key, entry := range cache.entries {
			if time.Since(entry.createdAt) > cache.reapInterval {
				delete(cache.entries, key)
			}
		}
		cache.mu.Unlock()
	}
}
