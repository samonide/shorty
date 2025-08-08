package internal

import (
	"net"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type bucket struct {
	Tokens     int
	LastRefill time.Time
}

type Limiter struct {
	mu       sync.Mutex
	buckets  map[string]*bucket
	capacity int
	refill   int
	interval time.Duration
}

func NewLimiter(capacity, refill int, interval time.Duration) *Limiter {
	return &Limiter{buckets: make(map[string]*bucket), capacity: capacity, refill: refill, interval: interval}
}

func clientKey(ip string) string {
	parsed := net.ParseIP(ip)
	if parsed == nil {
		return ip
	}
	if v4 := parsed.To4(); v4 != nil {
		return v4.String()
	}
	return parsed.String()
}

func (l *Limiter) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := clientKey(c.ClientIP())
		l.mu.Lock()
		b, ok := l.buckets[ip]
		if !ok {
			b = &bucket{Tokens: l.capacity, LastRefill: time.Now()}
			l.buckets[ip] = b
		}
		// refill
		elapsed := time.Since(b.LastRefill)
		if elapsed >= l.interval {
			refills := int(elapsed / l.interval)
			add := refills * l.refill
			b.Tokens += add
			if b.Tokens > l.capacity {
				b.Tokens = l.capacity
			}
			b.LastRefill = b.LastRefill.Add(time.Duration(refills) * l.interval)
		}
		if b.Tokens <= 0 {
			l.mu.Unlock()
			c.Header("Retry-After", l.interval.String())
			c.JSON(429, gin.H{"error": "rate limit"})
			c.Abort()
			return
		}
		b.Tokens--
		remaining := b.Tokens
		l.mu.Unlock()
		c.Header("X-RateLimit-Remaining", strconv.Itoa(remaining))
		c.Next()
	}
}
