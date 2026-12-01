package repository

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"github.com/ukaans/information-center-backend/internal/model"
	"github.com/ukaans/information-center-backend/internal/platform/apperr"
)

type UserRepo struct{ db *gorm.DB }

func NewUserRepo(db *gorm.DB) *UserRepo { return &UserRepo{db: db} }

// GetByTenantAndUsername 登录用。租户与用户名共同定位，避免跨租户同名泄露。
func (r *UserRepo) GetByTenantAndUsername(ctx context.Context, tenantID uint64, username string) (*model.User, error) {
	var u model.User
	err := r.db.WithContext(ctx).
		Where("tenant_id = ? AND username = ?", tenantID, username).
		First(&u).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.New(apperr.CodeBadCredent, "租户或账号不存在")
	}
	if err != nil {
		return nil, apperr.Wrap(apperr.CodeInternal, "查询用户失败", err)
	}
	return &u, nil
}

// GetByID 按 ID 取用户，必须校验 tenant_id（防越权）。
func (r *UserRepo) GetByID(ctx context.Context, tenantID, id uint64) (*model.User, error) {
	var u model.User
	err := r.db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, id).
		First(&u).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.New(apperr.CodeNotFound, "用户不存在")
	}
	if err != nil {
		return nil, apperr.Wrap(apperr.CodeInternal, "查询用户失败", err)
	}
	return &u, nil
}

// TouchLastLogin 更新最后登录时间。失败不影响登录主流程。
func (r *UserRepo) TouchLastLogin(ctx context.Context, id uint64, at time.Time) error {
	return r.db.WithContext(ctx).
		Model(&model.User{}).
		Where("id = ?", id).
		Update("last_login_at", at.UTC()).Error
}
