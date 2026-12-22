package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strings"

	"studio/internal/config"
	"studio/internal/datasource"
	apihandler "studio/internal/handler/api"
	"studio/internal/logger"
	adminrouter "studio/internal/router/admin"
	transferrouter "studio/internal/router/transfer"
	webrouter "studio/internal/router/web"
	apisvc "studio/internal/service/api"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/gorm"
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

func runMigrate(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("用法: go run ./cmd/server migrate up|status")
	}
	cfg, err := bootConfig()
	if err != nil {
		return err
	}
	db, err := bootDB(cfg)
	if err != nil {
		return err
	}
	ctx := context.Background()
	switch args[0] {
	case "up":
		if err := datasource.Up(ctx, db, "database/migrations"); err != nil {
			return err
		}
		fmt.Println("迁移完成")
		return nil
	case "status":
		names, err := datasource.Status(ctx, db)
		if err != nil {
			return err
		}
		if len(names) == 0 {
			fmt.Println("还没有执行过迁移")
			return nil
		}
		for _, name := range names {
			fmt.Println(name)
		}
		return nil
	default:
		return fmt.Errorf("不认识的迁移动作 %s", args[0])
	}
}

func serve() error {
	cfg, err := bootConfig()
	if err != nil {
		return err
	}
	logger.L().Info("配置已加载", zap.Int("port", cfg.Server.Port))
	if _, err := bootDB(cfg); err != nil {
		return err
	}

	if cfg.Server.Mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	r.Use(gin.Recovery(), gin.Logger())
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	adminrouter.Register(r)
	transferrouter.Register(r)
	webrouter.Register(r, apihandler.NewHandler(emptyMenus{}))

	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	logger.L().Info("开始监听", zap.String("addr", addr))
	if err := r.Run(addr); err != nil {
		return fmt.Errorf("监听 %s: %w", addr, err)
	}
	return nil
}

type emptyMenus struct{}

func (emptyMenus) All(ctx context.Context) ([]apisvc.MenuItem, error) {
	return []apisvc.MenuItem{}, nil
}
