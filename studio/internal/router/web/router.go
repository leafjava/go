// Package web 注册前台 JSON 和 HTML。它最后注册，因为这里安装找不到路由时的兜底。
package web

import (
	"github.com/gin-gonic/gin"

	"studio/internal/handler/api"
	"studio/internal/handler/web"
)

// Register 挂上 /api 和页面。调用方必须在 admin、transfer 之后调用。
func Register(r *gin.Engine, apiH *api.Handler, webH *web.Handler) {
	g := r.Group("/api")
	g.GET("/site/menus", apiH.SiteMenus)
	g.GET("/posts", apiH.ListPosts)
	g.GET("/posts/:id", apiH.GetPost)

	r.GET("/", webH.Home)
	r.GET("/post/:id/", webH.Post)
	r.NoRoute(webH.NotFound)
}
