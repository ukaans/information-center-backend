// Package migrations 把 SQL 迁移文件编进二进制，
// 供 AUTO_MIGRATE=true 的本地开发启动路径使用，不依赖磁盘上的相对路径。
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
