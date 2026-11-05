package scheduler

import (
	"context"
	"fmt"
	"strconv"

	"gorm.io/gorm"

	"studio/internal/config"
	"studio/internal/datasource"
	"studio/internal/model"
)

// FlushPostViews 把 Redis 里的浏览量增量加回 sq_post.hot_num。
// 先把哈希换到临时键，新的点击继续写原键，避免边读边删时丢掉新增量。
// 某一条更新成功后立刻删掉该字段。更新失败则留下临时键，下次再试。
func FlushPostViews(ctx context.Context) error {
	rdb := datasource.Redis()
	if rdb == nil || !datasource.HasTable("sq_post") || !datasource.HasColumn("sq_post", "hot_num") {
		return nil
	}
	key := config.GetConfig().Redis.Prefix + "post:views"
	tmp := key + ":flushing"
	exists, err := rdb.Exists(ctx, tmp).Result()
	if err != nil {
		return fmt.Errorf("检查浏览量临时键: %w", err)
	}
	if exists == 0 {
		n, err := rdb.Exists(ctx, key).Result()
		if err != nil {
			return fmt.Errorf("检查浏览量键: %w", err)
		}
		if n == 0 {
			return nil
		}
		if err := rdb.Rename(ctx, key, tmp).Err(); err != nil {
			return fmt.Errorf("转移浏览量哈希: %w", err)
		}
	}
	vals, err := rdb.HGetAll(ctx, tmp).Result()
	if err != nil {
		return fmt.Errorf("读取浏览量: %w", err)
	}
	for field, raw := range vals {
		delta, err := strconv.Atoi(raw)
		if err != nil || delta == 0 {
			if err := rdb.HDel(ctx, tmp, field).Err(); err != nil {
				return fmt.Errorf("清除无效浏览量字段: %w", err)
			}
			continue
		}
		id, err := strconv.ParseInt(field, 10, 64)
		if err != nil {
			if err := rdb.HDel(ctx, tmp, field).Err(); err != nil {
				return fmt.Errorf("清除无效文章字段: %w", err)
			}
			continue
		}
		err = datasource.GetDB().WithContext(ctx).Model(&model.Post{}).
			Where("id = ?", id).
			Update("hot_num", gorm.Expr("hot_num + ?", delta)).Error
		if err != nil {
			return fmt.Errorf("回写文章 %d 浏览量: %w", id, err)
		}
		if err := rdb.HDel(ctx, tmp, field).Err(); err != nil {
			return fmt.Errorf("清除已回写字段 %s: %w", field, err)
		}
	}
	return nil
}
