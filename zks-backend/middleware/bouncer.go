package middleware

import (
	"fmt"
	"net/http"

	"golang.org/x/time/rate"
)

// Bouncer rules: 3 requests per second, burst of 5
var limiter = rate.NewLimiter(3, 5)

// Changed from http.HandlerFunc to http.Handler
func RateLimit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !limiter.Allow() {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusTooManyRequests)
			fmt.Fprintf(w, `{"error": "🛑 SLOW DOWN! Rate limit exceeded."}`)
			fmt.Println("🛑 Bouncer blocked a request!")
			return
		}

		// Pass the request to the next handler using ServeHTTP
		next.ServeHTTP(w, r)
	})
}
