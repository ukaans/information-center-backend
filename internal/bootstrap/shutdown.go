package bootstrap

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/ukaans/information-center-backend/internal/config"
)

// shutdown 是启动流程的逆序。每步都有超时，不无限等——
// 容器 stop 到 SIGKILL 只有 10s，等太久日志反而来不及写。
func shutdown(ctx context.Context, deps *Deps, srv *http.Server, log *zap.Logger) error {
	// 1. 先摘流量：/readyz 立刻 503，不再有新的转发进来
	deps.Ready.Store(false)
	log.Info("readiness off, draining http")

	// 2. 停止接新请求，等在途请求跑完
	shutdownCtx, cancel := context.WithTimeout(ctx, deps.Cfg.HTTP.ShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Warn("http shutdown incomplete", zap.Error(err))
	} else {
		log.Info("http server stopped")
	}

	// 3. 关闭队列：拒绝新入队（W3/W7 起还要先停消费者再 close）
	_ = deps.AnalyzeQueue.Close()
	_ = deps.AlertQueue.Close()
	log.Info("queues closed",
		zap.Int("analyze_left", deps.AnalyzeQueue.Len()),
		zap.Int("alert_left", deps.AlertQueue.Len()),
	)

	// 4. 关闭外部连接
	if err := deps.Redis.Close(); err != nil {
		log.Warn("redis close", zap.Error(err))
	} else {
		log.Info("redis closed")
	}
	if err := deps.DB.Close(); err != nil {
		log.Warn("mysql close", zap.Error(err))
	} else {
		log.Info("mysql closed")
	}

	log.Info("bye")
	return nil
}

// ginMode 由 env 决定：dev 用 debug（打印路由表），其余 release。
func ginMode(cfg *config.Config) string {
	if cfg.IsDev() {
		return gin.DebugMode
	}
	return gin.ReleaseMode
}
