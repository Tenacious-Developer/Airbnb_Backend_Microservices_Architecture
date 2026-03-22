package middlewares

import (
	"net/http"
	"time"

	"golang.org/x/time/rate"
)

// limiter sets a global token-bucket rate limit.
// Currently configured for 5 requests per minute maximum.
var limiter = rate.NewLimiter(rate.Every(1*time.Minute), 5) // 5 requests per minute

// RateLimitMiddleware intercepts incoming requests and rapidly drops them
// with a 429 status code if the system IP goes over the allowed threshold.
func RateLimitMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !limiter.Allow() {
			http.Error(w, "Too many requests", http.StatusTooManyRequests)
			return
		}
		next.ServeHTTP(w, r)
	})
}
