package redis

import (
	"context"
	"fmt"
	"net"
	"time"

	"github.com/go-redis/redis/v8"
)

const defaultTimeout = 5 * time.Second

// RedisClient handles interactions with Redis
type RedisClient struct {
	client *redis.Client
}

// NewRedisClient creates a new RedisClient instance
func NewRedisClient(host, port, password string, db int) (*RedisClient, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     net.JoinHostPort(host, port),
		Password: password,
		DB:       db,
	})

	ctx, cancel := context.WithTimeout(context.Background(), defaultTimeout)
	defer cancel()

	_, err := client.Ping(ctx).Result()
	if err != nil {
		return nil, fmt.Errorf("error connecting to Redis: %v", err)
	}

	return &RedisClient{client: client}, nil
}

// hitScript increments a counter and resets it in one atomic step once it
// reaches the threshold. It returns the count before the reset.
var hitScript = redis.NewScript(`
local n = redis.call('INCR', KEYS[1])
if n >= tonumber(ARGV[1]) then redis.call('SET', KEYS[1], 0) end
return n`)

// Hit counts one press of key. triggered is true when this press reached
// threshold, in which case the stored count is already back at 0.
func (r *RedisClient) Hit(ctx context.Context, key string, threshold int) (count int, triggered bool, err error) {
	ctx, cancel := context.WithTimeout(ctx, defaultTimeout)
	defer cancel()
	count, err = hitScript.Run(ctx, r.client, []string{key}, threshold).Int()
	if err != nil {
		return 0, false, err
	}
	return count, count >= threshold, nil
}

// Close closes the Redis client connection
func (r *RedisClient) Close() error {
	return r.client.Close()
}
