// Package queue 定义有界队列抽象。
// W1 只有 memory 实现；换成 Redis Stream 时接口不动。
package queue

import (
	"context"
	"errors"
)

// ErrFull 队列已满。调用方拿到它要打日志并走降级路径，不能阻塞等待。
var ErrFull = errors.New("queue full")

// ErrClosed 队列已关闭（正在优雅退出）。
var ErrClosed = errors.New("queue closed")

// Queue 是有界队列。Ack 语义留给 Redis Stream 实现，memory 实现里是空操作，
// 这样升级时接口和调用点都不用改。
type Queue[T any] interface {
	// Push 非阻塞入队。满了立刻返回 ErrFull。
	Push(ctx context.Context, item T) error
	// Pop 取一条。队列关闭且已排空时返回 ErrClosed。
	Pop(ctx context.Context) (T, error)
	// Ack 确认消费完成（有界内存实现为空操作）。
	Ack(ctx context.Context, item T) error
	// Len 当前水位，用于监控与背压判断。
	Len() int
	// Cap 容量上限。
	Cap() int
	// Close 拒绝新入队。
	Close() error
}
