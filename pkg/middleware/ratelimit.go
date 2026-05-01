package middleware

import (
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"

	"github.com/liqcui/cogninexus/pkg/errors"
)

// RateLimiter holds rate limiters for different clients
type RateLimiter struct {
	limiters map[string]*rate.Limiter
	mu       sync.RWMutex
	rps      rate.Limit
	burst    int
}

// NewRateLimiter creates a new rate limiter
func NewRateLimiter(rps int, burst int) *RateLimiter {
	return &RateLimiter{
		limiters: make(map[string]*rate.Limiter),
		rps:      rate.Limit(rps),
		burst:    burst,
	}
}

// getLimiter gets or creates a rate limiter for a client
func (rl *RateLimiter) getLimiter(key string) *rate.Limiter {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	limiter, exists := rl.limiters[key]
	if !exists {
		limiter = rate.NewLimiter(rl.rps, rl.burst)
		rl.limiters[key] = limiter
	}

	return limiter
}

// cleanup removes old limiters periodically
func (rl *RateLimiter) cleanup() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		rl.mu.Lock()
		// Simple cleanup: clear all limiters
		// In production, you might want a more sophisticated approach
		rl.limiters = make(map[string]*rate.Limiter)
		rl.mu.Unlock()
	}
}

// RateLimitMiddleware creates a rate limiting middleware
func RateLimitMiddleware(rps, burst int) gin.HandlerFunc {
	limiter := NewRateLimiter(rps, burst)
	go limiter.cleanup()

	return func(c *gin.Context) {
		// Use client IP as the key
		key := c.ClientIP()

		// Get or create limiter for this client
		l := limiter.getLimiter(key)

		// Check if request is allowed
		if !l.Allow() {
			err := errors.New(errors.ErrCodeRateLimitExceeded, "rate limit exceeded")
			c.JSON(err.HTTPStatus, gin.H{
				"error": gin.H{
					"code":    err.Code,
					"message": err.Message,
				},
			})
			c.Abort()
			return
		}

		c.Next()
	}
}
