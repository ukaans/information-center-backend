package middleware

import (
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/ukaans/information-center-backend/internal/platform/apperr"
	"github.com/ukaans/information-center-backend/internal/platform/response"
)

// RateLimit 是按 key（默认按 IP）的令牌桶。进程内实现，够用。
// 换成 Redis 版本时只替换结构体内部，接口不变。
type RateLimit struct {
	mu      sync.Mutex
	buckets map[string]*bucket
	rate    float64 // 每秒补充令牌数
	burst   float64
}

type bucket struct {
	tokens float64
	last   time.Time
}

func NewRateLimit(ratePerSec float64, burst int) *RateLimit {
	rl := &RateLimit{buckets: make(map[string]*bucket), rate: ratePerSec, burst: float64(burst)}
	go rl.gc()
	return rl
}

func (rl *RateLimit) gc() {
	t := time.NewTicker(5 * time.Minute)
	defer t.Stop()
	for range t.C {
		rl.mu.Lock()
		cutoff := time.Now().Add(-10 * time.Minute)
		for k, b := range rl.buckets {
			if b.last.Before(cutoff) {
				delete(rl.buckets, k)
			}
		}
		rl.mu.Unlock()
	}
}

// Allow 判断是否放行。
func (rl *RateLimit) Allow(key string) bool {
	now := time.Now()
	rl.mu.Lock()
	defer rl.mu.Unlock()

	b, ok := rl.buckets[key]
	if !ok {
		rl.buckets[key] = &bucket{tokens: rl.burst - 1, last: now}
		return true
	}
	b.tokens += now.Sub(b.last).Seconds() * rl.rate
	if b.tokens > rl.burst {
		b.tokens = rl.burst
	}
	b.last = now
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

// Middleware 返回 gin 中间件。接入端用它挡刷量。
func (rl *RateLimit) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !rl.Allow(c.ClientIP()) {
			c.Header("Retry-After", "1")
			response.Fail(c, apperr.New(apperr.CodeTooMany, "请求过于频繁"))
			return
		}
		c.Next()
	}
}
