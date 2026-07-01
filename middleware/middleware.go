package middleware

import (
	"net"
	"net/http"

	"github.com/ashishyaduvanshi/custom-rate-limiter/limiter"
)

//  1. Receive the HTTP request
// 2. Call tb.Allow()
// 3. YES → call next handler
//    NO  → write 429 response, stop

// func RateLimiter(tb *limiter.TokenBucket) func(http.Handler) http.Handler {

func RateLimiter(tb *limiter.TokenBucket) func(http.Handler) http.Handler {

	// Return a middleware function that wraps the next handler
	return func(next http.Handler) http.Handler {

		// Return an http.HandlerFunc that checks the token bucket before proceeding
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			// Check if the request is allowed by the token bucket
			if tb.Allow() {
				next.ServeHTTP(w, r) // proceed to next handler
			} else {
				http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
			}
		})
	}
}

// func RateLimiterRedis(rl *limiter.RedisLimiter) func(http.Handler) http.Handler {

func RateLimiterRedis(rl *limiter.RedisLimiter) func(http.Handler) http.Handler {

	// Return a middleware function that wraps the next handler
	return func(next http.Handler) http.Handler {

		// Return an http.HandlerFunc that checks the Redis limiter before proceeding
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			// Get the client's IP address
			ip, _, _ := net.SplitHostPort(r.RemoteAddr)

			// Check if the request is allowed by the Redis limiter
			if rl.Allow(r.Context(), ip) {
				next.ServeHTTP(w, r) // proceed to next handler
			} else {
				http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
			}
		})
	}
}
