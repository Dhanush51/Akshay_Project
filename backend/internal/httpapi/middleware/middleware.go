// Package middleware contains cross-cutting HTTP concerns: authentication,
// authorization, rate limiting, security headers, body limits, and CORS.
package middleware

import (
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/akshay/obe-backend/internal/domain"
	"github.com/akshay/obe-backend/internal/security"
	"github.com/gin-gonic/gin"
)

const (
	ctxUserID = "user_id"
	ctxEmail  = "email"
	ctxRole   = "role"
)

// Auth validates the bearer token and stores identity in the context.
func Auth(tokens *security.TokenManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" || strings.TrimSpace(parts[1]) == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Authorization header must be 'Bearer {token}'"})
			return
		}
		claims, err := tokens.Validate(parts[1])
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token"})
			return
		}
		c.Set(ctxUserID, claims.UserID)
		c.Set(ctxEmail, claims.Email)
		c.Set(ctxRole, claims.Role)
		c.Next()
	}
}

// RequireRoles allows only the listed roles.
func RequireRoles(roles ...string) gin.HandlerFunc {
	allowed := make(map[string]bool, len(roles))
	for _, r := range roles {
		allowed[r] = true
	}
	return func(c *gin.Context) {
		role, _ := c.Get(ctxRole)
		if r, _ := role.(string); !allowed[r] {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "Insufficient privileges"})
			return
		}
		c.Next()
	}
}

// CurrentUser reconstructs the authenticated user from the context.
func CurrentUser(c *gin.Context) (domain.User, bool) {
	id, ok1 := c.Get(ctxUserID)
	role, ok2 := c.Get(ctxRole)
	email, _ := c.Get(ctxEmail)
	uid, ok3 := id.(uint)
	r, ok4 := role.(string)
	if !ok1 || !ok2 || !ok3 || !ok4 || uid == 0 {
		return domain.User{}, false
	}
	em, _ := email.(string)
	return domain.User{ID: uid, Role: r, Email: em}, true
}

// SecurityHeaders sets conservative response headers.
func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("Referrer-Policy", "no-referrer")
		c.Header("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		if c.Request.TLS != nil {
			c.Header("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		c.Next()
	}
}

// RequestSizeLimit caps the request body size.
func RequestSizeLimit(max int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, max)
		c.Next()
	}
}

// CORS enforces an explicit origin allowlist. In development (no allowlist set)
// it reflects localhost origins only.
func CORS(allowed []string, release bool) gin.HandlerFunc {
	allowSet := make(map[string]bool, len(allowed))
	for _, o := range allowed {
		allowSet[o] = true
	}
	return func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")
		allowOrigin := ""
		switch {
		case origin == "":
		case len(allowSet) > 0 && allowSet[origin]:
			allowOrigin = origin
		case len(allowSet) == 0 && !release && (strings.HasPrefix(origin, "http://localhost:") || strings.HasPrefix(origin, "http://127.0.0.1:")):
			allowOrigin = origin
		}
		if allowOrigin != "" {
			h := c.Writer.Header()
			h.Set("Access-Control-Allow-Origin", allowOrigin)
			h.Set("Vary", "Origin")
			h.Set("Access-Control-Allow-Credentials", "true")
			h.Set("Access-Control-Allow-Headers", "Content-Type, Authorization, Accept, Origin, X-Requested-With")
			h.Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		}
		if c.Request.Method == http.MethodOptions {
			if allowOrigin == "" {
				c.AbortWithStatus(http.StatusForbidden)
				return
			}
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

// ---- Rate limiter (fixed window) with periodic eviction to bound memory ----

type bucket struct {
	count int
	reset time.Time
}

type rateLimiter struct {
	mu      sync.Mutex
	buckets map[string]*bucket
	max     int
}

// RateLimit returns middleware permitting maxPerMin requests per IP+route.
// A background sweeper evicts expired buckets so memory cannot grow unbounded.
func RateLimit(maxPerMin int) gin.HandlerFunc {
	if maxPerMin <= 0 {
		maxPerMin = 20
	}
	rl := &rateLimiter{buckets: map[string]*bucket{}, max: maxPerMin}
	go rl.sweep()
	return func(c *gin.Context) {
		key := c.ClientIP() + ":" + c.FullPath()
		now := time.Now()
		rl.mu.Lock()
		b, ok := rl.buckets[key]
		if !ok || now.After(b.reset) {
			b = &bucket{reset: now.Add(time.Minute)}
			rl.buckets[key] = b
		}
		b.count++
		over := b.count > rl.max
		rl.mu.Unlock()
		if over {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": "Too many attempts. Please wait a minute and try again."})
			return
		}
		c.Next()
	}
}

func (rl *rateLimiter) sweep() {
	ticker := time.NewTicker(2 * time.Minute)
	defer ticker.Stop()
	for range ticker.C {
		now := time.Now()
		rl.mu.Lock()
		for k, b := range rl.buckets {
			if now.After(b.reset) {
				delete(rl.buckets, k)
			}
		}
		rl.mu.Unlock()
	}
}
