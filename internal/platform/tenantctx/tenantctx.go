// Package tenantctx 是租户上下文进出的唯一入口。
// 约定：repository 方法的第一个参数永远是 ctx，租户 ID 只从这里取。
package tenantctx

import "context"

type key struct {
	tenant int
	user   int
	role   int
}

var (
	tenantKey = key{tenant: 1}
	userKey   = key{user: 1}
	roleKey   = key{role: 1}
)

// Identity 是当前请求的身份。
type Identity struct {
	TenantID uint64
	UserID   uint64
	Role     string
}

// With 写入身份。
func With(ctx context.Context, id Identity) context.Context {
	ctx = context.WithValue(ctx, tenantKey, id.TenantID)
	ctx = context.WithValue(ctx, userKey, id.UserID)
	ctx = context.WithValue(ctx, roleKey, id.Role)
	return ctx
}

// WithTenant 只覆盖租户 ID（超管切换租户用）。
func WithTenant(ctx context.Context, tenantID uint64) context.Context {
	return context.WithValue(ctx, tenantKey, tenantID)
}

// TenantID 返回租户 ID，未设置时返回 0。
func TenantID(ctx context.Context) uint64 {
	if v, ok := ctx.Value(tenantKey).(uint64); ok {
		return v
	}
	return 0
}

// UserID 返回用户 ID。
func UserID(ctx context.Context) uint64 {
	if v, ok := ctx.Value(userKey).(uint64); ok {
		return v
	}
	return 0
}

// Role 返回角色。
func Role(ctx context.Context) string {
	if v, ok := ctx.Value(roleKey).(string); ok {
		return v
	}
	return ""
}

// IsSuperAdmin 判断是否平台超管。
func IsSuperAdmin(ctx context.Context) bool { return Role(ctx) == "super_admin" }
