// Package health 提供 liveness / readiness 两个探针。
// liveness 不查依赖（依赖挂了不该杀进程）；readiness 查依赖（没准备好就不接流量）。
package health

import (
	"context"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/gin-gonic/gin"
)

// Handler 只依赖最小接口，方便测试时替换。
type Handler struct {
	PingDB    func(ctx context.Context) error
	PingRedis func(ctx context.Context) error
	readyFlag *atomic.Bool
	started   time.Time
}

func New(pingDB, pingRedis func(ctx context.Context) error, ready *atomic.Bool) *Handler {
	return &Handler{PingDB: pingDB, PingRedis: pingRedis, readyFlag: ready, started: time.Now()}
}

type checkResult struct {
	OK    bool   `json:"ok"`
	Error string `json:"error,omitempty"`
}

// Health liveness。
func (h *Handler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
		"uptime": time.Since(h.started).Round(time.Second).String(),
	})
}

// Ready readiness：DB + Redis + worker 全就绪才 200。
func (h *Handler) Ready(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	checks := make(map[string]checkResult, 3)
	allOK := true
	record := func(name string, err error) {
		if err != nil {
			checks[name] = checkResult{OK: false, Error: err.Error()}
			allOK = false
			return
		}
		checks[name] = checkResult{OK: true}
	}

	record("mysql", h.PingDB(ctx))
	record("redis", h.PingRedis(ctx))
	if h.readyFlag != nil && h.readyFlag.Load() {
		checks["worker"] = checkResult{OK: true}
	} else {
		checks["worker"] = checkResult{OK: false, Error: "workers not started"}
		allOK = false
	}

	status, name := http.StatusOK, "ok"
	if !allOK {
		status, name = http.StatusServiceUnavailable, "degraded"
	}
	c.JSON(status, gin.H{
		"status": name,
		"checks": checks,
		"uptime": time.Since(h.started).Round(time.Second).String(),
	})
}
