package admin

import "github.com/gin-gonic/gin"

func Register(r *gin.Engine) {
	r.GET("/admin/api/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"area": "admin"})
	})
}
