package ttlcache

import (
	"testing"
	"time"
)

func TestSetGet(t *testing.T) {
	c := New(2, time.Minute, nil)
	c.Set("a", 1)
	if v, ok := c.Get("a"); !ok || v != 1 {
		t.Fatalf("got %v %v", v, ok)
	}
}

func TestEvictOldest(t *testing.T) {
	var evicted []string
	c := New(2, time.Minute, func(k string, _ any) { evicted = append(evicted, k) })
	c.Set("a", 1)
	c.Set("b", 2)
	c.Set("c", 3)
	if _, ok := c.Get("a"); ok {
		t.Fatal("a should be evicted")
	}
	if len(evicted) != 1 || evicted[0] != "a" {
		t.Fatalf("evicted = %v", evicted)
	}
}
