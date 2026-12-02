package bootstrap

import (
	"errors"
	"fmt"
	"strings"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/mysql" // 注册 mysql:// 驱动
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"go.uber.org/zap"

	"github.com/ukaans/information-center-backend/migrations"
)

// autoMigrate 用编进二进制的 migrations/*.sql 执行全量迁移，只在 AUTO_MIGRATE=true 时调用。
//
// 常规环境仍由 migrate 容器统一执行：多实例并发启动时自动迁移会抢锁。
// 这个开关只服务于「IDE 点运行 / go run」的单机开发场景。
func autoMigrate(dsn string, log *zap.Logger) error {
	src, err := iofs.New(migrations.FS, ".")
	if err != nil {
		return fmt.Errorf("open embedded migrations: %w", err)
	}

	url := normalizeMigrateDSN(dsn)

	m, err := migrate.NewWithSourceInstance("iofs", src, url)
	if err != nil {
		return fmt.Errorf("init migrate: %w", err)
	}
	defer func() { _, _ = m.Close() }()

	if err := m.Up(); err != nil {
		if errors.Is(err, migrate.ErrNoChange) {
			log.Info("auto migrate: no change")
			return nil
		}
		return fmt.Errorf("migrate up: %w", err)
	}

	v, dirty, err := m.Version()
	if err != nil {
		log.Info("auto migrate done")
		return nil
	}
	log.Info("auto migrate done", zap.Uint("version", v), zap.Bool("dirty", dirty))
	return nil
}

// normalizeMigrateDSN 把 go-sql-driver 风格 DSN 转成 migrate 需要的 URL，
// 并补上 multiStatements=true：单个迁移文件里有多条 DDL，驱动需要它才能整段执行。
func normalizeMigrateDSN(dsn string) string {
	url := dsn
	if !strings.HasPrefix(url, "mysql://") {
		url = "mysql://" + url
	}
	if strings.Contains(url, "multiStatements=") {
		return url
	}
	if strings.Contains(url, "?") {
		return url + "&multiStatements=true"
	}
	return url + "?multiStatements=true"
}
