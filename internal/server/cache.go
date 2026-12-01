package server

import (
	"crypto/sha256"
	"encoding/hex"
	"sync"
	"time"

	"fortune-master/internal/llm"
)

type cacheEntry struct {
	reply     string
	model     string
	createdAt time.Time
	expireAt  time.Time
}

// aiResultCache 极简内存短时缓存（防相同命盘重复扣费，仅用于八字/合盘/星座确定性排盘）
type aiResultCache struct {
	mu      sync.RWMutex
	maxSize int
	ttl     time.Duration
	items   map[string]cacheEntry
}

func newAIResultCache(maxSize int, ttl time.Duration) *aiResultCache {
	return &aiResultCache{
		maxSize: maxSize,
		ttl:     ttl,
		items:   make(map[string]cacheEntry, maxSize),
	}
}

func makeCacheKey(kind string, messages []llm.Message) string {
	h := sha256.New()
	h.Write([]byte(kind))
	for _, m := range messages {
		h.Write([]byte{0})
		h.Write([]byte(m.Role))
		h.Write([]byte{1})
		h.Write([]byte(m.Content))
	}
	return hex.EncodeToString(h.Sum(nil))
}

func (c *aiResultCache) Get(key string) (string, string, bool) {
	if c == nil || key == "" {
		return "", "", false
	}
	c.mu.RLock()
	e, ok := c.items[key]
	c.mu.RUnlock()
	if !ok || time.Now().After(e.expireAt) {
		return "", "", false
	}
	return e.reply, e.model, true
}

func (c *aiResultCache) Set(key, reply, model string) {
	if c == nil || key == "" || reply == "" {
		return
	}
	now := time.Now()
	c.mu.Lock()
	defer c.mu.Unlock()

	if len(c.items) >= c.maxSize {
		// 先清过期项，若仍满则淘汰最旧一条
		var oldestKey string
		var oldestTime time.Time
		for k, v := range c.items {
			if now.After(v.expireAt) {
				delete(c.items, k)
				continue
			}
			if oldestKey == "" || v.createdAt.Before(oldestTime) {
				oldestKey = k
				oldestTime = v.createdAt
			}
		}
		if len(c.items) >= c.maxSize && oldestKey != "" {
			delete(c.items, oldestKey)
		}
	}

	c.items[key] = cacheEntry{
		reply:     reply,
		model:     model,
		createdAt: now,
		expireAt:  now.Add(c.ttl),
	}
}
