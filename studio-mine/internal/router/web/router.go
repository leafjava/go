package web

import (
	"studio/internal/handler/api"

	"github.com/gin-gonic/gin"
)

func Register(r *gin.Engine, apiH *api.Handler) {
	r.Group("/api").GET("/site/menus", apiH.SiteMenus)
}
