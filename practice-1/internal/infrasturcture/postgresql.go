package infrasturcture

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"log"
	"math/rand/v2"
	"ravsanalbertovic-sketch/cache-practice/practice-1/internal/basic"
	"time"
)

func NewPostgresClient(ctx context.Context, whichCacheUse string) (*pgxpool.Pool, error) {
	port := ""
	switch whichCacheUse {
	case basic.CacheAside:
		port = "port=5433"
	case basic.ThunderingHerd:
		port = "port=5432"
	}
	pool, err := pgxpool.New(ctx, "host=localhost "+port+" user=postgres password=secret dbname=mydb sslmode=disable pool_max_conns=10 pool_min_conns=1 pool_max_conn_idle_time=5m")
	if err != nil {
		return nil, err
	}
	connectCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	backoff := 500 * time.Millisecond
	maxBackoff := 10 * time.Second
	for {
		if err := pool.Ping(connectCtx); err == nil {
			return pool, nil
		}
		jitter := time.Duration(rand.Int64N(int64(backoff / 2)))
		sleep := backoff + jitter
		log.Printf("retrying connect to postgres in %v...", sleep)
		select {
		case <-connectCtx.Done():
			pool.Close()
			return nil, fmt.Errorf("postgres connection failed: %w", connectCtx.Err())
		case <-time.After(sleep):
		}
		backoff *= 2
		if backoff > maxBackoff {
			backoff = maxBackoff
		}
	}
}
