package model

import "time"

// Rule 告警规则。条件树存 JSON：整取整存，不被单独查询。
// 不存"命中后动作"——渠道归租户配置，模板归全局配置，节流归运行时状态。
type Rule struct {
	ID          uint64     `gorm:"column:id;primaryKey;autoIncrement"`
	TenantID    uint64     `gorm:"column:tenant_id;not null"`
	Name        string     `gorm:"column:name;size:128;not null"`
	Description string     `gorm:"column:description;size:512;not null;default:''"`
	Enabled     bool       `gorm:"column:enabled;not null;default:true"`
	Priority    int        `gorm:"column:priority;not null;default:100"`
	MatchMode   string     `gorm:"column:match_mode;size:8;not null;default:AND"`
	Conditions  string     `gorm:"column:conditions;type:json;not null"`
	Severity    string     `gorm:"column:severity;size:16;not null;default:warning"`
	Version     int        `gorm:"column:version;not null;default:1"`
	CreatedAt   time.Time  `gorm:"column:created_at"`
	UpdatedAt   time.Time  `gorm:"column:updated_at"`
	DeletedAt   *time.Time `gorm:"column:deleted_at;index"`
}

func (Rule) TableName() string { return "rules" }

// 紧急度
const (
	SeverityCritical = "critical"
	SeverityWarning  = "warning"
	SeverityInfo     = "info"
)
