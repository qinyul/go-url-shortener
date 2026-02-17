package store

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

// define a "No-Op" logger that does nothing
// this satisfies the redis.logging interface
type noopLogger struct{}

func (n *noopLogger) Printf(ctx context.Context, format string, v ...interface{}) {}

func setupTestCache(t *testing.T) (*Cache, *miniredis.Miniredis) {
	t.Helper() // marks this function as a helper so logs point to the caller

	s := miniredis.RunT(t)

	rdb := redis.NewClient(&redis.Options{
		Addr: s.Addr(),
	})

	return &Cache{client: rdb}, s
}

func TestCache_Incr(t *testing.T) {
	ctx := context.Background()
	key := "rate_limit:127.0.0.1"
	window := 60 * time.Second

	t.Run("first increment should return 1 and set TTL", func(t *testing.T) {
		cache, s := setupTestCache(t)
		defer cache.client.Close()

		got, err := cache.Incr(ctx, key, window)

		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}

		if got != 1 {
			t.Errorf("expected count 1, got %d", got)
		}

		if s.TTL(key) == 0 {
			t.Errorf("expected TTL to be set, got 0")
		}
	})

	t.Run("subsequent increment should increase count but NOT reset TTL", func(t *testing.T) {
		cache, s := setupTestCache(t)
		defer cache.client.Close()

		_, _ = cache.Incr(ctx, key, window)

		// fast forward time by 10 secondsz
		s.FastForward(10 * time.Second)

		got, err := cache.Incr(ctx, key, window)

		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}

		if got != 2 {
			t.Errorf("expected count 2, got %d", got)
		}

		// Check TTL logic (should be ~50, not reset to 60s)
		ttl := s.TTL(key)
		if ttl > 50*time.Second+time.Second {
			t.Errorf("expected TTL to decrease (approx 50s), got %v. Did the Lua script reset it?", ttl)
		}
	})

	t.Run("expiration resets counter", func(t *testing.T) {
		cache, s := setupTestCache(t)
		defer cache.client.Close()

		_, _ = cache.Incr(ctx, key, window)

		s.FastForward(61 * time.Second)

		got, err := cache.Incr(ctx, key, window)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if got != 1 {
			t.Errorf("expected counter reset to 1,got %d", got)
		}
	})

	t.Run("Increment failure return 0", func(t *testing.T) {
		// silence the logger
		redis.SetLogger(&noopLogger{})

		s := miniredis.RunT(t)

		cache := NewCache(s.Addr())

		// kill the server to simulate crash / network failure
		s.Close()
		ctx := context.Background()

		result, err := cache.Incr(ctx, "rl:test", time.Second)

		if err == nil {
			t.Fatal("expected error but got nil")
		}

		if result != 0 {
			t.Fatalf("expected result to be 0 on failure, got %d", result)
		}
	})
}
