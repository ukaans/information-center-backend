package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/ukaans/information-center-backend/internal/platform/logger"
	"github.com/ukaans/information-center-backend/internal/platform/tenantctx"
)

// AccessLog 记录后台请求。接入端不挂这个中间件（QPS 太高）。
func AccessLog() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()

		l := logger.FromCtx(c.Request.Context())
		fields := []zap.Field{
			zap.String("method", c.Request.Method),
			zap.String("path", c.Request.URL.Path),
			zap.Int("status", c.Writer.Status()),
			zap.Duration("cost", time.Since(start)),
			zap.Int("size", c.Writer.Size()),
			zap.Uint64("tenant_id", tenantctx.TenantID(c.Request.Context())),
			zap.Uint64("user_id", tenantctx.UserID(c.Request.Context())),
		}
		switch {
		case c.Writer.Status() >= 500:
			l.Error("access", fields...)
		case c.Writer.Status() >= 400:
			l.Warn("access", fields...)
		default:
			l.Info("access", fields...)
		}
	}
}
