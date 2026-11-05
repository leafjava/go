// Package admin 注册后台路由。公开组和登录组分开挂。
package admin

import (
	"github.com/gin-gonic/gin"

	adminhandler "studio/internal/handler/admin"
	adminmw "studio/internal/middleware/admin"
)

// Register 挂上 /admin/api。
func Register(r *gin.Engine, h *adminhandler.Handler) {
	pub := r.Group("/admin/api")
	pub.POST("/login", h.Login)

	priv := r.Group("/admin/api")
	priv.Use(adminmw.RequireLogin())
	priv.GET("/me", h.Me)
	priv.PUT("/settings", h.UpdateSetting)
}
