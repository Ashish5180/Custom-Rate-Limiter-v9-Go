# ⚡ Custom Rate Limiter

A production-grade **rate limiter** implementation in Go with dual strategies: in-memory token bucket for single-instance deployments and Redis-backed distributed rate limiting for multi-instance systems.

> Built from scratch with **zero external dependencies** for the core algorithm. Pure Go with thread-safe synchronization and battle-tested patterns.

---

## 🎯 Features

✅ **Token Bucket Algorithm** - Smooth traffic control with predictable rate limiting  
✅ **Thread-Safe** - Uses `sync.Mutex` to prevent race conditions  
✅ **HTTP Middleware** - Drop-in middleware for net/http servers  
✅ **Distributed Rate Limiting** - Redis backend for multi-instance deployments  
✅ **Per-IP Tracking** - Automatically extracts and limits by client IP  
✅ **Configurable** - Easy to adjust capacity and refill rates  
✅ **429 Response** - Standard HTTP "Too Many Requests" status  

---

## 🏗️ Project Structure

```
.
├── main.go                      # Demo entry point with Redis integration
├── go.mod                       # Go module definition
├── go.sum                       # Dependency checksums
├── README.md                    # This file
├── limiter/
│   ├── token_bucket.go          # In-memory token bucket implementation
│   └── redis_limiter.go         # Redis-backed distributed limiter
├── middleware/
│   └── middleware.go            # HTTP middleware for both strategies
├── pkg/                         # Public packages for external use
└── .gitignore                   # Git ignore rules
```

---

## 📚 How It Works

### Token Bucket Algorithm (In-Memory)

The token bucket is a classic rate-limiting algorithm that maintains a fixed capacity of tokens:

1. **Tokens refill** at a constant rate (e.g., 10 tokens/second)
2. **Each request consumes** 1 token
3. **Request allowed** if tokens available, otherwise **rejected (429)**
4. **Capacity capped** at maximum to prevent token overflow

```
Time: 0s       Tokens: 20/20  ✓ Request allowed    (19 tokens left)
Time: 0.1s     Tokens: 21/20  (capped)  ✓ Allowed  (19 tokens left)
Time: 0.2s     Tokens: 20/20  ✓ Allowed           (18 tokens left)
...
Time: 2s       Tokens: 0/20   ✗ REJECTED (429)     🚫 Too Many Requests
Time: 2.1s     Tokens: 1/20   ✓ Allowed again      (0 tokens left)
```

**Perfect for:** Single-instance servers, microservices with low traffic.

### Redis Limiter (Distributed)

For multi-instance deployments, Redis coordinates rate limits across all instances:

1. **Central Redis key** per IP address (format: `rate_limit:{ip}`)
2. **Atomic increment** with `INCR` command
3. **Auto-expiry** via TTL (Time-To-Live)
4. **Shared state** across all server instances

```
Instance 1: Request from 192.168.1.1 → Redis INCR → count = 1 ✓
Instance 2: Request from 192.168.1.1 → Redis INCR → count = 2 ✓
Instance 3: Request from 192.168.1.1 → Redis INCR → count = 3 ✓
...
Instance N: Request from 192.168.1.1 → Redis INCR → count = 11 ✗ REJECTED
```

**Perfect for:** Distributed systems, load-balanced clusters, microservices.

---

## 🚀 Quick Start

### Prerequisites

- **Go 1.18+**
- **Redis 6.0+** (only for distributed mode)

### Installation

```bash
# Clone the repository
git clone https://github.com/ashishyaduvanshi/custom-rate-limiter.git
cd custom-rate-limiter

# Download dependencies
go mod download
```

### Basic Usage (Token Bucket)

```go
package main

import (
    "fmt"
    "net/http"
    
    "github.com/ashishyaduvanshi/custom-rate-limiter/limiter"
    "github.com/ashishyaduvanshi/custom-rate-limiter/middleware"
)

func main() {
    // Create a token bucket with 20 max tokens, refilling at 10 tokens/second
    tb := limiter.NewTokenBucket(20, 10)
    
    // Create a simple handler
    helloHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        fmt.Fprintln(w, "Hello, World! 🌍")
    })
    
    // Wrap with rate limiting middleware
    http.Handle("/", middleware.RateLimiter(tb)(helloHandler))
    
    fmt.Println("Server running on :8080")
    http.ListenAndServe(":8080", nil)
}
```

### Advanced Usage (Redis Distributed)

```go
package main

import (
    "fmt"
    "net/http"
    
    "github.com/ashishyaduvanshi/custom-rate-limiter/limiter"
    "github.com/ashishyaduvanshi/custom-rate-limiter/middleware"
    "github.com/redis/go-redis/v9"
)

func main() {
    // Initialize Redis client
    rdb := redis.NewClient(&redis.Options{
        Addr: "localhost:6379",
    })
    
    // Create a Redis limiter: 10 requests per second per IP
    rl := limiter.NewRedisLimiter(rdb, 10, 1)
    
    // Create a simple handler
    helloHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        fmt.Fprintln(w, "Hello from distributed limiter! 🚀")
    })
    
    // Wrap with Redis rate limiting middleware
    http.Handle("/", middleware.RateLimiterRedis(rl)(helloHandler))
    
    fmt.Println("Server running on :8080 (Redis-backed)")
    http.ListenAndServe(":8080", nil)
}
```

---

## 🧪 Testing

### Test Token Bucket Limiter (Local)

```bash
# Start the server with token bucket
go run main.go  # (modify main.go to use token bucket)

# In another terminal, make rapid requests
for i in {1..25}; do
  curl -s -o /dev/null -w "%{http_code}\n" http://localhost:8080
done

# Expected output: 200 for first 20, then 429 for the rest
```

### Test Redis Limiter (Distributed)

```bash
# Start Redis
redis-server

# Start the server with Redis limiter
go run main.go

# Make rapid requests
for i in {1..15}; do
  curl -s -o /dev/null -w "%{http_code}\n" http://localhost:8080
done

# Expected output: 200 for first 10, then 429 for the rest
```

---

## 📊 API Reference

### Token Bucket

```go
// Create a new token bucket
tb := limiter.NewTokenBucket(capacity, refillRate)
// capacity: maximum tokens allowed (e.g., 20)
// refillRate: tokens added per second (e.g., 10)

// Check if request is allowed
allowed := tb.Allow()  // bool
```

### Redis Limiter

```go
// Create a new Redis limiter
rl := limiter.NewRedisLimiter(client, limit, window)
// client: *redis.Client connected to your Redis instance
// limit: max requests allowed in the window (e.g., 10)
// window: time window in seconds (e.g., 1 for 1 second)

// Check if request is allowed
allowed := rl.Allow(ctx, ip)  // bool
```

### Middleware

```go
// Token Bucket Middleware
handler := middleware.RateLimiter(tb)(nextHandler)

// Redis Middleware
handler := middleware.RateLimiterRedis(rl)(nextHandler)
```

---

## 🛠️ Architecture Deep Dive

### Token Bucket Implementation

- **Thread-safe**: Uses `sync.Mutex` to prevent race conditions
- **Automatic refill**: Calculates elapsed time since last refill
- **Capacity capping**: Prevents token overflow
- **O(1) complexity**: Constant-time Allow() operations

**Trade-offs:**
- ✅ No external dependencies
- ✅ Minimal latency
- ❌ Not suitable for distributed systems
- ❌ Tokens lost on server restart

### Redis Limiter Implementation

- **Distributed**: Centralized state via Redis
- **Atomic operations**: Uses `INCR` for thread-safe counting
- **Auto-expiry**: TTL-based key expiration
- **Per-IP tracking**: Automatic IP extraction from HTTP requests

**Trade-offs:**
- ✅ Works across multiple instances
- ✅ Persistent state
- ✅ Easy scaling
- ❌ Requires Redis dependency
- ❌ Slightly higher latency

---

## 🎓 Learning Highlights

This project demonstrates:

- 🔐 **Concurrency Primitives**: sync.Mutex usage in Go
- ⏱️ **Time-based Calculations**: Elapsed time tracking and refill logic
- 🏗️ **Design Patterns**: Middleware pattern, factory pattern
- 📡 **Distributed Systems**: Redis integration for shared state
- 🧪 **Clean Code**: Well-structured packages and clear interfaces
- 🚀 **Performance**: O(1) operations, minimal allocations

---

## 📦 Dependencies

**Core:**
- Go 1.18+

**Optional (Redis mode):**
- `github.com/redis/go-redis/v9` - Redis Go client

Install with:
```bash
go get github.com/redis/go-redis/v9
```

---

## 🤝 Contributing

Contributions welcome! Feel free to:

- Report bugs and issues
- Suggest improvements
- Submit pull requests
- Share your use cases

---

## 📄 License

This project is open source and available under the MIT License.

---

## 🎬 What's Next?

- [ ] Add persistence layer (database storage)
- [ ] Implement sliding window algorithm
- [ ] Add metrics and observability
- [ ] Create CLI tool for testing
- [ ] Add comprehensive benchmarks
- [ ] Implement rate limit headers (RateLimit-Limit, RateLimit-Remaining)

---

## 📞 Connect

- GitHub: [@ashishyaduvanshi](https://github.com/ashishyaduvanshi)
- Built for learning and production use

**#golang #backenddevelopment #ratelimiter #distributedsystems #buildinpublic**
