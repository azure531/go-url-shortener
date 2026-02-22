package main

import (
	"context"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"math/big"
	"net/http"
	"time"
)

// Global variables for our "Industry-Grade" setup
const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

var (
	ctx = context.Background()
	rdb *redis.Client
)

// init runs before main. It sets up our connection to the Redis container.
func init() {
	rdb = redis.NewClient(&redis.Options{
		Addr: "localhost:6379", // Matches your Docker port
	})
}

// Base62Encode converts a unique ID into a short string
func Base62Encode(number uint64) string {
	length := len(alphabet)
	var res []byte
	n := new(big.Int).SetUint64(number)
	base := big.NewInt(int64(length))
	zero := big.NewInt(0)
	mod := new(big.Int)

	if number == 0 {
		return string(alphabet[0])
	}
	for n.Cmp(zero) != 0 {
		n.DivMod(n, base, mod)
		res = append(res, alphabet[mod.Int64()])
	}
	for i, j := 0, len(res)-1; i < j; i, j = i+1, j-1 {
		res[i], res[j] = res[j], res[i]
	}
	return string(res)
}

// RateLimiter Middleware: This protects your API from being spammed
func RateLimiter() gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		key := "rate_limit:" + ip

		// Atomic increment in Redis
		count, err := rdb.Incr(ctx, key).Result()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Rate limit service error"})
			c.Abort()
			return
		}

		// Set expiration of 1 minute on the first request
		if count == 1 {
			rdb.Expire(ctx, key, 60*time.Second)
		}

		// LIMIT: 5 requests per minute. If exceeded, stop the request here.
		if count > 5 {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "Slow down! You are limited to 5 requests per minute.",
			})
			c.Abort()
			return
		}

		c.Next() // Allow the request to proceed to the handlers below
	}
}

func main() {
	// Standard Gin Engine
	r := gin.Default()

	// Apply our custom Rate Limiter to all routes
	r.Use(RateLimiter())

	// 1. POST: Shorten a long URL
	r.POST("/shorten", func(c *gin.Context) {
		var input struct {
			LongURL string `json:"long_url" binding:"required"`
		}

		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "JSON body required: {long_url: '...'}"})
			return
		}

		// Get a thread-safe unique ID from Redis
		id, err := rdb.Incr(ctx, "url_counter").Result()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate unique ID"})
			return
		}

		shortCode := Base62Encode(uint64(id))

		// Save the mapping in Redis
		err = rdb.Set(ctx, shortCode, input.LongURL, 0).Err()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save to database"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"short_url": "http://localhost:8080/" + shortCode,
			"id":        id,
		})
	})

	// 2. GET: Redirect to the original URL
	r.GET("/:shortCode", func(c *gin.Context) {
		shortCode := c.Param("shortCode")

		// Look up the original URL in Redis
		longURL, err := rdb.Get(ctx, shortCode).Result()
		if err == redis.Nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "That short link doesn't exist"})
			return
		} else if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
			return
		}

		// Redirect the user
		c.Redirect(http.StatusMovedPermanently, longURL)
	})

	// Start the server
	r.Run(":8080")
}