package middleware

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/ukaans/information-center-backend/internal/platform/apperr"
	"github.com/ukaans/information-center-backend/internal/platform/response"
	"github.com/ukaans/information-center-backend/internal/platform/tenantctx"
)

const (
	CtxTenantID = "tenant_id"
	CtxUserID   = "user_id"
	CtxRole     = "role"

	HeaderTenantID = "X-Tenant-Id"
)

// Tenant 落地租户隔离规则：
//   - 普通用户：租户只认 token 里的 tid，客户端传什么都忽略
//   - super_admin：允许用 X-Tenant-Id 覆盖，用于跨租户查看
func Tenant() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()

		if tenantctx.IsSuperAdmin(ctx) {
			if h := c.GetHeader(HeaderTenantID); h != "" {
				id, err := strconv.ParseUint(h, 10, 64)
				if err != nil || id == 0 {
					response.Fail(c, apperr.New(apperr.CodeInvalidParam, "X-Tenant-Id 不合法"))
					return
				}
				ctx = tenantctx.WithTenant(ctx, id)
				c.Request = c.Request.WithContext(ctx)
				c.Set(CtxTenantID, id)
			}
		}

		if tenantctx.TenantID(ctx) == 0 {
			response.Fail(c, apperr.New(apperr.CodeUnauthorized, "缺少租户上下文"))
			return
		}
		c.Next()
	}
}
