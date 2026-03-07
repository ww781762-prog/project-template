package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type rateCounter struct {
	count      int
	windowFrom time.Time
}

func SimpleRateLimit(maxRequests int, window time.Duration) gin.HandlerFunc {
	var (
		mu       sync.Mutex
		counters = make(map[string]rateCounter)
	)

	return func(c *gin.Context) {
		key := c.ClientIP() + ":" + c.FullPath()
		now := time.Now().UTC()

		mu.Lock()
		counter, exists := counters[key]
		if !exists || now.Sub(counter.windowFrom) >= window {
			counter = rateCounter{
				count:      0,
				windowFrom: now,
			}
		}

		counter.count++
		counters[key] = counter
		allowed := counter.count <= maxRequests
		mu.Unlock()

		if !allowed {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"code":    429,
				"message": "请求过于频繁，请稍后重试",
			})
			return
		}

		c.Next()
	}
}
