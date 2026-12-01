package repository

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"github.com/ukaans/information-center-backend/internal/model"
	"github.com/ukaans/information-center-backend/internal/platform/apperr"
)

type TenantRepo struct{ db *gorm.DB }

func NewTenantRepo(db *gorm.DB) *TenantRepo { return &TenantRepo{db: db} }

// GetByCode 按编码取租户。登录时用，此时还没有 tenant 上下文。
func (r *TenantRepo) GetByCode(ctx context.Context, code string) (*model.Tenant, error) {
	var t model.Tenant
	err := r.db.WithContext(ctx).Where("code = ?", code).First(&t).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.New(apperr.CodeBadCredent, "租户或账号不存在")
	}
	if err != nil {
		return nil, apperr.Wrap(apperr.CodeInternal, "查询租户失败", err)
	}
	return &t, nil
}

// GetByID 按 ID 取租户（超管切换租户时校验）。
func (r *TenantRepo) GetByID(ctx context.Context, id uint64) (*model.Tenant, error) {
	var t model.Tenant
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&t).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.New(apperr.CodeNotFound, "租户不存在")
	}
	if err != nil {
		return nil, apperr.Wrap(apperr.CodeInternal, "查询租户失败", err)
	}
	return &t, nil
}
