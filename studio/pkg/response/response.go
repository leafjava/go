// Package response 对齐练习要模仿的响应形状：HTTP 始终 200，成败看 status。
// 失败时 data 必须是空数组，不能是 null。前端和旧 PHP 客户端都按这个形状读。
package response

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// Body 是 JSON 接口的外层结构。
type Body struct {
	Data    any    `json:"data"`
	Status  int    `json:"status"`
	Msg     string `json:"msg"`
	ReqTime int64  `json:"req_time,omitempty"`
}

const (
	statusOK   = 1
	statusFail = 0
)

// OK 包装成功响应。data 可以是对象或数组。
func OK(data any) Body {
	return Body{
		Data:    data,
		Status:  statusOK,
		Msg:     "",
		ReqTime: time.Now().Unix(),
	}
}

// Fail 包装失败响应。data 固定为空数组。
func Fail(code int, msg string) Body {
	_ = code
	return Body{
		Data:    []any{},
		Status:  statusFail,
		Msg:     msg,
		ReqTime: time.Now().Unix(),
	}
}

// Success 写出成功 JSON。HTTP 状态码保持 200。
func Success(c *gin.Context, data any) {
	c.JSON(http.StatusOK, OK(data))
}

// Error 写出失败 JSON。HTTP 状态码仍然是 200。
func Error(c *gin.Context, code int, msg string) {
	c.JSON(http.StatusOK, Fail(code, msg))
}
