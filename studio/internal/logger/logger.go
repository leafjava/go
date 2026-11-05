// Package logger 初始化进程日志。练习项目只写到标准输出。
// 真仓库里启动日志在 internal/logger，业务日志走 pkg/zlog，并按进程写成 app.log 或 worker.log。
package logger

import (
	"fmt"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var lg *zap.Logger

// Init 按级别建立全局 logger。level 只区分 debug 和其他，其他一律 info。
func Init(level string) error {
	cfg := zap.NewDevelopmentConfig()
	cfg.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	if level != "debug" {
		cfg.Level = zap.NewAtomicLevelAt(zap.InfoLevel)
	}
	l, err := cfg.Build()
	if err != nil {
		return fmt.Errorf("初始化日志: %w", err)
	}
	lg = l
	return nil
}

// L 返回全局 logger。测试没初始化时给一个空 logger，避免 nil panic。
func L() *zap.Logger {
	if lg == nil {
		return zap.NewNop()
	}
	return lg
}
