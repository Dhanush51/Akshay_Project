package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type rateBucket struct {
	count     int
	resetTime time.Time
}

var (
	rateBuckets = map[string]rateBucket{}
	rateMu      sync.Mutex
)

func RateLimit(maxRequestsPerMinute int) gin.HandlerFunc {
	if maxRequestsPerMinute <= 0 {
		maxRequestsPerMinute = 20
	}

	return func(c *gin.Context) {
		key := c.ClientIP() + ":" + c.FullPath()
		now := time.Now()

		rateMu.Lock()
		bucket := rateBuckets[key]
		if now.After(bucket.resetTime) {
			bucket = rateBucket{resetTime: now.Add(time.Minute)}
		}
		bucket.count++
		rateBuckets[key] = bucket
		rateMu.Unlock()

		if bucket.count > maxRequestsPerMinute {
			c.JSON(http.StatusTooManyRequests, gin.H{"error": "Too many attempts. Please wait a minute and try again."})
			c.Abort()
			return
		}

		c.Next()
	}
}
