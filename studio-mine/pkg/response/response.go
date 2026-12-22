package response

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type Body struct {
	Data    any    `json:"data"`
	Status  int    `json:"status"`
	Msg     string `json:"msg"`
	ReqTime int64  `json:"req_time,omitempty"`
}

func OK(data any) Body {
	return Body{
		Data:    data,
		Status:  1,
		Msg:     "",
		ReqTime: time.Now().Unix(),
	}
}

func Fail(code int, msg string) Body {
	_ = code
	return Body{
		Data:    []any{},
		Status:  0,
		Msg:     msg,
		ReqTime: time.Now().Unix(),
	}
}

func Success(c *gin.Context, data any) {
	c.JSON(http.StatusOK, OK(data))
}

func Error(c *gin.Context, code int, msg string) {
	c.JSON(http.StatusOK, Fail(code, msg))
}
