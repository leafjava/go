package transfer

import "github.com/gin-gonic/gin"

func Register(r *gin.Engine) {
	r.GET("/api/remote/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"area": "transfer"})
	})
}
