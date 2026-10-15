// Package errcode 定义跨层共享的业务错误码与错误类型。
// 抽到独立包是为了避免 handler 与 service 之间互相 import 形成循环。
package errcode

type Code int

const (
	CodeSuccess        Code = 0
	CodeBadRequest     Code = 40000
	CodeUnauthorized   Code = 40100
	CodeInternal       Code = 50000
	CodeUpstreamFailed Code = 50200
	CodeRateLimited    Code = 42900
)

type BusinessError struct {
	Code    Code
	Message string
	Err     error
}

func (e *BusinessError) Error() string {
	if e.Err != nil {
		return e.Message + ": " + e.Err.Error()
	}
	return e.Message
}

func (e *BusinessError) Unwrap() error { return e.Err }

func New(code Code, msg string, err error) *BusinessError {
	return &BusinessError{Code: code, Message: msg, Err: err}
}

func BadRequest(msg string) *BusinessError {
	return New(CodeBadRequest, msg, nil)
}

func Unauthorized(msg string) *BusinessError {
	return New(CodeUnauthorized, msg, nil)
}

func Internal(err error) *BusinessError {
	return New(CodeInternal, "服务暂时不可用", err)
}
