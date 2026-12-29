package server

import (
	"context"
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

type flightWait struct {
	done chan struct{}
}

// aiResultCache 极简内存短时缓存 + 并发 singleflight 合并（防相同命盘重复扣费）
type aiResultCache struct {
	mu       sync.RWMutex
	maxSize  int
	ttl      time.Duration
	items    map[string]cacheEntry
	inflight map[string]*flightWait
}

func newAIResultCache(maxSize int, ttl time.Duration) *aiResultCache {
	return &aiResultCache{
		maxSize:  maxSize,
		ttl:      ttl,
		items:    make(map[string]cacheEntry, maxSize),
		inflight: make(map[string]*flightWait),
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

// AcquireFlight 尝试获取该 key 的推演执行权：
// - 若当前无并发推演，返回 (releaseFn, true)，调用方推演结束后必须 defer releaseFn()；
// - 若已有相同命盘正在推演中，则阻塞等待对方完成（或 ctx 取消），返回 (nil, false)，随后调用方再查 Get(key) 即可复用结果。
func (c *aiResultCache) AcquireFlight(ctx context.Context, key string) (func(), bool) {
	if c == nil || key == "" {
		return func() {}, true
	}
	c.mu.Lock()
	if w, running := c.inflight[key]; running {
		c.mu.Unlock()
		select {
		case <-w.done:
		case <-ctx.Done():
		}
		return nil, false
	}
	w := &flightWait{done: make(chan struct{})}
	c.inflight[key] = w
	c.mu.Unlock()

	var once sync.Once
	return func() {
		once.Do(func() {
			c.mu.Lock()
			delete(c.inflight, key)
			c.mu.Unlock()
			close(w.done)
		})
	}, true
}

func (c *aiResultCache) Set(key, reply, model string) {
	if c == nil || key == "" || reply == "" {
		return
	}
	now := time.Now()
	c.mu.Lock()
	defer c.mu.Unlock()

	if len(c.items) >= c.maxSize {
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
