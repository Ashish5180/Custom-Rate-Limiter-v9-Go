package main

import (
	"fmt"
	"net/http"

	"github.com/ashishyaduvanshi/custom-rate-limiter/limiter"
	"github.com/ashishyaduvanshi/custom-rate-limiter/middleware"
	"github.com/redis/go-redis/v9"
)

func main() {
	// Redis client banao
	rdb := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})

	// Redis limiter banao — 10 requests per second per IP
	rl := limiter.NewRedisLimiter(rdb, 10, 1)

	// Handler banao pehle
	helloHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Hello, World!")
	})

	// Middleware wrap karo
	http.Handle("/", middleware.RateLimiterRedis(rl)(helloHandler))

	// Server start karo
	fmt.Println("Server running on :8080")
	http.ListenAndServe(":8080", nil)
}
