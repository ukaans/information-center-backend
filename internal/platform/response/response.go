// Package response 统一后台接口的响应包体。
// 只挂在 /api/v1/admin 分组下；接入端（ingest）不用它。
package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/ukaans/information-center-backend/internal/platform/apperr"
	"github.com/ukaans/information-center-backend/internal/platform/logger"
)

// Body 是统一包体。
type Body struct {
	Code      int         `json:"code"`
	Message   string      `json:"message"`
	Data      interface{} `json:"data,omitempty"`
	RequestID string      `json:"request_id,omitempty"`
}

// OK 返回成功。
func OK(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Body{
		Code:      int(apperr.CodeOK),
		Message:   "ok",
		Data:      data,
		RequestID: c.GetString("request_id"),
	})
}

// Fail 返回失败，并把底层错误（Cause）写进日志，绝不透给前端。
func Fail(c *gin.Context, err error) {
	e := apperr.From(err)
	l := logger.FromCtx(c.Request.Context())
	if e.Cause != nil {
		l.Error("request failed",
			zap.String("request_id", c.GetString("request_id")),
			zap.String("path", c.FullPath()),
			zap.NamedError("cause", e.Cause),
		)
	}
	c.AbortWithStatusJSON(e.HTTPStatus(), Body{
		Code:      int(e.Code),
		Message:   e.Msg,
		RequestID: c.GetString("request_id"),
	})
}

// FailCode 用于快速构造一个业务错误。
func FailCode(c *gin.Context, code apperr.Code, msg string) {
	Fail(c, apperr.New(code, msg))
}
