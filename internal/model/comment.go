package model

import "time"

// Comment 一条玩家发言及其分析结果。
type Comment struct {
	ID             uint64     `gorm:"column:id;primaryKey;autoIncrement"`
	TenantID       uint64     `gorm:"column:tenant_id;not null"`
	Platform       string     `gorm:"column:platform;size:32;not null"`
	ExternalID     string     `gorm:"column:external_id;size:128;not null;default:''"`
	AuthorID       string     `gorm:"column:author_id;size:128;not null;default:''"`
	AuthorName     string     `gorm:"column:author_name;size:128;not null;default:''"`
	Body           string     `gorm:"column:body;type:text;not null"`
	BodyHash       string     `gorm:"column:body_hash;size:64;not null"`
	DedupKey       string     `gorm:"column:dedup_key;size:64;not null"`
	PublishAt      time.Time  `gorm:"column:publish_at;not null"`
	IngestedAt     time.Time  `gorm:"column:ingested_at;not null"`
	Sentiment      string     `gorm:"column:sentiment;size:16;not null;default:unknown"`
	SentimentScore *float64   `gorm:"column:sentiment_score;type:decimal(4,3)"`
	Tags           string     `gorm:"column:tags;type:json"`
	Interactions   string     `gorm:"column:interactions;type:json"`
	AnalyzeStatus  string     `gorm:"column:analyze_status;size:16;not null;default:pending"`
	AnalyzeError   string     `gorm:"column:analyze_error;size:512;not null;default:''"`
	AnalyzedAt     *time.Time `gorm:"column:analyzed_at"`
	RawPayload     string     `gorm:"column:raw_payload;type:json"`
	CreatedAt      time.Time  `gorm:"column:created_at"`
	UpdatedAt      time.Time  `gorm:"column:updated_at"`
}

func (Comment) TableName() string { return "comments" }

// 情感取值
const (
	SentimentPositive = "positive"
	SentimentNeutral  = "neutral"
	SentimentNegative = "negative"
	SentimentUnknown  = "unknown"
)

// 分析状态
const (
	AnalyzePending = "pending"
	AnalyzeDone    = "done"
	AnalyzeFailed  = "failed"
	AnalyzeSkipped = "skipped"
)
