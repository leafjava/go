package web

import "github.com/gin-gonic/gin"

func Register(r *gin.Engine) {
	r.GET("/api/site/menus", func(c *gin.Context) {
		c.JSON(200, gin.H{"area": "web"})
	})
}
