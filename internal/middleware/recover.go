package middleware

import (
	"fmt"
	"net/http"
	"runtime/debug"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/ukaans/information-center-backend/internal/platform/apperr"
	"github.com/ukaans/information-center-backend/internal/platform/logger"
	"github.com/ukaans/information-center-backend/internal/platform/response"
)

// Recover 把 panic 转成 500，并记录堆栈。
// 不吞异常：panic 必须能在日志里被找到，否则线上永远查不出根因。
func Recover() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				l := logger.FromCtx(c.Request.Context())
				l.Error("panic recovered",
					zap.Any("panic", r),
					zap.String("path", c.Request.URL.Path),
					zap.ByteString("stack", debug.Stack()),
				)
				response.Fail(c, apperr.Wrap(
					apperr.CodeInternal, "internal error",
					fmt.Errorf("panic: %v", r),
				))
				c.Abort()
			}
		}()
		c.Next()
		_ = http.StatusInternalServerError
	}
}
