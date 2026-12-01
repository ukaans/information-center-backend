// Package bootstrap 是唯一"知道所有模块"的地方：装配依赖、定义启动与关闭顺序。
// 其它包都不允许 import 本包。
package bootstrap

import (
	"sync/atomic"

	"github.com/ukaans/information-center-backend/internal/config"
	"github.com/ukaans/information-center-backend/internal/queue"
	"github.com/ukaans/information-center-backend/internal/redisx"
	"github.com/ukaans/information-center-backend/internal/repository"
	"github.com/ukaans/information-center-backend/internal/service/auth"
)

// Deps 显式持有全部依赖，避免各层自己 New 造成隐式耦合。
type Deps struct {
	Cfg *config.Config

	DB    *repository.DB
	Redis *redisx.Client

	TenantRepo *repository.TenantRepo
	UserRepo   *repository.UserRepo

	Tokens *auth.TokenIssuer
	Auth   *auth.Service

	// 队列：W1 只创建，不接消费者。W3/W7 把消费逻辑挂上去即可。
	AnalyzeQueue queue.Queue[AnalyzeJob]
	AlertQueue   queue.Queue[AlertJob]

	// Ready 在 worker 全部启动后由 bootstrap 置为 true，/readyz 据此返回 503 或 200。
	Ready atomic.Bool
}

// AnalyzeJob 分析队列元素。字段在 W3 定型，这里先给出最小形态。
type AnalyzeJob struct {
	TenantID  uint64
	Platform  string
	RequestID string
	Payload   []byte
}

// AlertJob 告警队列元素。W7 起消费。
type AlertJob struct {
	TenantID  uint64
	AlertID   uint64
	RequestID string
}
