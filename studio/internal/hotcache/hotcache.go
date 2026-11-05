// Package hotcache 是业务要调用的热点读入口。
// 真仓库的顺序是 Redis，然后 Elasticsearch，然后 MySQL。
// 这里没有搜索引擎，loader 里面直接查 MySQL。以后要加中间层，只改这个包。
package hotcache

import (
	"context"
	"time"

	"studio/pkg/cache"
)

// Fetch 按 key 读取热点数据。ttl 由调用方传入。
// 含签名的地址若放进缓存，ttl 必须短于签名有效期。练习数据没有签名，仍把 ttl 保持得很短。
func Fetch[T any](ctx context.Context, key string, ttl time.Duration, loader func() (T, error)) (T, error) {
	return cache.Fetch(ctx, key, ttl, loader)
}
