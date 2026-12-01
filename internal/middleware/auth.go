package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/ukaans/information-center-backend/internal/platform/apperr"
	"github.com/ukaans/information-center-backend/internal/platform/response"
	"github.com/ukaans/information-center-backend/internal/platform/tenantctx"
	"github.com/ukaans/information-center-backend/internal/service/auth"
)

// Auth 解析 Bearer token，把身份写进 ctx。
func Auth(issuer *auth.TokenIssuer) gin.HandlerFunc {
	return func(c *gin.Context) {
		raw := c.GetHeader("Authorization")
		if raw == "" || !strings.HasPrefix(raw, "Bearer ") {
			response.Fail(c, apperr.New(apperr.CodeUnauthorized, "请先登录"))
			return
		}
		claims, err := issuer.Parse(strings.TrimSpace(strings.TrimPrefix(raw, "Bearer ")))
		if err != nil {
			response.Fail(c, err)
			return
		}

		ctx := tenantctx.With(c.Request.Context(), tenantctx.Identity{
			TenantID: claims.TenantID,
			UserID:   claims.UserID,
			Role:     claims.Role,
		})
		c.Request = c.Request.WithContext(ctx)
		c.Set(CtxTenantID, claims.TenantID)
		c.Set(CtxUserID, claims.UserID)
		c.Set(CtxRole, claims.Role)
		c.Next()
	}
}
