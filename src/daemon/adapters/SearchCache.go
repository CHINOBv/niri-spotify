// SearchCache provides a small TTL cache for Spotify catalog searches.
package adapters

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"niri-spotify-daemon/domain"
)

type SearchCache struct {
	ttl     time.Duration
	entries map[string]searchCacheEntry
	mu      sync.RWMutex
}

type searchCacheEntry struct {
	result    *domain.SearchResult
	expiresAt time.Time
}

func NewSearchCache(ttl time.Duration) *SearchCache {
	return &SearchCache{ttl: ttl, entries: make(map[string]searchCacheEntry)}
}

func (c *SearchCache) Get(query string, limit int, offset int) (*domain.SearchResult, bool) {
	key := cacheKey(query, limit, offset)
	c.mu.RLock()
	entry, ok := c.entries[key]
	c.mu.RUnlock()
	if !ok || time.Now().After(entry.expiresAt) {
		if ok {
			c.mu.Lock()
			delete(c.entries, key)
			c.mu.Unlock()
		}
		return nil, false
	}
	return entry.result, true
}

func (c *SearchCache) Set(query string, limit int, offset int, result *domain.SearchResult) {
	if result == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries[cacheKey(query, limit, offset)] = searchCacheEntry{result: result, expiresAt: time.Now().Add(c.ttl)}
}

func cacheKey(query string, limit int, offset int) string {
	return fmt.Sprintf("%s:%d:%d", strings.ToLower(strings.TrimSpace(query)), limit, offset)
}
