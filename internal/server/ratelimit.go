package server

import (
	"fmt"
	"sync"
	"time"
)

type ipRateBucket struct {
	minTimestamps []time.Time
	dayKey        string
	dayCount      int
}

// RateLimiter 轻量 IP 级防刷限流器（按分钟滑动窗口 + 按北京自然日配额）
type RateLimiter struct {
	mu       sync.Mutex
	perMin   int
	perDay   int
	buckets  map[string]*ipRateBucket
	cstLoc   *time.Location
}

func NewRateLimiter(perMin, perDay int) *RateLimiter {
	return &RateLimiter{
		perMin:  perMin,
		perDay:  perDay,
		buckets: make(map[string]*ipRateBucket),
		cstLoc:  time.FixedZone("CST", 8*3600),
	}
}

// Allow 检查该 IP 本次 AI 请求是否放行；若超限返回友好中文提示
func (rl *RateLimiter) Allow(ip string) (bool, string) {
	if rl == nil || (rl.perMin <= 0 && rl.perDay <= 0) {
		return true, ""
	}
	now := time.Now().In(rl.cstLoc)
	dayKey := now.Format("2006-01-02")

	rl.mu.Lock()
	defer rl.mu.Unlock()

	// 惰性清理过期 IP 桶，防止公网长期运行内存无界增长
	if len(rl.buckets) > 1000 {
		cutoffClean := now.Add(-1 * time.Minute)
		for k, v := range rl.buckets {
			if v.dayKey != dayKey && (len(v.minTimestamps) == 0 || v.minTimestamps[len(v.minTimestamps)-1].Before(cutoffClean)) {
				delete(rl.buckets, k)
			}
		}
	}

	b, ok := rl.buckets[ip]
	if !ok {
		b = &ipRateBucket{dayKey: dayKey}
		rl.buckets[ip] = b
	}

	// 跨天清零每日计数
	if b.dayKey != dayKey {
		b.dayKey = dayKey
		b.dayCount = 0
	}

	// 清理 60 秒前的分钟窗口时间戳
	cutoff := now.Add(-1 * time.Minute)
	valid := b.minTimestamps[:0]
	for _, ts := range b.minTimestamps {
		if ts.After(cutoff) {
			valid = append(valid, ts)
		}
	}
	b.minTimestamps = valid

	if rl.perMin > 0 && len(b.minTimestamps) >= rl.perMin {
		return false, fmt.Sprintf("推演过于频繁，请稍候片刻（每分钟限 %d 次）后再试", rl.perMin)
	}
	if rl.perDay > 0 && b.dayCount >= rl.perDay {
		return false, fmt.Sprintf("今日免费结缘推演次数已达上限（每日 %d 次），请明日再来观星", rl.perDay)
	}

	b.minTimestamps = append(b.minTimestamps, now)
	b.dayCount++
	return true, ""
}
