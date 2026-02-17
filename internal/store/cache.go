package store

import (
	"context"
	"time"

	redisClient "github.com/redis/go-redis/v9"
)

type Cache struct {
	client *redisClient.Client
}

// Lua script to guarantee atomicity:
// 1. Increment the key
// 2. If the new value is 1 (meaning it was just created), set the TTL
// 3. return the new value
var incrScript = redisClient.NewScript(`
	local current = redis.call("INCR", KEYS[1])
	if current == 1 then
		redis.call("EXPIRE", KEYS[1], ARGV[1])
	end
	return current
`)

func NewCache(redisAddr string) *Cache {
	return &Cache{
		client: redisClient.NewClient(&redisClient.Options{
			Addr: redisAddr,
		}),
	}
}

func (c *Cache) Get(ctx context.Context, code string) (string, error) {
	return c.client.Get(ctx, code).Result()
}

// Incr atomically increments a key and sets an expiration if its new.
// this satisfies the middelware.RateLimiterStore interface
func (c *Cache) Incr(ctx context.Context, key string, window time.Duration) (int64, error) {

	result, err := incrScript.Run(ctx, c.client, []string{key}, int(window.Seconds())).Int64()

	return result, err
}

func (c *Cache) Set(ctx context.Context, code string, url string) error {
	// Cache for 7 days, but it will stay longer if we reset it on every 'Get'
	return c.client.Set(ctx, code, url, 7*24*time.Hour).Err()
}
