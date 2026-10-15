package handler

import (
	"errors"
	"net/http"

	"chat-service/internal/errcode"

	"github.com/gin-gonic/gin"
)

type ErrCode = errcode.Code

const (
	CodeSuccess        = errcode.CodeSuccess
	CodeBadRequest     = errcode.CodeBadRequest
	CodeUnauthorized   = errcode.CodeUnauthorized
	CodeInternal       = errcode.CodeInternal
	CodeUpstreamFailed = errcode.CodeUpstreamFailed
	CodeRateLimited    = errcode.CodeRateLimited
)

type BusinessError = errcode.BusinessError

func NewBizError(code ErrCode, msg string, err error) *BusinessError {
	return errcode.New(code, msg, err)
}

func BadRequest(msg string) *BusinessError {
	return errcode.BadRequest(msg)
}

func Unauthorized(msg string) *BusinessError {
	return errcode.Unauthorized(msg)
}

func Internal(err error) *BusinessError {
	return errcode.Internal(err)
}

type Response struct {
	Code    ErrCode `json:"code"`
	Message string  `json:"message"`
	Data    any     `json:"data,omitempty"`
	TraceID string  `json:"trace_id,omitempty"`
}

func OK(c *gin.Context, data any) {
	c.JSON(http.StatusOK, Response{
		Code:    CodeSuccess,
		Message: "success",
		Data:    data,
	})
}

func Fail(c *gin.Context, err error) {
	var biz *BusinessError
	if errors.As(err, &biz) {
		c.JSON(http.StatusOK, Response{
			Code:    biz.Code,
			Message: biz.Message,
		})
		return
	}
	c.JSON(http.StatusOK, Response{
		Code:    CodeInternal,
		Message: "服务暂时不可用",
	})
}