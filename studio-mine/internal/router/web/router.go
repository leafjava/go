package web

import (
	"studio/pkg/response"

	"github.com/gin-gonic/gin"
)

func Register(r *gin.Engine) {
	g := r.Group("/api")
	g.GET("/site/menus", func(c *gin.Context) {
		response.Success(c, []any{})
	})
	g.GET("/site/menus/missing", func(c *gin.Context) {
		response.Error(c, 0, "菜单不存在")
	})
}
