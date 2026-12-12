package ttlcache

import (
	"sync"
	"time"
)

type entry struct {
	value   any
	expires time.Time
}

type Cache struct {
	mu         sync.Mutex
	maxEntries int
	ttl        time.Duration
	onEvict    func(key string, value any)
	items      map[string]entry
	order      []string
	now        func() time.Time
}

func New(maxEntries int, ttl time.Duration, onEvict func(key string, value any)) *Cache {
	return &Cache{
		maxEntries: maxEntries,
		ttl:        ttl,
		onEvict:    onEvict,
		items:      make(map[string]entry),
		now:        time.Now,
	}
}

func (c *Cache) removeLocked(key string) {
	e, ok := c.items[key]
	if !ok {
		return
	}
	delete(c.items, key)
	for i, k := range c.order {
		if k == key {
			c.order = append(c.order[:i], c.order[i+1:]...)
			break
		}
	}
	if c.onEvict != nil {
		c.onEvict(key, e.value)
	}
}

func (c *Cache) Set(key string, value any) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if _, ok := c.items[key]; ok {
		c.removeLocked(key)
	}
	for len(c.order) >= c.maxEntries && len(c.order) > 0 {
		c.removeLocked(c.order[0])
	}
	c.items[key] = entry{value: value, expires: c.now().Add(c.ttl)}
	c.order = append(c.order, key)
}

func (c *Cache) Get(key string) (any, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	e, ok := c.items[key]
	if !ok {
		return nil, false
	}
	if c.now().After(e.expires) {
		c.removeLocked(key)
		return nil, false
	}
	return e.value, true
}

func (c *Cache) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.items)
}
