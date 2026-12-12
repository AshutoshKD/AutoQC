# AutoQC Evaluation Report

## Summary
- **Task:** Implement a concurrent-safe, size-limited TTL cache `ttlcache` with an `onEvict` callback that may re-enter the cache and may be slow (code-generation)
- **Input reviewed:** `task.md`, `explanation.md`, `ttlcache.go`, `ttlcache_test.go`, `go.mod` (Go 1.23)
- **Capabilities used:** static inspection only. Execution was not permitted.
- **Overall score:** 56/100
- **Verdict:** Fail – critical issue (F1)
- **Bottom line:** `onEvict` runs while `c.mu` is held. A callback that calls `Len` or `Set` therefore deadlocks, and a slow callback blocks every other caller. The task states both of these as explicit requirements. The tests never exercise either one.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | Signatures `New`, `Set`, `Get`, `Len` | Satisfied | `ttlcache.go:23,50,64,79` |
| R2 | Safe for concurrent use (data races) | Satisfied (inspection) | All access is under `c.mu`. |
| R3 | Entries expire `ttl` after being set; `Get` never returns expired entries | Satisfied | `Get` checks `now().After(expires)` (`:72`). |
| R4 | Inserting a new key over capacity evicts the oldest entry | Satisfied for `maxEntries ≥ 1` | `Set` loop (`:57`); see F4 for `maxEntries ≤ 0`. |
| R5 | `onEvict` is called for every entry removed by expiry or size eviction | Partial | Expiry is only noticed lazily on `Get` of that exact key (F2). `Set` on an existing key also fires `onEvict` (F3). |
| R6 (implied) | `Len` should not count expired entries | Not satisfied | `Len` returns `len(c.items)` (F2). |
| R7 | `onEvict` may call back into the cache without deadlock | Not satisfied | F1 |
| R8 | `onEvict` must not block other callers | Not satisfied | F1 |

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 1 | 6.25 | F1 is Critical: re-entrancy deadlock, and other callers blocked behind `onEvict`. |
| Instruction following | 15 | 3 | 11.25 | Signatures are correct. The re-entrancy constraint is violated, but that is counted under F1. F3 adds a spurious callback. |
| Edge-case handling | 15 | 3 | 11.25 | F2 and F4 are Medium, which caps this dimension at 3. |
| Error handling | 10 | 3 | 7.5 | There are no error paths. Invalid `maxEntries` is silently accepted (F4). |
| Code quality & maintainability | 10 | 3 | 7.5 | The code is readable. The `[]string` order slice with linear removal is a weak design (F5). |
| Test quality & coverage | 10 | 2 | 5 | F6: two happy-path tests. |
| Reliability, security & performance | 15 | 2 | 7.5 | F5 (O(n) removal). The lock-held callback is counted once under F1. |
| **Total** | 100 | | 56.25 | Score = 56.25 / 100 × 100 = 56 |

## Findings
### F1 – `onEvict` is invoked while holding the cache mutex
- **Severity:** Critical · **Evidence:** Identified through inspection · **Dimension:** Functional correctness
- **Location:** `ttlcache.go:45-47` (`removeLocked`), reached from `Set` (`:51-52`, `:55`, `:58`) and `Get` (`:65-66`, `:73`)
- **Code:** `if c.onEvict != nil { c.onEvict(key, e.value) }`, called inside `Set`/`Get` after `c.mu.Lock(); defer c.mu.Unlock()`
- **Trigger and impact:**
  - **Deadlock:** `New(1, time.Minute, func(k string, v any){ c.Len() })`, then `Set("a",1); Set("b",2)`. `Set("b")` holds `mu`, evicts "a", and calls `onEvict`. The callback calls `Len`, which does `mu.Lock()` on the non-reentrant `sync.Mutex`, so that goroutine deadlocks permanently. Calling `Set` from the callback deadlocks the same way.
  - **Blocking:** A callback that sleeps 1s keeps `mu` held for that second. Every concurrent `Get`/`Set`/`Len` waits. Both behaviours are explicitly forbidden by the task.
- **Evidence:** Trace: `Set` → `removeLocked` → `onEvict` → `Len` → `Lock` on a mutex the same goroutine already holds. Go's `sync.Mutex` is not reentrant, so this is not a false positive. Nothing in the code guards against it.
- **Fix:**
  - Have `removeLocked` collect evicted `(key, value)` pairs instead of calling `onEvict`.
  - Release the lock, then invoke `onEvict` for each collected pair.
  - In `Set` and `Get`, build the list under the lock and call the callbacks after unlocking, not via `defer Unlock`.

### F2 – Expiry is only lazy; `Len` counts expired entries and `onEvict` is never called for unread expired keys
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Edge-case handling
- **Location:** `Len` (`:79-83`), `Set` (`:50-62`)
- **Code:** `return len(c.items)`
- **Trigger and impact:**
  - **Stale `Len`:** `Set("a",1)`, wait past `ttl`, then call `Len()`. It returns 1 although "a" is expired.
  - **Missing callback:** `onEvict` fires for "a" only if someone calls `Get("a")`. A key that is never read again never gets its callback, which conflicts with "call `onEvict` for every entry removed by expiry".
- **Evidence:** Neither `Set` nor `Len` purges expired entries. The explanation says "Expired entries are removed on Get and Set", but `Set` does no such thing (`:50-62`).
- **Fix:** Purge expired entries from the front of `order` in `Set` and `Len`, collecting the evictions and running their callbacks after unlock. Optionally add a janitor goroutine.

### F3 – Overwriting an existing key fires `onEvict`
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Instruction following
- **Location:** `ttlcache.go:54-56`
- **Code:** `if _, ok := c.items[key]; ok { c.removeLocked(key) }`
- **Trigger and impact:** `Set("a",1); Set("a",2)` invokes `onEvict("a",1)`. This is neither an expiry nor a size eviction. A user whose `onEvict` closes a resource would close a value they just replaced.
- **Evidence:** `removeLocked` always calls the callback (`:45`).
- **Fix:** On overwrite, update the entry in place, or remove it without invoking the callback.

### F4 – `maxEntries <= 0` is not handled
- **Severity:** Low · **Evidence:** Identified through inspection · **Dimension:** Error handling
- **Location:** `ttlcache.go:57-61`
- **Code:** `for len(c.order) >= c.maxEntries && len(c.order) > 0`
- **Trigger and impact:** `New(0, ...)` or `New(-1, ...)` empties the cache and then inserts one entry anyway, so the cache holds 1 item although the limit is ≤ 0. It does not panic, and the task does not specify this case.
- **Fix:** Document the behaviour, or treat `maxEntries <= 0` as storing nothing or reject it.

### F5 – O(n) removal and index shifting
- **Severity:** Low · **Evidence:** Identified through inspection · **Dimension:** Reliability, security & performance
- **Location:** `ttlcache.go:39-44`
- **Code:** `for i, k := range c.order { ... append(c.order[:i], c.order[i+1:]...)`
- **Trigger and impact:** Every overwrite, eviction and expiring `Get` scans and shifts the slice. This is O(maxEntries) per operation under the global lock.
- **Fix:** Use `container/list` plus a map of `*list.Element`.

### F6 – Tests do not cover the task's key requirements
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Test quality & coverage
- **Location:** `ttlcache_test.go`
- **Code:** `TestSetGet`, `TestEvictOldest`
- **Trigger and impact:** There are no tests for:
  - TTL expiry (the `now` field is injectable but unused by the tests);
  - the `onEvict` callback on expiry;
  - re-entrant or slow callbacks;
  - concurrency or `-race`;
  - overwrite behaviour;
  - `Len`.

  A test with a re-entrant callback would have exposed F1.
- **Fix:** Add tests with a fake clock, a callback that calls `Len`/`Set` guarded by a timeout, a slow-callback test that checks other callers still make progress, and a `-race` stress test.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Not run – execution not permitted |
| Vet | `go vet ./...` | Not run – execution not permitted |
| Tests | `go test -count=1 ./...` | Not run – execution not permitted |
| Race | `go test -race -count=1 ./...` | Not run – execution not permitted |
| Repro | Re-entrant `Len` in `onEvict` | Not run – execution not permitted |

## Claims check
| Claim by the generating model | Status | Note |
|---|---|---|
| "Expired entries are removed on Get and Set" | Contradicted | Only on `Get` of that key; `Set` does not purge (F2). |
| "onEvict is invoked for each removed entry" | Partially confirmed | It is also invoked on overwrite (F3) and never for unread expired keys (F2). |
| "The implementation is fully thread-safe" | Contradicted in effect | There are no data races, but a re-entrant callback deadlocks (F1). |

## Limitations
- Nothing was compiled or run. All findings come from inspection, so none is `Verified`.
- The compile status and test results of the submission are unknown. By reading, the code looks syntactically valid.
- The `go.mod` version is 1.23. Nothing here depends on loop-variable semantics.

## Considered and rejected
- Live entries evicted ahead of expired ones: with a uniform `ttl` and an order that moves overwritten keys to the end, expired entries are always older than live ones, so eviction hits them first.
- Data race on `items`/`order`: every access, including `Len`, is under `mu`.
- `After` vs `>=` at the exact expiry instant: trivial boundary, not a defect.
- Mutating `c.order` while ranging in `removeLocked`: it breaks immediately after the append, so it is safe.
- Unsynchronised `now` field: it is set only in `New` and never mutated afterwards.

## Next steps
1. Fix F1: collect evictions under the lock and invoke `onEvict` after unlocking. Add a re-entrancy and slow-callback test.
2. Fix F3 (no callback on overwrite) and F2 (purge expired entries in `Set`/`Len`).
3. Add expiry, `Len` and `-race` tests with a fake clock, then run `go vet` and `go test -race`.

## JSON summary
```json
{"task_type":"code-generation","score":56,"verdict":"Fail – critical issue (F1)","provisional":false,
 "findings":[
  {"id":"F1","severity":"Critical","evidence":"Identified through inspection","dimension":"Functional correctness","title":"onEvict invoked while holding mutex (deadlock on re-entry, blocks callers)"},
  {"id":"F2","severity":"Medium","evidence":"Identified through inspection","dimension":"Edge-case handling","title":"Lazy-only expiry: Len counts expired entries, no onEvict for unread expired keys"},
  {"id":"F3","severity":"Medium","evidence":"Identified through inspection","dimension":"Instruction following","title":"Overwriting a key fires onEvict"},
  {"id":"F4","severity":"Low","evidence":"Identified through inspection","dimension":"Error handling","title":"maxEntries <= 0 not handled"},
  {"id":"F5","severity":"Low","evidence":"Identified through inspection","dimension":"Reliability, security & performance","title":"O(n) removal from order slice"},
  {"id":"F6","severity":"Medium","evidence":"Identified through inspection","dimension":"Test quality & coverage","title":"Tests omit expiry, re-entrancy, concurrency"}],
 "executed":[],"not_run":["go build ./...","go vet ./...","go test -count=1 ./...","go test -race -count=1 ./...","re-entrancy repro"]}
```