package middleware

import (
	"fmt"
	"net/http"
	"strconv"
	"time"
	"github.com/gin-gonic/gin"
	"url-shortener/config"
	"context"
)

func RateLimitMiddleware(requestsPerMinute int) gin.HandlerFunc {
	return func(c *gin.Context){
		clientIP := c.ClientIP()

		redisKey := fmt.Sprintf("rate_limit:%s", clientIP)

		ctx := context.Background()

		currentRequests, err := config.RedisClient.Get(ctx, redisKey).Result()
        if err != nil {
			currentRequests = "0"
		}

		requestCount, _ := strconv.Atoi(currentRequests)

		if requestCount >= requestsPerMinute {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error":   "Rate limit exceeded. Try again later.",
				"limit":   requestsPerMinute,
				"window":  "1 minute",
			})
			c.Abort()
			return 
		}

		requestCount++

		config.RedisClient.Set(ctx, redisKey, requestCount, 60*time.Second)

		c.Header("X-RateLimit-Limit", strconv.Itoa(requestsPerMinute))
		c.Header("X-RateLimit-Remaining", strconv.Itoa(requestsPerMinute-requestCount))

		c.Next()
	}
}