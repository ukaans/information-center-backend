package model

import "time"

// Alert 告警记录（outbox）。先落库成 pending，再由 worker 领走发送。
type Alert struct {
	ID          uint64     `gorm:"column:id;primaryKey;autoIncrement"`
	TenantID    uint64     `gorm:"column:tenant_id;not null"`
	RuleID      uint64     `gorm:"column:rule_id;not null"`
	CommentID   uint64     `gorm:"column:comment_id;not null"`
	RuleName    string     `gorm:"column:rule_name;size:128;not null;default:''"`
	Channel     string     `gorm:"column:channel;size:32;not null;default:feishu"`
	Status      string     `gorm:"column:status;size:16;not null;default:pending"`
	Attempts    int        `gorm:"column:attempts;not null;default:0"`
	MaxAttempts int        `gorm:"column:max_attempts;not null;default:5"`
	NextRetryAt *time.Time `gorm:"column:next_retry_at"`
	LastError   string     `gorm:"column:last_error;size:512;not null;default:''"`
	Payload     string     `gorm:"column:payload;type:json"`
	SentAt      *time.Time `gorm:"column:sent_at"`
	CreatedAt   time.Time  `gorm:"column:created_at"`
	UpdatedAt   time.Time  `gorm:"column:updated_at"`
}

func (Alert) TableName() string { return "alerts" }

// 告警状态
const (
	AlertPending = "pending"
	AlertSending = "sending"
	AlertSent    = "sent"
	AlertFailed  = "failed"
	AlertDropped = "dropped"
)
