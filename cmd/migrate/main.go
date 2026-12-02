// Command migrate 是独立的迁移 CLI，用 golang-migrate 库实现。
// 之所以不用官方 migrate 镜像：镜像与业务代码同源，版本可控，且不依赖额外的公共镜像。
//
// 用法：
//
//	migrate -path ./migrations up
//	migrate -path ./migrations down 1
//	migrate -path ./migrations version
//
// DSN 优先级：-database 参数 > 环境变量 MYSQL_DSN。
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/mysql"
	_ "github.com/golang-migrate/migrate/v4/source/file"

	"github.com/ukaans/information-center-backend/internal/config"
)

func main() {
	// 本地直接 go run 时从 .env 取 MYSQL_DSN，不用先手工导出。
	config.LoadDotEnv()

	path := flag.String("path", "./migrations", "migrations 目录")
	dbURL := flag.String("database", "", "数据库连接串（mysql://user:pass@tcp(host:port)/db）")
	flag.Parse()

	args := flag.Args()
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "用法: migrate [-path dir] [-database dsn] up|down [n]|version|force <v>")
		os.Exit(2)
	}

	dsn, err := resolveDSN(*dbURL, os.Getenv("MYSQL_DSN"))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	m, err := migrate.New("file://"+*path, dsn)
	if err != nil {
		fmt.Fprintln(os.Stderr, "init migrate:", err)
		os.Exit(1)
	}
	defer func() { _, _ = m.Close() }()

	switch args[0] {
	case "up":
		err = m.Up()
	case "down":
		steps := 1
		if len(args) > 1 {
			if args[1] == "-all" || args[1] == "all" {
				err = m.Down()
				break
			}
			if _, e := fmt.Sscanf(args[1], "%d", &steps); e != nil {
				fmt.Fprintln(os.Stderr, "down 步数不合法:", args[1])
				os.Exit(2)
			}
		}
		err = m.Steps(-steps)
	case "version":
		v, dirty, e := m.Version()
		if errors.Is(e, migrate.ErrNilVersion) {
			fmt.Println("version: none")
			return
		}
		if e != nil {
			err = e
			break
		}
		fmt.Printf("version: %d dirty: %v\n", v, dirty)
		return
	case "force":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "force 需要版本号")
			os.Exit(2)
		}
		var v int
		if _, e := fmt.Sscanf(args[1], "%d", &v); e != nil {
			fmt.Fprintln(os.Stderr, "版本号不合法")
			os.Exit(2)
		}
		err = m.Force(v)
	default:
		fmt.Fprintln(os.Stderr, "未知命令:", args[0])
		os.Exit(2)
	}

	if errors.Is(err, migrate.ErrNoChange) {
		fmt.Println("no change")
		return
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "migrate failed:", err)
		os.Exit(1)
	}
	fmt.Println("done")
}

// resolveDSN 把 go-sql-driver 风格的 MYSQL_DSN 转成 migrate 需要的 URL。
func resolveDSN(flagURL, envDSN string) (string, error) {
	if flagURL != "" {
		return flagURL, nil
	}
	if envDSN == "" {
		return "", errors.New("缺少 -database 或 MYSQL_DSN")
	}
	// user:pass@tcp(host:port)/db?params  ->  mysql://user:pass@tcp(host:port)/db?params
	if strings.HasPrefix(envDSN, "mysql://") {
		return envDSN, nil
	}
	return "mysql://" + envDSN, nil
}
