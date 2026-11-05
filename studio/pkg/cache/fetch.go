// Package cache 是单 key 的缓存。失败不写入。同一个 key 并发未命中时只回源一次。
// 真仓库对应 pkg/cache.FetchPhp，外面再包一层 internal/hotcache。
package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

var (
	rdb    *redis.Client
	prefix string
	locks  sync.Map
)

// SetClient 注入 Redis。client 为 nil 时 Fetch 直接调用 loader。
func SetClient(client *redis.Client, keyPrefix string) {
	rdb = client
	prefix = keyPrefix
}

// Fetch 读取缓存，未命中时调用 loader。loader 返回错误则不缓存。
func Fetch[T any](ctx context.Context, key string, ttl time.Duration, loader func() (T, error)) (T, error) {
	var zero T
	if rdb == nil {
		return loader()
	}
	full := prefix + key
	if v, ok := read[T](ctx, full); ok {
		return v, nil
	}
	mu := lockFor(full)
	mu.Lock()
	defer mu.Unlock()
	if v, ok := read[T](ctx, full); ok {
		return v, nil
	}
	v, err := loader()
	if err != nil {
		return zero, err
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return zero, fmt.Errorf("缓存序列化: %w", err)
	}
	if err := rdb.Set(ctx, full, raw, ttl).Err(); err != nil {
		return v, nil
	}
	return v, nil
}

func read[T any](ctx context.Context, full string) (T, bool) {
	var zero T
	raw, err := rdb.Get(ctx, full).Bytes()
	if err != nil {
		return zero, false
	}
	var v T
	if json.Unmarshal(raw, &v) != nil {
		return zero, false
	}
	return v, true
}

func lockFor(key string) *sync.Mutex {
	v, _ := locks.LoadOrStore(key, &sync.Mutex{})
	return v.(*sync.Mutex)
}
