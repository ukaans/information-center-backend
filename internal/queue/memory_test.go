package queue

import (
	"context"
	"errors"
	"testing"
)

func TestPushPopAndFull(t *testing.T) {
	q := NewMemory[int](2)
	ctx := context.Background()

	if err := q.Push(ctx, 1); err != nil {
		t.Fatal(err)
	}
	if err := q.Push(ctx, 2); err != nil {
		t.Fatal(err)
	}
	// 满了必须立刻返回 ErrFull，而不是阻塞
	if err := q.Push(ctx, 3); !errors.Is(err, ErrFull) {
		t.Fatalf("期望 ErrFull，实际 %v", err)
	}
	if q.Len() != 2 || q.Cap() != 2 {
		t.Fatalf("水位不符: %d/%d", q.Len(), q.Cap())
	}

	v, err := q.Pop(ctx)
	if err != nil || v != 1 {
		t.Fatalf("Pop: %v %v", v, err)
	}
}

func TestCloseDrainsThenClosed(t *testing.T) {
	q := NewMemory[int](4)
	ctx := context.Background()
	_ = q.Push(ctx, 1)
	_ = q.Push(ctx, 2)
	_ = q.Close()

	if err := q.Push(ctx, 3); !errors.Is(err, ErrClosed) {
		t.Fatalf("关闭后 Push 应返回 ErrClosed，实际 %v", err)
	}
	// 已入队的数据仍可消费
	if v, err := q.Pop(ctx); err != nil || v != 1 {
		t.Fatalf("Pop1: %v %v", v, err)
	}
	if v, err := q.Pop(ctx); err != nil || v != 2 {
		t.Fatalf("Pop2: %v %v", v, err)
	}
	// 排空后读到 ErrClosed
	if _, err := q.Pop(ctx); !errors.Is(err, ErrClosed) {
		t.Fatalf("排空后应 ErrClosed，实际 %v", err)
	}
}
