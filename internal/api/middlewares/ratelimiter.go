package middlewares

import (
	"fmt"
	"net/http"
	"sync"
	"time"
)






type RateLimiter struct {
	mu sync.Mutex
	visitors map[string]int
	limit int
	resetTime time.Duration
}


func NewRateLimiter(limit int,resetTime time.Duration) *RateLimiter{
	return &RateLimiter{
		visitors: make(map[string]int),
		limit: limit,
		resetTime: resetTime,
	}
}

func (rl *RateLimiter) ResetVistitorCount() {
	time.Sleep(rl.resetTime)

	rl.mu.Lock()

	rl.visitors = make(map[string]int)
	rl.mu.Unlock()

}

func (rl *RateLimiter)Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("start of ratelimit")
		rl.mu.Lock()
		defer rl.mu.Unlock()

		visitorIP := r.RemoteAddr
		rl.visitors[visitorIP]++
		fmt.Printf("Visitor count from %s is %d\n", visitorIP, rl.visitors[visitorIP])

		if rl.visitors[visitorIP] > rl.limit {
			http.Error(w, "Too many requests", http.StatusTooManyRequests)
			return
		}

		next.ServeHTTP(w,r)
		fmt.Println("end of ratelimit")

	})
}