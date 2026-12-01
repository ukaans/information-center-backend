package model

import "time"

// User 后台用户。超管不单独建表，靠 Role 区分。
type User struct {
	ID           uint64     `gorm:"column:id;primaryKey;autoIncrement"`
	TenantID     uint64     `gorm:"column:tenant_id;not null;uniqueIndex:uk_tenant_username,priority:1"`
	Username     string     `gorm:"column:username;size:64;not null;uniqueIndex:uk_tenant_username,priority:2"`
	PasswordHash string     `gorm:"column:password_hash;size:100;not null"`
	Role         string     `gorm:"column:role;size:16;not null;default:member"`
	Status       int8       `gorm:"column:status;not null;default:1"`
	LastLoginAt  *time.Time `gorm:"column:last_login_at"`
	CreatedAt    time.Time  `gorm:"column:created_at"`
	UpdatedAt    time.Time  `gorm:"column:updated_at"`
}

func (User) TableName() string { return "users" }

const (
	UserStatusDisabled int8 = 0
	UserStatusEnabled  int8 = 1

	RoleSuperAdmin  = "super_admin"
	RoleTenantAdmin = "tenant_admin"
	RoleMember      = "member"
)
