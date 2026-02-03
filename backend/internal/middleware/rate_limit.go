package middleware

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

// RateLimiter provides rate limiting functionality
type RateLimiter struct {
	client *redis.Client
}

// NewRateLimiter creates a new rate limiter
func NewRateLimiter(redisClient *redis.Client) *RateLimiter {
	return &RateLimiter{client: redisClient}
}

// RateLimit returns a rate limiting middleware
// limit: maximum number of requests
// window: time window (e.g., time.Minute)
func (rl *RateLimiter) RateLimit(limit int, window time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get client IP
		clientIP := c.ClientIP()
		key := fmt.Sprintf("rate_limit:%s", clientIP)

		ctx := context.Background()

		// Increment counter
		count, err := rl.client.Incr(ctx, key).Result()
		if err != nil {
			// If Redis is unavailable, allow request (fail open)
			c.Next()
			return
		}

		// Set expiration on first request
		if count == 1 {
			rl.client.Expire(ctx, key, window)
		}

		// Check if limit exceeded
		if count > int64(limit) {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "rate limit exceeded",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}
