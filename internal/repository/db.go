// Package repository 是唯一允许出现 SQL / GORM 的地方。
package repository

import (
	"context"
	"fmt"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"github.com/ukaans/information-center-backend/internal/config"
)

// DB 包一层 gorm.DB，对外只暴露构造函数与 Ping，
// 业务代码拿不到 gorm.DB 全量 API，减少绕过 repo 层的可能。
type DB struct {
	*gorm.DB
}

// Open 连接 MySQL 并等待可用。compose 的 healthcheck 只是 compose 的能力，
// go run / k8s 场景没有它，所以服务内部必须自己重试。
func Open(ctx context.Context, cfg config.MySQL) (*DB, error) {
	gdb, err := gorm.Open(mysql.Open(cfg.DSN), &gorm.Config{
		Logger:  gormlogger.Default.LogMode(gormlogger.Warn),
		NowFunc: func() time.Time { return time.Now().UTC() },
	})
	if err != nil {
		return nil, fmt.Errorf("gorm open: %w", err)
	}

	sqlDB, err := gdb.DB()
	if err != nil {
		return nil, fmt.Errorf("get sql.DB: %w", err)
	}
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(cfg.ConnMaxLifetime)

	deadline := time.Now().Add(cfg.ConnectTimeout)
	backoff := 500 * time.Millisecond
	for {
		pingCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
		err = sqlDB.PingContext(pingCtx)
		cancel()
		if err == nil {
			return &DB{DB: gdb}, nil
		}
		if time.Now().After(deadline) || ctx.Err() != nil {
			_ = sqlDB.Close()
			return nil, fmt.Errorf("mysql not ready after %s: %w", cfg.ConnectTimeout, err)
		}
		select {
		case <-ctx.Done():
			_ = sqlDB.Close()
			return nil, ctx.Err()
		case <-time.After(backoff):
		}
		if backoff < 4*time.Second {
			backoff *= 2
		}
	}
}

// Ping 供 /readyz 使用。
func (d *DB) Ping(ctx context.Context) error {
	sqlDB, err := d.DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.PingContext(ctx)
}

// Close 关闭连接池。
func (d *DB) Close() error {
	sqlDB, err := d.DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}
