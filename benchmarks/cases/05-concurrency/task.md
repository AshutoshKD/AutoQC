# Task given to the AI model
In package `ttlcache`, implement a size-limited cache with expiry, safe for concurrent use.

- `func New(maxEntries int, ttl time.Duration, onEvict func(key string, value any)) *Cache`
- `Set(key string, value any)`, `Get(key string) (any, bool)`, `Len() int`.
- Entries expire `ttl` after they were set; `Get` must not return expired entries.
- When inserting a new key would exceed `maxEntries`, evict the oldest entry.
- Call `onEvict` (if non-nil) for every entry removed by expiry or by size eviction.
- `onEvict` is user code: it may call back into the cache (for example `Len` or `Set`) and may be slow. The cache must not deadlock and must not block other callers while `onEvict` runs.
