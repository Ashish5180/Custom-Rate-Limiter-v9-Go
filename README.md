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
✅ **Fail Open** - Graceful degradation when Redis is unavailable  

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
Instance 1: Request from 192.168.1.1 → Redis INCR → count = 1  ✓
Instance 2: Request from 192.168.1.1 → Redis INCR → count = 2  ✓
Instance 3: Request from 192.168.1.1 → Redis INCR → count = 3  ✓
...
Instance N: Request from 192.168.1.1 → Redis INCR → count = 11 ✗ REJECTED
```

**Perfect for:** Distributed systems, load-balanced clusters, microservices.

---

## ⚠️ Production Gotcha — The TTL Bug

During development, a critical bug was discovered that silently turns a rate limiter into a **permanent ban system**.

### The Broken Implementation

```
GET user:ip        → check current count
if count < limit   → INCR
if count == 0      → EXPIRE (set TTL)
```

This looks correct. It is not.

**What actually happens:**

```
→ 1 second window expires → Redis deletes the key
→ New request arrives
→ INCR runs on a non-existent key
→ Redis creates a FRESH key starting at 1
→ BUT with no TTL attached ❌

redis-cli TTL user:ip → -1   (no expiry = lives forever)
```

The counter grows forever. The user is permanently blocked after their first window expires.

### The Fix — Atomic INCR First

```
INCR user:ip           → atomic increment (always first)
if count == 1          → EXPIRE user:ip 1 (set TTL only on first request)
if count > limit       → return 429
```

`INCR` in Redis is atomic. There is no race condition. TTL is always set on the very first request of every new window — guaranteed.

```go
count, err := rl.client.Incr(ctx, key).Result()
if count == 1 {
    rl.client.Expire(ctx, key, time.Duration(rl.window)*time.Second)
}
if count > rl.limit {
    return false // 429
}
return true // 200
```

**Key insight:** The order of operations matters as much as the operations themselves.

---

## 📊 Benchmarks

Load tested with [k6](https://k6.io/) — 50 virtual users over 10 seconds.

### Redis ON (Rate Limiting Active)

```
Total Requests:   4,950
Throughput:       490 req/sec
Avg Latency:      1.11ms
p95 Latency:      2.45ms
Blocked (429):    97.97%
```

### Redis DOWN (Fail Open)

```
Total Requests:   2,556
Throughput:       250 req/sec
Avg Latency:      97ms
Blocked:          0.00% ← all requests allowed
```

**Fail open means your API never goes down just because Redis did.**

The single line that makes this work:

```go
if err != nil {
    return true // Redis down? Let the request through
}
```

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
    tb := limiter.NewTokenBucket(20, 10)

    helloHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        fmt.Fprintln(w, "Hello, World!")
    })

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
    rdb := redis.NewClient(&redis.Options{
        Addr: "localhost:6379",
    })

    rl := limiter.NewRedisLimiter(rdb, 10, 1)

    helloHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        fmt.Fprintln(w, "Hello from distributed limiter!")
    })

    http.Handle("/", middleware.RateLimiterRedis(rl)(helloHandler))

    fmt.Println("Server running on :8080 (Redis-backed)")
    http.ListenAndServe(":8080", nil)
}
```

---

## 🧪 Testing

### Test Token Bucket Limiter

```bash
go run main.go

# In another terminal
for i in {1..25}; do
  curl -s -o /dev/null -w "%{http_code}\n" http://localhost:8080
done
# Expected: 200 × 20, then 429 × 5
```

### Test Redis Limiter

```bash
redis-server
go run main.go

for i in {1..15}; do
  curl -s -o /dev/null -w "%{http_code}\n" http://localhost:8080
done
# Expected: 200 × 10, then 429 × 5
```

### Test Refill Behavior

```bash
# Exhaust bucket
for i in {1..10}; do curl -s -o /dev/null -w "%{http_code}\n" http://localhost:8080; done

# Wait for window reset
sleep 1

# Should work again
for i in {1..5}; do curl -s -o /dev/null -w "%{http_code}\n" http://localhost:8080; done
# Expected: 200 × 5
```

### Load Test with k6

```bash
brew install k6
k6 run load_test.js
```

---

## 📊 API Reference

### Token Bucket

```go
tb := limiter.NewTokenBucket(capacity, refillRate)
allowed := tb.Allow() // bool
```

### Redis Limiter

```go
rl := limiter.NewRedisLimiter(client, limit, window)
allowed := rl.Allow(ctx, ip) // bool
```

### Middleware

```go
handler := middleware.RateLimiter(tb)(nextHandler)
handler := middleware.RateLimiterRedis(rl)(nextHandler)
```

---

## 🛠️ Architecture Deep Dive

### Token Bucket

- **Thread-safe**: `sync.Mutex` prevents race conditions
- **Automatic refill**: Calculates elapsed time since last refill
- **Capacity capping**: Prevents token overflow
- **O(1) complexity**: Constant-time `Allow()` operations

**Trade-offs:**

| | |
|---|---|
| ✅ No external dependencies | ❌ Not suitable for distributed systems |
| ✅ Minimal latency (sub-ms) | ❌ State lost on server restart |

### Redis Limiter

- **Distributed**: Centralized state via Redis
- **Atomic operations**: `INCR` is race-condition-proof
- **Auto-expiry**: TTL-based window reset
- **Fail open**: Graceful degradation when Redis is unavailable

**Trade-offs:**

| | |
|---|---|
| ✅ Works across multiple instances | ❌ Requires Redis dependency |
| ✅ Persistent state | ❌ Slightly higher latency |
| ✅ Horizontally scalable | ❌ Network round-trip per request |

---

## 🎓 Key Learnings

- 🔐 **Concurrency Primitives**: `sync.Mutex` usage in Go
- ⏱️ **Time-based Calculations**: Elapsed time tracking and refill logic
- 🏗️ **Design Patterns**: Middleware pattern, factory pattern
- 📡 **Distributed Systems**: Redis integration for shared state
- 🐛 **Production Bugs**: TTL race condition discovery and fix
- 🛡️ **Resilience**: Fail open design for graceful degradation
- 🚀 **Performance**: O(1) operations, 490 req/sec, 1.11ms latency

---

## 📦 Dependencies

**Core:** Go 1.18+ (zero dependencies for Token Bucket)

**Redis mode:**
```bash
go get github.com/redis/go-redis/v9
```

---

## 🎬 What's Next?

- [ ] Sliding window algorithm
- [ ] Rate limit response headers (`RateLimit-Limit`, `RateLimit-Remaining`)
- [ ] Prometheus metrics endpoint
- [ ] CLI tool for load testing
- [ ] Per-route rate limiting
- [ ] Token Bucket with Redis persistence

---

## 📄 License

MIT License — open source and free to use.

---

## 📞 Connect

- GitHub: [@ashishyaduvanshi](https://github.com/ashishyaduvanshi)

**#golang #backenddevelopment #ratelimiter #distributedsystems #buildinpublic**