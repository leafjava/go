// Package scheduler 登记进程内定时任务。名单集中在这一个文件。
// 真仓库的名单在 internal/scheduler/registry.go。网站进程可以顺带跑，生产用 worker 子命令单独跑。
package scheduler

import (
	"context"
	"sync"
	"time"

	"go.uber.org/zap"

	"studio/internal/logger"
)

// Job 是一个按固定间隔重复的任务。
type Job struct {
	Name  string
	Every time.Duration
	Run   func(ctx context.Context) error
}

// Jobs 返回本练习要跑的任务。新增任务只改这里。
func Jobs() []Job {
	return []Job{
		{
			Name:  "flush-post-views",
			Every: time.Minute,
			Run:   func(ctx context.Context) error { return FlushPostViews(ctx) },
		},
	}
}

// Run 阻塞到 ctx 取消。每个任务一个 goroutine。
func Run(ctx context.Context, jobs []Job) {
	var wg sync.WaitGroup
	for _, job := range jobs {
		wg.Add(1)
		go func(job Job) {
			defer wg.Done()
			ticker := time.NewTicker(job.Every)
			defer ticker.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
					if err := job.Run(ctx); err != nil {
						logger.L().Error("任务失败", zap.String("job", job.Name), zap.Error(err))
					}
				}
			}
		}(job)
	}
	wg.Wait()
}
