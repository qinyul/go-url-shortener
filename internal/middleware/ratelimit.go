package middleware

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"time"
)

// RateLimiterStore defines the behavior we need for rate limiting
// This allows us to swap redis for Memcached, or a Mock for testing.
type RateLimiterStore interface {
	Incr(ctx context.Context, key string, window time.Duration) (int64, error)
}

type RateLimitConfig struct {
	Store  RateLimiterStore
	Limit  int
	Window time.Duration
}

func validateConfig(cfg RateLimitConfig) {
	if cfg.Store == nil {
		panic("RateLimiter: Store is required")
	}
	if cfg.Limit <= 0 {
		panic("RateLimiter: Limit must be > 0")
	}
	if cfg.Window <= 0 {
		panic("RateLimiter: Window must be > 0")
	}

}

func NewRateLimiter(cfg RateLimitConfig) Middleware {
	validateConfig(cfg)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()

			// ip extraction
			ip, _, err := net.SplitHostPort(r.RemoteAddr)

			if err != nil {
				slog.Warn("invalid remote addr", "addr", r.RemoteAddr, "err", err)
				next.ServeHTTP(w, r)
				return
			}

			key := "rl:" + ip

			// store key and count
			count, err := cfg.Store.Incr(ctx, key, cfg.Window)

			if err != nil {
				slog.Error("rate limit error", "err", err)
				next.ServeHTTP(w, r)
				return
			}

			if count > int64(cfg.Limit) {
				w.Header().Set("Retry-After", strconv.Itoa(int(cfg.Window.Seconds())))
				http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
