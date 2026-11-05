package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strings"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"studio/internal/config"
	"studio/internal/datasource"
	"studio/internal/logger"
	repoadmin "studio/internal/repository/admin"
	"studio/pkg/cache"
	"studio/pkg/setting"
)

func main() {
	if len(os.Args) > 1 {
		if err := dispatch(os.Args[1], os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "%v\n", err)
			os.Exit(1)
		}
		return
	}
	if err := serve(); err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}
}

func dispatch(cmd string, args []string) error {
	switch cmd {
	case "migrate":
		return runMigrate(args)
	case "seed-admin":
		return runSeedAdmin()
	case "worker":
		return runWorker()
	default:
		return fmt.Errorf("未知命令 %s", cmd)
	}
}

func bootConfig() (config.Config, error) {
	cfg, err := config.Load()
	if err != nil {
		return config.Config{}, err
	}
	if err := logger.Init(cfg.Log.Level); err != nil {
		return config.Config{}, err
	}
	if len(cfg.JWT.Secret) < 32 {
		return config.Config{}, fmt.Errorf("jwt.secret 至少 32 个字符")
	}
	return cfg, nil
}

func bootDB(cfg config.Config) (*gorm.DB, error) {
	db, err := datasource.InitMySQL(cfg.Database.DSN)
	if err != nil {
		return nil, err
	}
	var name string
	if err := db.Raw("SELECT DATABASE()").Scan(&name).Error; err != nil {
		return nil, fmt.Errorf("读取当前库名: %w", err)
	}
	if strings.EqualFold(name, "dx111") {
		return nil, fmt.Errorf("拒绝连接 dx111 库，练习请使用 studio")
	}
	logger.L().Info("已连接数据库", zap.String("database", name))
	return db, nil
}

func bootRedis(cfg config.Config) {
	rdb, err := datasource.InitRedis(cfg.Redis.Addr)
	if err != nil {
		logger.L().Warn("Redis 不可用，热点读直接查库", zap.Error(err))
		cache.SetClient(nil, cfg.Redis.Prefix)
		return
	}
	cache.SetClient(rdb, cfg.Redis.Prefix)
	logger.L().Info("已连接 Redis", zap.String("addr", cfg.Redis.Addr))
}

func bootSetting() error {
	setting.Init(func(ctx context.Context) (map[string]string, error) {
		return repoadmin.NewSettingRepository().LoadEnabled(ctx)
	})
	if err := setting.Invalidate(context.Background()); err != nil {
		return fmt.Errorf("预热动态配置: %w", err)
	}
	return nil
}

func waitInterrupt() context.Context {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	go func() {
		<-ctx.Done()
		stop()
	}()
	return ctx
}
