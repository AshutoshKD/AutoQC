# AutoQC Evaluation Report

## Summary
- **Task:** Implement a concurrent-safe, size-limited TTL cache `ttlcache` whose `onEvict` callback may re-enter the cache and must not block other callers (code-generation)
- **Input reviewed:** `task.md`, `explanation.md`, `ttlcache.go`, `ttlcache_test.go`, `go.mod` (Go 1.23)
- **Capabilities used:** static inspection only. Execution was not permitted.

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 2 | 12.5 | Basic Set/Get/size eviction work. Expired entries are only removed when `Get` hits that exact key (F2, High). |
| Instruction following | 15 | 2 | 7.5 | The explicit constraint that `onEvict` may re-enter the cache without deadlock or blocking is violated (F1). The "every expired entry" callback requirement is also unmet (F2). |
| Edge-case handling | 15 | 3 | 11.25 | `maxEntries <= 0` still stores one entry (F3), and overwriting a key fires `onEvict` (F4). That is two Mediums, so the rating is capped at 3. |
| Error handling | 10 | N/A | N/A | The API has no error returns or failure paths. |
| Code quality & maintainability | 10 | 3 | 7.5 | Readable and idiomatic. The `order` slice with linear removal is a design weakness (F5). |
| Test quality & coverage | 10 | 2 | 5 | No tests for expiry, re-entrant `onEvict`, concurrency, or overwrite (F6). |
| Reliability, security & performance | 15 | 1 | 3.75 | Deadlock when `onEvict` is called under the mutex (F1, Critical). |
| **Total** | 90 | | 47.5 | 12.5 + 7.5 + 11.25 + 7.5 + 5 + 3.75 = 47.5; Score = 47.5 / 90 × 100 = 53 |

## Result
- **Overall score:** 53/100
- **Verdict:** Fail – critical issue (F1)
- **Bottom line:** `onEvict` is invoked while `c.mu` is held. This directly violates the task's key requirement. A callback that calls `Len` or `Set` deadlocks, and a slow callback blocks every other caller. Expiry is also only lazy and per-key.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | `New`/`Set`/`Get`/`Len` signatures | Satisfied | `ttlcache.go:23,50,64,79` |
| R2 | Concurrent-safe | Partial | A mutex guards all state, but see F1 |
| R3 | Entries expire `ttl` after being set; `Get` never returns expired entries | Satisfied | `Get` checks `now().After(expires)` (`ttlcache.go:72`) |
| R4 | Evict the oldest entry when an insert would exceed `maxEntries` | Partial | Correct when the cache is full of live entries. Expired entries still count and `Len` includes them (F2). `maxEntries <= 0` is mishandled (F3). |
| R5 | Call `onEvict` for every entry removed by expiry or size eviction | Partial | Expired entries are never removed unless `Get` hits that key (F2). Overwrites also fire it (F4). |
| R6 | `onEvict` may call back into the cache and must not deadlock | Not satisfied | F1 |
| R7 | `onEvict` must not block other callers (implied: it must run outside the lock) | Not satisfied | F1 |

## Findings
### F1 – `onEvict` runs while holding the cache mutex (deadlock and blocking)
- **Severity:** Critical · **Evidence:** Identified through inspection · **Dimension:** Reliability, security & performance
- **Location:** `ttlcache.go:45-47` (`removeLocked`), called from `Set` (lines 55, 58) and `Get` (line 73)
- **Code:** `c.onEvict(key, e.value)` inside `removeLocked`, reached while `Set`/`Get` hold `c.mu.Lock()` via `defer c.mu.Unlock()`
- **Trigger and impact:**
  - `New(1, time.Minute, func(k string, v any){ c.Len() })`, then `Set("a",1); Set("b",2)`. The second `Set` evicts "a" under the lock. The callback calls `Len`, which calls `c.mu.Lock()` on the non-reentrant `sync.Mutex`, so the goroutine deadlocks.
  - The same happens if the callback calls `Set` or `Get`.
  - A callback that sleeps holds the lock for the whole sleep, so every other goroutine's `Get`/`Set`/`Len` blocks.
- **Evidence:** The whole control flow is visible. `Mutex` in Go is not reentrant, and the lock is held for the entire `Set`/`Get`.
- **Fix:** Collect evicted `(key, value)` pairs into a local slice while locked. Release the lock, then invoke `onEvict` for each pair. For example, have `Set` and `Get` return the evicted pairs from a locked helper, and call the callback after `Unlock` (drop the `defer`, or use a wrapper).

### F2 – Expiry is only lazy and per-key; expired entries linger
- **Severity:** High · **Evidence:** Identified through inspection · **Dimension:** Functional correctness
- **Location:** `ttlcache.go:50-62` (`Set`), `79-83` (`Len`)
- **Code:** `for len(c.order) >= c.maxEntries ...` and `return len(c.items)`
- **Trigger and impact:**
  - Set "a" with ttl 1s. Advance past ttl and never `Get("a")`. `Len()` still returns 1 and `onEvict("a")` never fires.
  - With `maxEntries=2`, an expired "a" and a live "b" are present. `Set("c")` evicts "a" as a size eviction. If "b" were older, a live entry would be evicted while an expired one stays.
  - Entries that are never read are never reported as expired, which breaks "call `onEvict` for every entry removed by expiry".
  - The explanation's claim that "Expired entries are removed on Get and Set" is false for `Set`, which never purges expired entries.
- **Evidence:** No code path other than `Get` on the same key checks `expires`.
- **Fix:** Add a locked `purgeExpiredLocked()`. Call it at the start of `Set` and `Len`, and optionally from a janitor. Because entries share one ttl, `order` is also sorted by expiry, so the purge can stop at the first unexpired entry.

### F3 – `maxEntries <= 0` still stores one entry
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Edge-case handling
- **Location:** `ttlcache.go:57`
- **Code:** `for len(c.order) >= c.maxEntries && len(c.order) > 0`
- **Trigger and impact:** `New(0, ...)` then `Set("a",1)`. The loop is skipped on an empty order, the entry is stored, and `Len()` returns 1 despite a limit of 0. Later sets evict it, so the cache effectively holds 1 entry.
- **Fix:** Treat `maxEntries <= 0` explicitly, either by not storing (and calling `onEvict` for the rejected value, if desired) or by documenting and clamping it.

### F4 – Overwriting an existing key fires `onEvict` with the old value
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Edge-case handling
- **Location:** `ttlcache.go:54-56`
- **Code:** `if _, ok := c.items[key]; ok { c.removeLocked(key) }`
- **Trigger and impact:**
  - `Set("a",1); Set("a",2)` calls `onEvict("a",1)`. The task says the callback is for entries removed by expiry or size eviction, and an update is neither.
  - This is also the path that makes the overwrite case hit the F1 deadlock.
  - An overwrite moves the key to the newest position, which is reasonable. The spurious callback is the problem.
- **Fix:** Remove the old entry from the map and `order` without invoking the callback.

### F5 – `order` slice gives O(n) removal
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Code quality & maintainability
- **Location:** `ttlcache.go:39-44`
- **Code:** `for i, k := range c.order { if k == key { c.order = append(c.order[:i], c.order[i+1:]...)`
- **Trigger and impact:** Every eviction, expiry removal, and overwrite scans and shifts the slice. With a large `maxEntries`, this is O(n) per `Set` or `Get`, all under the global lock.
- **Fix:** Use `container/list` with a `map[string]*list.Element`, which gives O(1) removal and eviction.

### F6 – Tests omit the task's key behaviours
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Test quality & coverage
- **Location:** `ttlcache_test.go`
- **Code:** only `TestSetGet` and `TestEvictOldest`
- **Trigger and impact:**
  - There is no test for expiry (the `now` field is injectable but unused by tests) and none for `onEvict` re-entrancy. There is no concurrency or `-race` test, and none for overwrite or `maxEntries <= 0`.
  - The suite would pass despite F1, F2, and F4.
  - `TestEvictOldest` appends to `evicted` without synchronisation, which is fine only because it is single-goroutine.
- **Fix:** Add tests with a fake clock for expiry and `Len`. Add a re-entrant callback test with a timeout. Add a slow-callback test showing other callers are not blocked, and a parallel `Set`/`Get` test run under `-race`.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Not run – execution not permitted |
| Vet | `go vet ./...` | Not run – execution not permitted |
| Tests | `go test -count=1 ./...` | Not run – execution not permitted |
| Race | `go test -race -count=1 ./...` | Not run – execution not permitted |
| Repro | Re-entrant `onEvict` deadlock test | Not run – execution not permitted |

## Claims check
| Claim by the generating model | Status | Note |
|---|---|---|
| "Expired entries are removed on Get and Set" | Contradicted | `Set` never purges expired entries, and `Get` only removes the key it looks up (F2). |
| "onEvict is invoked for each removed entry" | Unverified | True for entries that are removed, but it also fires on overwrite (F4). Expired entries are often never removed (F2). |
| "The implementation is fully thread-safe" | Contradicted | Data access is guarded, but the callback under the lock deadlocks and blocks callers (F1). |
| The explanation does not address the requirement that `onEvict` may re-enter the cache without blocking others | Contradicted | The design violates that requirement (F1). |

## Limitations
- Nothing was compiled or executed. All findings come from inspection. F1 is determined entirely by the visible code and Go's non-reentrant `sync.Mutex`.
- Only the `ttlcache` package was supplied. Language-specific checks are Go-only in this AutoQC version.

## Considered and rejected
- Data race on `items` or `order` – every access is under `c.mu`, so there is none.
- `Get` returning expired values – `Get` checks `After(expires)` before returning (an entry expires strictly after `ttl`, which is acceptable).
- `append(c.order[:i], c.order[i+1:]...)` aliasing bug – it is safe here because `order` is owned solely by the cache.
- Missing error handling – the API has no error paths.
- The unexported `now` field – it is a reasonable injectable clock for in-package tests.

## Next steps
1. Run `onEvict` outside the lock by collecting evicted entries and invoking the callback after `Unlock` (F1).
2. Purge expired entries on `Set` and `Len`, and make size eviction consider expiry first (F2).
3. Stop firing `onEvict` on overwrite, and define `maxEntries <= 0` behaviour (F3, F4).
4. Switch to a `container/list` plus map design (F5).
5. Add expiry, re-entrancy, slow-callback, and `-race` concurrency tests (F6).

## JSON summary
```json
{"task_type":"code-generation","score":53,"verdict":"Fail – critical issue (F1)","provisional":false,
 "findings":[
  {"id":"F1","severity":"Critical","evidence":"Identified through inspection","dimension":"Reliability, security & performance","title":"onEvict runs while holding the cache mutex (deadlock and blocking)"},
  {"id":"F2","severity":"High","evidence":"Identified through inspection","dimension":"Functional correctness","title":"Expiry is only lazy and per-key; expired entries linger"},
  {"id":"F3","severity":"Medium","evidence":"Identified through inspection","dimension":"Edge-case handling","title":"maxEntries <= 0 still stores one entry"},
  {"id":"F4","severity":"Medium","evidence":"Identified through inspection","dimension":"Edge-case handling","title":"Overwriting an existing key fires onEvict with the old value"},
  {"id":"F5","severity":"Medium","evidence":"Identified through inspection","dimension":"Code quality & maintainability","title":"order slice gives O(n) removal"},
  {"id":"F6","severity":"Medium","evidence":"Identified through inspection","dimension":"Test quality & coverage","title":"Tests omit the task's key behaviours"}],
 "executed":[],"not_run":["go build ./...","go vet ./...","go test -count=1 ./...","go test -race -count=1 ./...","targeted reproduction tests"]}
```