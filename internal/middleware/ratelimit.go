package middleware

import (
	"context"
	"log"
	"net"
	"net/http"
	"strconv"
	"time"
)

type Ratelimiter interface {
	Allow(
		ctx context.Context,
		key string,
		limit int64,
		window time.Duration,
	) (bool, error)
}

func RateLimit(
	limiter Ratelimiter,
	prefix string,
	limit int64,
	window time.Duration,
) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip, _, err := net.SplitHostPort(r.RemoteAddr)
			if err != nil {
				log.Printf("invalid remote address: %v", err)
				http.Error(w, "invalid client address", http.StatusBadRequest)
				return
			}
			key := "ratelimit:" + prefix + ":" + ip
			allowed, err := limiter.Allow(
				r.Context(),
				key,
				limit,
				window,
			)
			if err != nil {
				log.Printf("rate limiter error: %v", err)
				http.Error(w, "service temporarily unavailable", http.StatusServiceUnavailable)
				return
			}
			if !allowed {
				w.Header().Set(
					"Retry-After",
					strconv.FormatInt(int64(window.Seconds()), 10),
				)
				http.Error(w, "Too many request", http.StatusTooManyRequests)
				return
			}
			next.ServeHTTP(w, r)
		})
	}

}
