package middleware

import (
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type visitorBucket struct {
	count   int
	resetAt time.Time
}

func RateLimitByIP(limit int, window time.Duration) gin.HandlerFunc {
	var (
		mu       sync.Mutex
		visitors = make(map[string]*visitorBucket)
	)

	go func() {
		ticker := time.NewTicker(window)
		defer ticker.Stop()
		for range ticker.C {
			now := time.Now()
			mu.Lock()
			for ip, v := range visitors {
				if now.After(v.resetAt) {
					delete(visitors, ip)
				}
			}
			mu.Unlock()
		}
	}()

	return func(c *gin.Context) {
		ip := c.ClientIP()
		now := time.Now()

		mu.Lock()
		v, exists := visitors[ip]
		if !exists || now.After(v.resetAt) {
			visitors[ip] = &visitorBucket{
				count:   1,
				resetAt: now.Add(window),
			}
			mu.Unlock()
			c.Next()
			return
		}

		if v.count >= limit {
			retryAfter := int(time.Until(v.resetAt).Seconds())
			if retryAfter < 1 {
				retryAfter = 1
			}
			mu.Unlock()
			c.Header("Retry-After", strconv.Itoa(retryAfter))
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"message": "terlalu banyak percobaan, silakan coba lagi beberapa saat lagi",
				"code":    http.StatusTooManyRequests,
			})
			return
		}

		v.count++
		mu.Unlock()
		c.Next()
	}
}