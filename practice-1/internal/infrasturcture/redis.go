package infrasturcture

import (
	"context"
	"fmt"
	"github.com/redis/go-redis/v9"
	"log"
	"math/rand/v2"
	"ravsanalbertovic-sketch/cache-practice/practice-1/internal/basic"
	"time"
)

func NewRedisClient(ctx context.Context, whichCacheUse string) (*redis.Client, error) {
	conn := ""
	switch whichCacheUse {
	case basic.CacheAside:
		conn = "localhost:6380"
	case basic.ThunderingHerd:
		conn = "localhost:6379"
	}
	rdb := redis.NewClient(&redis.Options{
		Addr:                  conn,
		Password:              "",
		DB:                    0,
		MaxRetries:            3,
		DialTimeout:           5 * time.Second,
		ReadTimeout:           3 * time.Second,
		WriteTimeout:          4 * time.Second,
		ContextTimeoutEnabled: true,
		PoolSize:              10,
		PoolTimeout:           4 * time.Second,
		MinIdleConns:          5,
	})
	connectCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	backoff := 500 * time.Millisecond
	maxBackoff := 10 * time.Second
	for {
		if err := rdb.Ping(connectCtx).Err(); err == nil {
			return rdb, nil
		}
		jitter := time.Duration(rand.Int64N(int64(backoff / 2)))
		sleep := backoff + jitter
		log.Printf("retrying connect to redis in %v...", sleep)
		select {
		case <-connectCtx.Done():
			_ = rdb.Close()
			return nil, fmt.Errorf("redis connection failed: %w", connectCtx.Err())
		case <-time.After(sleep):
		}
		backoff *= 2
		if backoff > maxBackoff {
			backoff = maxBackoff
		}
	}
}
