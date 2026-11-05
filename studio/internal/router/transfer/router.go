// Package transfer 注册对接外部系统的路由。必须在 web 之前注册。
package transfer

import (
	"github.com/gin-gonic/gin"

	"studio/internal/handler/remote"
)

// Register 挂上远程探活。真仓库这里还有上传、切片回调和采集。
func Register(r *gin.Engine) {
	r.GET("/api/remote/ping", remote.Ping)
}
