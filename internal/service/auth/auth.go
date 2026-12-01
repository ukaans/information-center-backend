// Package auth 登录编排：租户 → 用户 → 校验密码 → 签发 token。
package auth

import (
	"context"
	"time"

	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"

	"github.com/ukaans/information-center-backend/internal/model"
	"github.com/ukaans/information-center-backend/internal/platform/apperr"
	"github.com/ukaans/information-center-backend/internal/platform/logger"
	"github.com/ukaans/information-center-backend/internal/repository"
)

type Service struct {
	tenants *repository.TenantRepo
	users   *repository.UserRepo
	tokens  *TokenIssuer
	now     func() time.Time
}

func NewService(tenants *repository.TenantRepo, users *repository.UserRepo, tokens *TokenIssuer) *Service {
	return &Service{tenants: tenants, users: users, tokens: tokens, now: func() time.Time { return time.Now().UTC() }}
}

type LoginInput struct {
	TenantCode string `json:"tenant_code" binding:"required"`
	Username   string `json:"username" binding:"required"`
	Password   string `json:"password" binding:"required"`
}

type LoginOutput struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
	User      UserInfo  `json:"user"`
}

type UserInfo struct {
	ID       uint64 `json:"id"`
	Username string `json:"username"`
	Role     string `json:"role"`
	TenantID uint64 `json:"tenant_id"`
	Tenant   string `json:"tenant_code"`
}

const (
	// bcrypt 对不存在的用户也要算一次，避免用响应时间探测账号是否存在。
	dummyHash = "$2a$10$KkTVOCboyj37WfNDF4tKAOS2atcDD2ugR7gq.IiFVCNc5WPg5D8Z."
)

// Login 三种失败对外返回同一句文案，避免探测。
func (s *Service) Login(ctx context.Context, in LoginInput) (*LoginOutput, error) {
	tenant, err := s.tenants.GetByCode(ctx, in.TenantCode)
	if err != nil {
		if !isCredentialErr(err) {
			return nil, err
		}
		s.dummyCompare(in.Password)
		return nil, apperr.New(apperr.CodeBadCredent, "租户或账号不存在")
	}

	var user *model.User
	user, err = s.users.GetByTenantAndUsername(ctx, tenant.ID, in.Username)
	if err != nil {
		if !isCredentialErr(err) {
			return nil, err
		}
		s.dummyCompare(in.Password)
		return nil, apperr.New(apperr.CodeBadCredent, "租户或账号不存在")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(in.Password)); err != nil {
		return nil, apperr.New(apperr.CodeBadCredent, "租户或账号不存在")
	}
	if user.Status != model.UserStatusEnabled {
		return nil, apperr.New(apperr.CodeForbidden, "账号已停用")
	}
	if tenant.Status != model.TenantStatusEnabled {
		return nil, apperr.New(apperr.CodeTenantDisable, "租户已停用")
	}

	token, exp, err := s.tokens.Issue(user.ID, tenant.ID, user.Role)
	if err != nil {
		return nil, err
	}

	if err := s.users.TouchLastLogin(ctx, user.ID, s.now()); err != nil {
		// 非关键路径：只记日志，不阻断登录
		logger.FromCtx(ctx).Warn("touch last_login failed", zap.Error(err))
	}

	return &LoginOutput{
		Token:     token,
		ExpiresAt: exp,
		User: UserInfo{
			ID:       user.ID,
			Username: user.Username,
			Role:     user.Role,
			TenantID: tenant.ID,
			Tenant:   tenant.Code,
		},
	}, nil
}

type MeOutput struct {
	UserInfo
	TenantName string `json:"tenant_name"`
}

// Me 取当前身份。tenantID 来自中间件注入的 ctx。
func (s *Service) Me(ctx context.Context, tenantID, userID uint64) (*MeOutput, error) {
	user, err := s.users.GetByID(ctx, tenantID, userID)
	if err != nil {
		return nil, err
	}
	tenant, err := s.tenants.GetByID(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	return &MeOutput{
		UserInfo: UserInfo{
			ID:       user.ID,
			Username: user.Username,
			Role:     user.Role,
			TenantID: tenant.ID,
			Tenant:   tenant.Code,
		},
		TenantName: tenant.Name,
	}, nil
}

// dummyCompare 对不存在的账号也做一次 bcrypt 计算，抹平响应时间差。
func (s *Service) dummyCompare(password string) {
	_ = bcrypt.CompareHashAndPassword([]byte(dummyHash), []byte(password))
}

func isCredentialErr(err error) bool {
	e := apperr.From(err)
	return e != nil && e.Code == apperr.CodeBadCredent
}
