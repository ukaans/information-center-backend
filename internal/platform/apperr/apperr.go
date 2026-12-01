package apperr

import (
	"errors"
	"fmt"
	"net/http"
)

// Code 是稳定的错误码，前端按它做判断，不依赖文案。
type Code int

const (
	CodeOK Code = 0

	// 通用
	CodeInternal     Code = 10000
	CodeInvalidParam Code = 10001
	CodeNotFound     Code = 10002
	CodeConflict     Code = 10003
	CodeTooMany      Code = 10004
	CodeQueueFull    Code = 10005

	// 鉴权
	CodeUnauthorized  Code = 20001
	CodeTokenExpired  Code = 20002
	CodeForbidden     Code = 20003
	CodeBadCredent    Code = 20004
	CodeTenantDisable Code = 20005
)

// Error 是业务错误。Cause 只进日志，不进响应。
type Error struct {
	Code  Code
	Msg   string
	Cause error
}

func (e *Error) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("[%d] %s: %v", e.Code, e.Msg, e.Cause)
	}
	return fmt.Sprintf("[%d] %s", e.Code, e.Msg)
}

func (e *Error) Unwrap() error { return e.Cause }

// New 构造业务错误。
func New(code Code, msg string) *Error { return &Error{Code: code, Msg: msg} }

// Wrap 包一层底层错误，对外文案保持稳定。
func Wrap(code Code, msg string, cause error) *Error {
	return &Error{Code: code, Msg: msg, Cause: cause}
}

// HTTPStatus 把业务码映射为 HTTP 状态码。
func (e *Error) HTTPStatus() int {
	switch e.Code {
	case CodeInvalidParam:
		return http.StatusBadRequest
	case CodeNotFound:
		return http.StatusNotFound
	case CodeConflict:
		return http.StatusConflict
	case CodeTooMany, CodeQueueFull:
		return http.StatusTooManyRequests
	case CodeUnauthorized, CodeTokenExpired, CodeBadCredent:
		return http.StatusUnauthorized
	case CodeForbidden, CodeTenantDisable:
		return http.StatusForbidden
	default:
		return http.StatusInternalServerError
	}
}

// From 把任意 error 归一化为 *Error。未知错误一律按内部错误处理，
// 避免把 SQL/连接串之类的细节透给前端。
func From(err error) *Error {
	if err == nil {
		return nil
	}
	var e *Error
	if errors.As(err, &e) {
		return e
	}
	return Wrap(CodeInternal, "internal error", err)
}
