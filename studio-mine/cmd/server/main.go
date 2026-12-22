package main

import (
	"fmt"
	"net/http"
	"os"
	"studio/internal/config"
	"studio/internal/logger"
	adminrouter "studio/internal/router/admin"
	transferrouter "studio/internal/router/transfer"
	webrouter "studio/internal/router/web"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}
	if err := logger.Init(cfg.Log.Level); err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}
	logger.L().Info("配置已加载", zap.Int("port", cfg.Server.Port))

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
	webrouter.Register(r)

	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	logger.L().Info("开始监听", zap.String("addr", addr))
	if err := r.Run(addr); err != nil {
		logger.L().Fatal("监听失败", zap.Error(err))
	}
}
