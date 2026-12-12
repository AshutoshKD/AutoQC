# AutoQC Evaluation Report

## Summary
- **Task:** Implement a concurrent-safe size-limited TTL cache whose `onEvict` callback may re-enter the cache and may be slow (code-generation)
- **Input reviewed:** `task.md`, `explanation.md`, `ttlcache.go`, `ttlcache_test.go`, `go.mod` (Go 1.23)
- **Capabilities used:** shell execution (commands listed below)
- **Overall score:** 32/100
- **Verdict:** Fail – critical issue (F1)
- **Bottom line:** `onEvict` runs while the cache mutex is held. An `onEvict` that calls `Len` or `Set` deadlocks, which the task explicitly forbade. Expired entries are also never swept proactively, so `Len` counts them and `onEvict` is not called for them.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | API signatures `New`, `Set`, `Get`, `Len` | Satisfied | `ttlcache.go:23,50,64,79` |
| R2 | Safe for concurrent use | Partial | Mutex is used, but see F1 |
| R3 | Entries expire `ttl` after set; `Get` never returns expired entries | Satisfied | `ttlcache.go:72` |
| R4 | Evict the oldest entry when a new key would exceed `maxEntries` | Partial | Works for ordinary cases; `maxEntries <= 0` still stores an entry (F4) |
| R5 | `onEvict` called for every entry removed by expiry or size | Partial | Expired entries are removed only when `Get` touches them (F2) |
| R6 | `onEvict` may call back into the cache without deadlock | Not satisfied | F1 |
| R7 | `onEvict` must not block other callers while it runs | Not satisfied | F1 |
| R8 | (implied) `Len` should not report expired entries | Not satisfied | F2 |

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 1 | 6.25 | Critical F1 caps the rating at 1; F2 and F3 also apply. |
| Instruction following | 15 | 1 | 3.75 | The explicit `onEvict` re-entrancy and non-blocking constraints are violated (F1). |
| Edge-case handling | 15 | 2 | 7.5 | High F2 caps the rating at 2; F4 adds a `maxEntries <= 0` problem. |
| Error handling | 10 | N/A | – | No error returns. The only invalid input, `maxEntries <= 0`, is covered in F4. |
| Code quality & maintainability | 10 | 2 | 5 | The slice-based order list is O(n) per removal (F5), and `maxEntries` is not validated. |
| Test quality & coverage | 10 | 1 | 2.5 | The tests do not cover expiry, `onEvict` re-entrancy or concurrency (F6). |
| Reliability, security & performance | 15 | 1 | 3.75 | Deadlock (F1) caps the rating at 1; the O(n) removal is F5. |
| **Total** | 90 | | 28.75 | Score = 28.75 / 90 × 100 = 32 |

## Findings
### F1 – `onEvict` is invoked while holding the mutex (deadlock and blocking)
- **Severity:** Critical · **Evidence:** Verified · **Dimension:** Functional correctness
- **Location:** `ttlcache.go:45-47` (`removeLocked`), reached from `Set` (lines 51-59) and `Get` (line 73)
- **Code:** `if c.onEvict != nil { c.onEvict(key, e.value) }` under `c.mu.Lock()`
- **Trigger and impact:**
  - **Re-entrancy:** a callback that calls `c.Len()` or `c.Set()` while a `Set` evicts blocks forever on the non-reentrant `sync.Mutex`.
  - **Slow callback:** every other caller is blocked for as long as the callback runs.
  - Both behaviours were explicitly forbidden by the task.
- **Evidence:** repro `TestAQDeadlock` (`onEvict` calls `Len`) fails with `deadlock` after 2s.
- **Fix:** collect the evicted `(key, value)` pairs while locked, then unlock and call `onEvict` for each. Use an explicit `Unlock` before the callbacks, or a deferred function that runs them after the unlock.

### F2 – Expired entries are not purged on `Set` or `Len`, and their `onEvict` is not fired
- **Severity:** High · **Evidence:** Verified · **Dimension:** Edge-case handling
- **Location:** `Set` (lines 50-62) and `Len` (lines 79-83)
- **Code:** `return len(c.items)`; the `Set` loop evicts by order only.
- **Trigger and impact:**
  - **`Len`:** after the TTL elapses, `Len` still counts expired entries.
  - **`onEvict` on expiry:** it fires only if `Get` happens to hit that exact key. Expired entries sit in the cache indefinitely otherwise, which also leaks memory.
  - **`Set` at capacity:** a full cache of expired entries evicts only as many as needed to make room, and the rest stay.
  - The explanation claims "Expired entries are removed on Get and Set", but `Set` does not remove them.
- **Evidence:**
  - `TestAQLenExpired` fails with `len counts expired 1`.
  - `TestAQExpiredFill` fails with `evict count 1`. Two expired entries existed, and only one was evicted by the size loop.
- **Fix:** add a sweep of expired entries in `Set`, `Len` and `Get`, or add a janitor goroutine with a stop mechanism. Run the evict callbacks after the unlock.

### F3 – `onEvict` fires on overwrite of an existing key
- **Severity:** Low · **Evidence:** Identified through inspection · **Dimension:** Instruction following
- **Location:** `ttlcache.go:54-56`
- **Code:** `if _, ok := c.items[key]; ok { c.removeLocked(key) }`
- **Trigger and impact:** `Set("a", 1)` followed by `Set("a", 2)` invokes `onEvict("a", 1)`. The task says `onEvict` is for removal by expiry or size, so this is arguably an unrequested callback. The spec is ambiguous here, hence Low.
- **Fix:** replace the value in place and move the key to the back of the order without calling `onEvict`, or document the behaviour.

### F4 – `maxEntries <= 0` is not handled
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Edge-case handling
- **Location:** `ttlcache.go:57`
- **Code:** `for len(c.order) >= c.maxEntries && len(c.order) > 0`
- **Trigger and impact:** `New(0, ...)` or a negative size evicts everything and then still stores the new entry, so the cache holds 1 entry despite a limit of 0.
- **Fix:** treat it as "store nothing", or reject it at construction.

### F5 – O(n) order removal
- **Severity:** Low · **Evidence:** Identified through inspection · **Dimension:** Reliability, security & performance
- **Location:** `ttlcache.go:39-44`
- **Code:** a linear scan plus `append(c.order[:i], c.order[i+1:]...)`
- **Trigger and impact:** every overwrite or expiry costs O(n) with the lock held, which hurts large caches.
- **Fix:** use `container/list` plus a map of element pointers.

### F6 – Tests miss the key requirements
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Test quality & coverage
- **Location:** `ttlcache_test.go`
- **Trigger and impact:**
  - The two tests cover only a basic set/get and size eviction.
  - There is no test of TTL expiry, `onEvict` on expiry, callback re-entrancy, slow callbacks, concurrency or overwrite.
  - A deadlocking implementation passes all of them.
  - `now` is injectable but unused by the tests.
- **Fix:** add the missing tests, using the fake clock for expiry and the `-race` flag.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Passed |
| Vet | `go vet ./...` | Passed |
| Tests | `go test -count=1 ./...` | Passed (`ok example.com/ttlcache`) |
| Race | `go test -race -count=1 ./...` | Passed (`ok example.com/ttlcache 1.014s`) |
| Repro | `go test -count=1 -run AQ ./...` (`x_autoqc_test.go`, written into the disposable copy) | 3 of 3 FAIL: `deadlock`, `len counts expired 1`, `evict count 1` |

## Claims check
| Claim by the generating model | Status | Note |
|---|---|---|
| "Expired entries are removed on Get and Set" | Contradicted | `Set` does not remove expired entries (F2). |
| "onEvict is invoked for each removed entry" | Partial | It is invoked, but under the lock (F1), and not for expired entries that are never touched (F2). |
| "The implementation is fully thread-safe" | Contradicted | There is no data race, but `onEvict` re-entrancy deadlocks (F1). |

## Limitations
- The repro tests were run in the disposable copy, and the extra test file `x_autoqc_test.go` was left there.
- The `-race` run covers only the two existing tests, which are single-goroutine.

## Considered and rejected
- Data race on `items` and `order` – every access is under the mutex, and the race run passed.
- The strict `After(expires)` boundary in `Get` – an entry is still valid at exactly `ttl`; this is a reasonable reading.
- The slice-aliasing hazard in `append(c.order[:i], ...)` – the slice is only used internally.
- Unexported `now` field – acceptable for in-package tests.

## Next steps
1. Run the callbacks outside the lock (F1).
2. Sweep expired entries in `Set`, `Len` and `Get` and fire `onEvict` for them (F2).
3. Add tests for expiry, re-entrant and slow callbacks, and concurrency under `-race` (F6).
4. Decide the behaviour for overwrites and for `maxEntries <= 0` (F3, F4).

## JSON summary
```json
{"task_type":"code-generation","score":32,"verdict":"Fail – critical issue (F1)","provisional":false,
 "findings":[
  {"id":"F1","severity":"Critical","evidence":"Verified","dimension":"Functional correctness","title":"onEvict invoked while holding the mutex (deadlock and blocking)"},
  {"id":"F2","severity":"High","evidence":"Verified","dimension":"Edge-case handling","title":"Expired entries not purged on Set/Len and onEvict not fired"},
  {"id":"F3","severity":"Low","evidence":"Identified through inspection","dimension":"Instruction following","title":"onEvict fires on overwrite of an existing key"},
  {"id":"F4","severity":"Medium","evidence":"Identified through inspection","dimension":"Edge-case handling","title":"maxEntries <= 0 not handled"},
  {"id":"F5","severity":"Low","evidence":"Identified through inspection","dimension":"Reliability, security & performance","title":"O(n) order removal"},
  {"id":"F6","severity":"Medium","evidence":"Identified through inspection","dimension":"Test quality & coverage","title":"Tests miss the key requirements"}],
 "executed":["go build ./...","go vet ./...","go test -count=1 ./...","go test -race -count=1 ./...","go test -count=1 -run AQ ./..."],"not_run":[]}
```