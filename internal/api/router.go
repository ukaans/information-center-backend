// Package api 负责路由分组与中间件挂载，不含业务逻辑。
package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	authapi "github.com/ukaans/information-center-backend/internal/api/admin/auth"
	"github.com/ukaans/information-center-backend/internal/api/health"
	"github.com/ukaans/information-center-backend/internal/middleware"
	"github.com/ukaans/information-center-backend/internal/platform/apperr"
	"github.com/ukaans/information-center-backend/internal/platform/response"
	"github.com/ukaans/information-center-backend/internal/service/auth"
)

type Options struct {
	Mode         string // gin.DebugMode / ReleaseMode
	IsDev        bool
	AllowOrigins []string
	Tokens       *auth.TokenIssuer
	RateLimiter  *middleware.RateLimit
	Health       *health.Handler
	AuthAPI      *authapi.Handler
}

// New 构建 engine。分组刻意分开：
//   - /health /readyz：裸路由，不套任何中间件
//   - /api/v1/admin：RequestID → Recover → AccessLog → Auth → Tenant → 统一响应
//   - /api/v1/ingest：薄链路，不做统一包装（QPS 高，包一层纯属浪费）
func New(opt Options) *gin.Engine {
	gin.SetMode(opt.Mode)
	r := gin.New()
	r.Use(middleware.RequestID(), middleware.Recover())

	if opt.IsDev {
		r.Use(middleware.CORS(opt.AllowOrigins))
	}

	r.GET("/health", opt.Health.Health)
	r.GET("/readyz", opt.Health.Ready)

	v1 := r.Group("/api/v1")

	// ---------- 后台 ----------
	admin := v1.Group("/admin")
	admin.Use(middleware.AccessLog())

	// 免鉴权组：只有登录
	admin.POST("/auth/login", opt.AuthAPI.Login)

	// 鉴权组
	authed := admin.Group("")
	authed.Use(middleware.Auth(opt.Tokens), middleware.Tenant())
	{
		authed.GET("/auth/me", opt.AuthAPI.Me)
	}

	// ---------- 接入端 ----------
	// W2 起在这里挂 ingest：/events /events/batch /ws
	ingest := v1.Group("/ingest")
	ingest.Use(opt.RateLimiter.Middleware())
	{
		ingest.GET("/ping", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"service": "ingest", "ready": false})
		})
	}

	r.NoRoute(func(c *gin.Context) {
		response.Fail(c, apperr.New(apperr.CodeNotFound, "接口不存在"))
	})

	return r
}
