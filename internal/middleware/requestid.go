package middleware

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/ukaans/information-center-backend/internal/platform/idgen"
	"github.com/ukaans/information-center-backend/internal/platform/logger"
)

const (
	HeaderRequestID = "X-Request-Id"
	CtxRequestID    = "request_id"
)

// RequestID 透传或生成 X-Request-Id，并绑定到 ctx 上的 logger。
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		rid := c.GetHeader(HeaderRequestID)
		if rid == "" {
			rid = idgen.ULID()
		}
		c.Set(CtxRequestID, rid)
		c.Header(HeaderRequestID, rid)

		l := logger.L().With(zap.String("request_id", rid))
		c.Request = c.Request.WithContext(logger.WithContext(c.Request.Context(), l))
		c.Next()
	}
}
