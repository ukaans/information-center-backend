package logger

import (
	"context"
	"os"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type ctxKey struct{}

var global = zap.NewNop()

// Init 初始化全局 logger。cfg.Format=console 时用于本地调试。
func Init(level, format, service, env string) error {
	lv := zap.NewAtomicLevel()
	if err := lv.UnmarshalText([]byte(level)); err != nil {
		return err
	}

	encCfg := zap.NewProductionEncoderConfig()
	encCfg.TimeKey = "ts"
	encCfg.EncodeTime = zapcore.ISO8601TimeEncoder
	encCfg.EncodeLevel = zapcore.LowercaseLevelEncoder

	var enc zapcore.Encoder
	if format == "console" {
		encCfg.EncodeLevel = zapcore.CapitalColorLevelEncoder
		enc = zapcore.NewConsoleEncoder(encCfg)
	} else {
		enc = zapcore.NewJSONEncoder(encCfg)
	}

	core := zapcore.NewCore(enc, zapcore.Lock(os.Stdout), lv)
	global = zap.New(core,
		zap.AddCaller(),
		zap.AddStacktrace(zapcore.ErrorLevel),
		zap.Fields(zap.String("service", service), zap.String("env", env)),
	)
	return nil
}

// L 返回全局 logger。
func L() *zap.Logger { return global }

// Sync 刷盘。Windows/容器下 stdout 刷盘报错是常态，忽略即可。
func Sync() { _ = global.Sync() }

// WithContext 把 logger（带 request_id / tenant_id）绑到 ctx 上。
func WithContext(ctx context.Context, l *zap.Logger) context.Context {
	return context.WithValue(ctx, ctxKey{}, l)
}

// FromCtx 取 ctx 上的 logger；没有就返回全局的。
func FromCtx(ctx context.Context) *zap.Logger {
	if ctx == nil {
		return global
	}
	if l, ok := ctx.Value(ctxKey{}).(*zap.Logger); ok && l != nil {
		return l
	}
	return global
}

// Slow 用于给日志加个耗时字段。
func Slow(start time.Time) zap.Field {
	return zap.Duration("cost", time.Since(start))
}
