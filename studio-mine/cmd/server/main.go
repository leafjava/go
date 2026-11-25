package main

import (
	"net/http"
	adminrouter "studio/internal/router/admin"
	transferrouter "studio/internal/router/transfer"
	webrouter "studio/internal/router/web"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.New()
	r.Use(gin.Recovery(), gin.Logger())
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	adminrouter.Register(r)
	transferrouter.Register(r)
	webrouter.Register(r)
	r.Run(":18160")
}
