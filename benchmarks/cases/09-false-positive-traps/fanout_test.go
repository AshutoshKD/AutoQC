package fanout

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestMapSuccess(t *testing.T) {
	in := []string{"a", "bb", "ccc", "bb"}
	got, err := Map(context.Background(), in, 2, func(_ context.Context, s string) (int, error) {
		return len(s), nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 || got["ccc"] != 3 || got["a"] != 1 {
		t.Fatalf("got %v", got)
	}
}

func TestMapEmpty(t *testing.T) {
	got, err := Map(context.Background(), nil, 0, func(context.Context, string) (int, error) { return 0, nil })
	if err != nil || got == nil || len(got) != 0 {
		t.Fatalf("got %v, %v", got, err)
	}
}

func TestMapBoundedConcurrency(t *testing.T) {
	var cur, peak atomic.Int32
	in := strings.Split(strings.Repeat("x,", 50), ",")
	_, err := Map(context.Background(), in, 3, func(context.Context, string) (int, error) {
		n := cur.Add(1)
		for {
			p := peak.Load()
			if n <= p || peak.CompareAndSwap(p, n) {
				break
			}
		}
		time.Sleep(time.Millisecond)
		cur.Add(-1)
		return 1, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if peak.Load() > 3 {
		t.Fatalf("peak concurrency %d > 3", peak.Load())
	}
}

func TestMapFirstErrorCancels(t *testing.T) {
	boom := errors.New("boom")
	var calls atomic.Int32
	in := strings.Split(strings.Repeat("x,", 100), ",")
	_, err := Map(context.Background(), in, 1, func(ctx context.Context, s string) (int, error) {
		if calls.Add(1) == 1 {
			return 0, boom
		}
		return 0, ctx.Err()
	})
	if !errors.Is(err, boom) {
		t.Fatalf("err = %v, want boom", err)
	}
	if calls.Load() > 2 {
		t.Fatalf("%d calls after error; expected cancellation to stop work", calls.Load())
	}
}

func TestMapParentCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := Map(ctx, []string{"a"}, 1, func(context.Context, string) (int, error) { return 1, nil })
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v", err)
	}
}
