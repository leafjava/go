// Package hotrank 把要立刻变化的计数写进 Redis 哈希。
// 这些数不要放进内容缓存。展示时在缓存外加上，定时任务再回写数据库。
package hotrank

import (
	"context"
	"fmt"
	"strconv"

	"go.uber.org/zap"

	"studio/internal/config"
	"studio/internal/datasource"
	"studio/internal/logger"
)

func viewKey() string {
	return config.GetConfig().Redis.Prefix + "post:views"
}

// IncrPost 给一篇文章的未落库浏览量加一。Redis 不可用时只记日志。
func IncrPost(ctx context.Context, id int64) error {
	rdb := datasource.Redis()
	if rdb == nil {
		return nil
	}
	if err := rdb.HIncrBy(ctx, viewKey(), strconv.FormatInt(id, 10), 1).Err(); err != nil {
		logger.L().Warn("浏览量未写入 Redis", zap.Int64("id", id), zap.Error(err))
		return fmt.Errorf("写入浏览量: %w", err)
	}
	return nil
}

// Pending 返回还没回写到 hot_num 的增量。没有 Redis 时返回 0。
func Pending(ctx context.Context, id int64) (int, error) {
	rdb := datasource.Redis()
	if rdb == nil {
		return 0, nil
	}
	raw, err := rdb.HGet(ctx, viewKey(), strconv.FormatInt(id, 10)).Result()
	if err != nil {
		return 0, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("解析浏览量: %w", err)
	}
	return n, nil
}
