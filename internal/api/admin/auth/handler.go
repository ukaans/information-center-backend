// Package authapi 后台登录相关接口。
package authapi

import (
	"github.com/gin-gonic/gin"

	"github.com/ukaans/information-center-backend/internal/platform/apperr"
	"github.com/ukaans/information-center-backend/internal/platform/response"
	"github.com/ukaans/information-center-backend/internal/platform/tenantctx"
	"github.com/ukaans/information-center-backend/internal/service/auth"
)

type Handler struct{ svc *auth.Service }

func New(svc *auth.Service) *Handler { return &Handler{svc: svc} }

// Login POST /api/v1/admin/auth/login
func (h *Handler) Login(c *gin.Context) {
	var in auth.LoginInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Fail(c, apperr.Wrap(apperr.CodeInvalidParam, "参数不合法", err))
		return
	}
	out, err := h.svc.Login(c.Request.Context(), in)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, out)
}

// Me GET /api/v1/admin/auth/me
func (h *Handler) Me(c *gin.Context) {
	ctx := c.Request.Context()
	out, err := h.svc.Me(ctx, tenantctx.TenantID(ctx), tenantctx.UserID(ctx))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, out)
}
