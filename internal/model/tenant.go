package model

import "time"

// Tenant 租户。本项目用行级隔离：所有业务表带 tenant_id。
type Tenant struct {
	ID        uint64    `gorm:"column:id;primaryKey;autoIncrement"`
	Code      string    `gorm:"column:code;size:64;not null;uniqueIndex:uk_code"`
	Name      string    `gorm:"column:name;size:128;not null"`
	Status    int8      `gorm:"column:status;not null;default:1"`
	Timezone  string    `gorm:"column:timezone;size:64;not null;default:'Asia/Shanghai'"`
	CreatedAt time.Time `gorm:"column:created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at"`
}

func (Tenant) TableName() string { return "tenants" }

// Tenant 状态
const (
	TenantStatusDisabled int8 = 0
	TenantStatusEnabled  int8 = 1
)
