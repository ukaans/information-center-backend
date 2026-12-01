// Command server 是唯一的常驻进程。这里只做三件事：
// 准备信号 context、调用 bootstrap、按结果退出。
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/ukaans/information-center-backend/internal/bootstrap"
	"github.com/ukaans/information-center-backend/internal/platform/logger"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := bootstrap.Run(ctx); err != nil {
		logger.L().Error("server exited with error: " + err.Error())
		logger.Sync()
		os.Exit(1)
	}
}
