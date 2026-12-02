package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"go.uber.org/zap"

	"github.com/ukaans/information-center-backend/internal/api"
	authapi "github.com/ukaans/information-center-backend/internal/api/admin/auth"
	"github.com/ukaans/information-center-backend/internal/api/health"
	"github.com/ukaans/information-center-backend/internal/config"
	"github.com/ukaans/information-center-backend/internal/middleware"
	"github.com/ukaans/information-center-backend/internal/platform/logger"
	"github.com/ukaans/information-center-backend/internal/queue"
	"github.com/ukaans/information-center-backend/internal/redisx"
	"github.com/ukaans/information-center-backend/internal/repository"
	"github.com/ukaans/information-center-backend/internal/service/auth"
)

const serviceName = "information-center"

// Run 是唯一的启动入口。返回错误即代表进程应退出（非 0）。
//
// 启动顺序（顺序不是随意的）：
//  1. config       缺配置直接退出，不降级
//  2. logger       之后所有日志都带 service/env
//  3. mysql        Ping 通过才继续
//  4. redis        Ping 通过才继续
//  4b. migrate     AUTO_MIGRATE=true 时执行内嵌迁移（仅本地开发）
//  5. repository / queue / service 纯构造
//  6. worker       消费者必须早于 HTTP 生产者启动
//  7. http         此时 /health 可用，/readyz 仍 503
//  8. ready=true   worker + 依赖全就绪后才放行 readiness
//  9. 阻塞等信号，收到后反序优雅关闭
func Run(ctx context.Context) error {
	// 1. config
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	// 2. logger
	if err := logger.Init(cfg.Log.Level, cfg.Log.Format, serviceName, cfg.App.Env); err != nil {
		return fmt.Errorf("init logger: %w", err)
	}
	log := logger.L()
	// zap 字段里已有 env，logger 再带上会重复，这里只在启动行保留 addr 等额外信息

	defer logger.Sync()

	log.Info("bootstrap start",
		zap.String("addr", cfg.HTTP.Addr),
		zap.Bool("auto_migrate", cfg.App.AutoMigrate),
	)

	// 3. mysql
	db, err := repository.Open(ctx, cfg.MySQL)
	if err != nil {
		return fmt.Errorf("open mysql: %w", err)
	}
	log.Info("mysql connected")

	// 4. redis
	rdb, err := redisx.Open(ctx, cfg.Redis)
	if err != nil {
		_ = db.Close()
		return fmt.Errorf("open redis: %w", err)
	}
	log.Info("redis connected")

	// 4b. 自动迁移（仅本地开发：AUTO_MIGRATE=true），生产交给 migrate 容器
	if cfg.App.AutoMigrate {
		if err := autoMigrate(cfg.MySQL.DSN, log); err != nil {
			_ = rdb.Close()
			_ = db.Close()
			return fmt.Errorf("auto migrate: %w", err)
		}
	}

	// 5. 装配
	deps := &Deps{
		Cfg:          cfg,
		DB:           db,
		Redis:        rdb,
		TenantRepo:   repository.NewTenantRepo(db.DB),
		UserRepo:     repository.NewUserRepo(db.DB),
		Tokens:       auth.NewTokenIssuer(cfg.JWT),
		AnalyzeQueue: queue.NewMemory[AnalyzeJob](cfg.Queue.AnalyzeCapacity),
		AlertQueue:   queue.NewMemory[AlertJob](cfg.Queue.AlertCapacity),
	}
	deps.Auth = auth.NewService(deps.TenantRepo, deps.UserRepo, deps.Tokens)
	log.Info("deps assembled",
		zap.Int("analyze_queue_cap", cfg.Queue.AnalyzeCapacity),
		zap.Int("alert_queue_cap", cfg.Queue.AlertCapacity),
	)

	// 6. worker（W1 没有真正的消费者，只置位；W3 起在这里 Start）
	deps.Ready.Store(true)
	log.Info("workers marked ready")

	// 7. http
	engine := api.New(api.Options{
		Mode:         ginMode(cfg),
		IsDev:        cfg.IsDev(),
		AllowOrigins: cfg.HTTP.AllowOrigins,
		Tokens:       deps.Tokens,
		RateLimiter:  middleware.NewRateLimit(20, 40),
		Health:       health.New(db.Ping, rdb.Ping, &deps.Ready),
		AuthAPI:      authapi.New(deps.Auth),
	})

	srv := &http.Server{
		Addr:              cfg.HTTP.Addr,
		Handler:           engine,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       cfg.HTTP.ReadTimeout,
		WriteTimeout:      cfg.HTTP.WriteTimeout,
		IdleTimeout:       60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Info("http listening", zap.String("addr", cfg.HTTP.Addr))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	// 9. 等信号或监听错误
	select {
	case err := <-errCh:
		return fmt.Errorf("http server: %w", err)
	case <-ctx.Done():
		log.Info("shutdown signal received")
	}

	return shutdown(context.Background(), deps, srv, log)
}
