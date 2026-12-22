package web

import (
	"studio/internal/handler/api"

	"github.com/gin-gonic/gin"
)

func Register(r *gin.Engine, apiH *api.Handler) {
	g := r.Group("/api")
	g.GET("/site/menus", apiH.SiteMenus)
	g.GET("/posts", apiH.ListPosts)
	g.GET("/posts/:id", apiH.GetPost)
}
