package main

import (
	"context"
	"fmt"
	"html/template"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	adminhandler "studio/internal/handler/admin"
	apihandler "studio/internal/handler/api"
	webhandler "studio/internal/handler/web"
	"studio/internal/logger"
	adminrouter "studio/internal/router/admin"
	transferrouter "studio/internal/router/transfer"
	webrouter "studio/internal/router/web"
	"studio/internal/scheduler"
)

func serve() error {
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
	tpl, err := template.ParseGlob("web/templates/*.tpl")
	if err != nil {
		return fmt.Errorf("解析模板: %w", err)
	}
	if cfg.Scheduler.Enabled {
		go scheduler.Run(context.Background(), scheduler.Jobs())
		logger.L().Info("定时任务已在网站进程里启动")
	}
	if cfg.Server.Mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	r.Use(gin.Recovery(), gin.Logger())
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	adminrouter.Register(r, adminhandler.NewHandler())
	transferrouter.Register(r)
	webrouter.Register(r, apihandler.NewHandler(), webhandler.NewHandler(tpl))

	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	logger.L().Info("开始监听", zap.String("addr", addr))
	if err := r.Run(addr); err != nil {
		return fmt.Errorf("监听 %s: %w", addr, err)
	}
	return nil
}
