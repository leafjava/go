// Package remote 是给外部系统的对接路由。练习里只有一个探活。
// 真仓库这一域挂 /api/remote、/notify 和采集回调，并且在前台路由之前注册。
package remote

import (
	"github.com/gin-gonic/gin"

	"studio/pkg/response"
)

// Ping 对应 GET /api/remote/ping。
func Ping(c *gin.Context) {
	response.Success(c, gin.H{"message": "pong"})
}
