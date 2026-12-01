package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

// Config 是全量配置。所有字段默认值在 Load 中给出，
// 环境变量覆盖默认值，缺必填项直接返回 error（不降级启动）。
type Config struct {
	App   App
	HTTP  HTTP
	MySQL MySQL
	Redis Redis
	Queue Queue
	JWT   JWT
	Log   Log
}

type App struct {
	Env         string // dev / prod
	AutoMigrate bool   // 兜底开关，生产应为 false
}

type HTTP struct {
	Addr            string
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	ShutdownTimeout time.Duration
	AllowOrigins    []string
}

type MySQL struct {
	DSN             string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
	ConnectTimeout  time.Duration
}

type Redis struct {
	Addr         string
	Password     string
	DB           int
	DialTimeout  time.Duration
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
}

type Queue struct {
	// 分析队列容量（W1 只定容量，不接消费者）
	AnalyzeCapacity int
	// 告警队列容量
	AlertCapacity int
}

type JWT struct {
	Secret string
	Issuer string
	TTL    time.Duration
}

type Log struct {
	Level  string
	Format string // json / console
}

// Load 从环境变量读取配置。必填项缺失时返回 error。
func Load() (*Config, error) {
	cfg := &Config{
		App: App{
			Env:         env("APP_ENV", "dev"),
			AutoMigrate: envBool("AUTO_MIGRATE", false),
		},
		HTTP: HTTP{
			Addr:            env("HTTP_ADDR", ":8080"),
			ReadTimeout:     envDur("HTTP_READ_TIMEOUT", 15*time.Second),
			WriteTimeout:    envDur("HTTP_WRITE_TIMEOUT", 30*time.Second),
			ShutdownTimeout: envDur("HTTP_SHUTDOWN_TIMEOUT", 10*time.Second),
			AllowOrigins:    envList("HTTP_ALLOW_ORIGINS", []string{"http://localhost:5173"}),
		},
		MySQL: MySQL{
			DSN:             env("MYSQL_DSN", ""),
			MaxOpenConns:    envInt("MYSQL_MAX_OPEN_CONNS", 50),
			MaxIdleConns:    envInt("MYSQL_MAX_IDLE_CONNS", 10),
			ConnMaxLifetime: envDur("MYSQL_CONN_MAX_LIFETIME", 30*time.Minute),
			ConnectTimeout:  envDur("MYSQL_CONNECT_TIMEOUT", 30*time.Second),
		},
		Redis: Redis{
			Addr:         env("REDIS_ADDR", ""),
			Password:     env("REDIS_PASSWORD", ""),
			DB:           envInt("REDIS_DB", 0),
			DialTimeout:  envDur("REDIS_DIAL_TIMEOUT", 5*time.Second),
			ReadTimeout:  envDur("REDIS_READ_TIMEOUT", 3*time.Second),
			WriteTimeout: envDur("REDIS_WRITE_TIMEOUT", 3*time.Second),
		},
		Queue: Queue{
			AnalyzeCapacity: envInt("QUEUE_ANALYZE_CAPACITY", 2000),
			AlertCapacity:   envInt("QUEUE_ALERT_CAPACITY", 500),
		},
		JWT: JWT{
			Secret: env("JWT_SECRET", ""),
			Issuer: env("JWT_ISSUER", "information-center"),
			TTL:    envDur("JWT_TTL", 12*time.Hour),
		},
		Log: Log{
			Level:  env("LOG_LEVEL", "info"),
			Format: env("LOG_FORMAT", "json"),
		},
	}

	if err := cfg.validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

func (c *Config) validate() error {
	if c.MySQL.DSN == "" {
		return fmt.Errorf("missing required env: MYSQL_DSN")
	}
	if c.Redis.Addr == "" {
		return fmt.Errorf("missing required env: REDIS_ADDR")
	}
	if c.JWT.Secret == "" {
		return fmt.Errorf("missing required env: JWT_SECRET")
	}
	if len(c.JWT.Secret) < 16 {
		return fmt.Errorf("JWT_SECRET too short (min 16 chars)")
	}
	if c.Queue.AnalyzeCapacity <= 0 || c.Queue.AlertCapacity <= 0 {
		return fmt.Errorf("queue capacity must be positive")
	}
	switch c.Log.Level {
	case "debug", "info", "warn", "error":
	default:
		return fmt.Errorf("invalid LOG_LEVEL: %s", c.Log.Level)
	}
	return nil
}

func (c *Config) IsDev() bool { return c.App.Env == "dev" }

// ---------------- env helpers ----------------

func env(key, def string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return def
}

func envInt(key string, def int) int {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}

func envBool(key string, def bool) bool {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			return b
		}
	}
	return def
}

func envDur(key string, def time.Duration) time.Duration {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return def
}

func envList(key string, def []string) []string {
	v, ok := os.LookupEnv(key)
	if !ok || v == "" {
		return def
	}
	out := make([]string, 0, 4)
	start := 0
	for i := 0; i <= len(v); i++ {
		if i == len(v) || v[i] == ',' {
			item := v[start:i]
			if item != "" {
				out = append(out, item)
			}
			start = i + 1
		}
	}
	return out
}
