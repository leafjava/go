package datasource

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

var rdb *redis.Client

// InitRedis 连接 Redis 并 Ping。失败时不写入全局客户端。
func InitRedis(addr string) (*redis.Client, error) {
	if addr == "" {
		return nil, fmt.Errorf("未配置 redis.addr")
	}
	client := redis.NewClient(&redis.Options{Addr: addr})
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := client.Ping(ctx).Err(); err != nil {
		_ = client.Close()
		return nil, fmt.Errorf("Redis Ping: %w", err)
	}
	rdb = client
	return client, nil
}

// Redis 返回客户端。没连上时是 nil，调用方要能直接查库。
func Redis() *redis.Client {
	return rdb
}
