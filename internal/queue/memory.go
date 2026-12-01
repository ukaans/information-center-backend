package queue

import (
	"context"
	"sync"
	"sync/atomic"
)

// Memory 是基于有界 channel 的进程内队列。
// 关闭语义：Close 后不再接受 Push；已入队的数据仍可被 Pop 消费，直到排空。
type Memory[T any] struct {
	ch       chan T
	closed   chan struct{}
	once     sync.Once
	isClosed atomic.Bool
}

func NewMemory[T any](capacity int) *Memory[T] {
	if capacity <= 0 {
		capacity = 1
	}
	return &Memory[T]{
		ch:     make(chan T, capacity),
		closed: make(chan struct{}),
	}
}

// Push 非阻塞。满或已关闭都立即返回错误，绝不阻塞调用方。
func (q *Memory[T]) Push(ctx context.Context, item T) error {
	if q.isClosed.Load() {
		return ErrClosed
	}
	select {
	case q.ch <- item:
		return nil
	default:
		return ErrFull
	}
}

// Pop 阻塞直到有数据、ctx 取消或队列关闭且排空。
func (q *Memory[T]) Pop(ctx context.Context) (T, error) {
	var zero T
	select {
	case item, ok := <-q.ch:
		if !ok {
			return zero, ErrClosed
		}
		return item, nil
	case <-ctx.Done():
		return zero, ctx.Err()
	}
}

// Ack 空操作：内存队列不重投。
func (q *Memory[T]) Ack(ctx context.Context, item T) error { return nil }

func (q *Memory[T]) Len() int { return len(q.ch) }
func (q *Memory[T]) Cap() int { return cap(q.ch) }

// Close 拒绝新入队，并关闭底层 channel。
// 约定：只有生产者全部停止后才调用 Close（bootstrap 保证这一点），
// 这样消费者读到 channel 关闭即代表"已排空"，Drain 才有确定终点。
func (q *Memory[T]) Close() error {
	q.once.Do(func() {
		q.isClosed.Store(true)
		close(q.closed)
		close(q.ch)
	})
	return nil
}

// Done 在 Close 后关闭。
func (q *Memory[T]) Done() <-chan struct{} { return q.closed }
