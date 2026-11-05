package main

import (
	"fmt"

	"go.uber.org/zap"

	"studio/internal/logger"
	"studio/internal/scheduler"
)

func runWorker() error {
	cfg, err := bootConfig()
	if err != nil {
		return err
	}
	if _, err := bootDB(cfg); err != nil {
		return err
	}
	bootRedis(cfg)
	if err := bootSetting(); err != nil {
		return err
	}
	logger.L().Info("worker 启动，不监听 HTTP", zap.Int("jobs", len(scheduler.Jobs())))
	scheduler.Run(waitInterrupt(), scheduler.Jobs())
	fmt.Println("worker 已退出")
	return nil
}
