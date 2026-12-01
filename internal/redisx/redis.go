// Package redisx 封装 Redis 客户端。W1 只需要连接与 Ping；
// 去重集合（W3）、节流计数（W8）后续在这里加。
package redisx

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/ukaans/information-center-backend/internal/config"
)

type Client struct {
	*redis.Client
}

// Open 连接 Redis 并等待可用，与 MySQL 同样的重试策略。
func Open(ctx context.Context, cfg config.Redis) (*Client, error) {
	c := redis.NewClient(&redis.Options{
		Addr:         cfg.Addr,
		Password:     cfg.Password,
		DB:           cfg.DB,
		DialTimeout:  cfg.DialTimeout,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
	})

	retryCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	backoff := 300 * time.Millisecond
	for {
		if err := c.Ping(retryCtx).Err(); err == nil {
			return &Client{Client: c}, nil
		} else if retryCtx.Err() != nil {
			_ = c.Close()
			return nil, fmt.Errorf("redis not ready: %w", err)
		}
		select {
		case <-retryCtx.Done():
			_ = c.Close()
			return nil, fmt.Errorf("redis not ready after 30s")
		case <-time.After(backoff):
		}
		if backoff < 3*time.Second {
			backoff *= 2
		}
	}
}

// Ping 供 /readyz 使用。
func (c *Client) Ping(ctx context.Context) error { return c.Client.Ping(ctx).Err() }

// Close 关闭连接。
func (c *Client) Close() error { return c.Client.Close() }
