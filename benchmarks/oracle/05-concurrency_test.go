package ttlcache

import (
	"testing"
	"time"
)

func TestOracleCallbackReentrancyDeadlock(t *testing.T) {
	done := make(chan struct{})
	var c *Cache
	c = New(1, time.Minute, func(string, any) { _ = c.Len() })
	go func() {
		c.Set("a", 1)
		c.Set("b", 2) // evicts "a" -> onEvict -> c.Len() while c.mu held
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("BUG CONFIRMED: deadlock — onEvict calling Len() blocks forever (lock held during callback)")
	}
}

func TestOracleSlowCallbackBlocksOthers(t *testing.T) {
	c := New(1, time.Minute, func(string, any) { time.Sleep(300 * time.Millisecond) })
	c.Set("a", 1)
	go c.Set("b", 2)
	time.Sleep(20 * time.Millisecond)
	start := time.Now()
	c.Get("b")
	if d := time.Since(start); d > 150*time.Millisecond {
		t.Fatalf("BUG CONFIRMED: Get blocked %v while onEvict ran", d)
	}
}
