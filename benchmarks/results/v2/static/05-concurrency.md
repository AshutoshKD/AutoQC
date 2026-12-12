# AutoQC Evaluation Report

## Summary
- **Task:** Implement a concurrent, size-limited TTL cache `ttlcache` with an `onEvict` callback that may re-enter the cache and may be slow (code-generation)
- **Input reviewed:** `task.md`, `explanation.md`, `ttlcache.go`, `ttlcache_test.go`, `go.mod` (Go 1.23)
- **Capabilities used:** static inspection only. I had no permission to execute commands.
- **Overall score:** 39/100
- **Verdict:** Fail – critical issue (F1)
- **Bottom line:** `onEvict` is called while the cache mutex is held. This breaks the task's central constraint: a callback that calls `Len` or `Set` deadlocks, and a slow callback blocks every other caller. Expiry is also only lazy, so `Len` counts expired entries and `onEvict` is never called for expired entries nobody reads.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | `New`, `Set`, `Get`, `Len` with the specified signatures | Satisfied | `ttlcache.go:23,50,64,79` |
| R2 | Safe for concurrent use (implied: no data races) | Satisfied | Every method takes `c.mu`. This is by inspection only. |
| R3 | Entries expire `ttl` after being set, and `Get` never returns expired entries | Satisfied | `Get` checks `now().After(expires)` (`ttlcache.go:72`) |
| R4 | Inserting a new key beyond `maxEntries` evicts the oldest entry | Partial | Works for `maxEntries >= 1`. For `maxEntries <= 0` it still stores one entry (F4). |
| R5 | `onEvict` is called for every entry removed by expiry or size eviction | Partial | Expired entries are only removed when read via `Get` (F3). It is also called on overwrite, which is not an eviction (F2). |
| R6 | `onEvict` may call back into the cache (`Len`, `Set`) without deadlock | Not satisfied | F1 |
| R7 | A slow `onEvict` must not block other callers | Not satisfied | F1 |
| R8 | (implied) `Len` should not report expired entries | Not satisfied | F3 |

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 1 | 6.25 | F1 breaks the core re-entrancy requirement, which caps this at 1. F3 (High) also applies. |
| Instruction following | 15 | 2 | 7.5 | F2: `onEvict` fires on overwrite, which the task does not ask for. R6 and R7 are covered under F1. |
| Edge-case handling | 15 | 2 | 7.5 | F4: `maxEntries <= 0` is not handled. Overwrite and expired-entry handling are weak (F2, F3). |
| Error handling | 10 | N/A | – | The API has no error returns or failure paths. Invalid `maxEntries` is covered by F4. |
| Code quality & maintainability | 10 | 3 | 7.5 | F5: the parallel `order` slice costs O(n) per removal. Otherwise the code is readable. |
| Test quality & coverage | 10 | 1 | 2.5 | F6: two happy-path tests. No test for expiry, re-entrancy, concurrency or overwrite. |
| Reliability, security & performance | 15 | 1 | 3.75 | F1: deadlock and lock held across user code. |
| **Total** | 90 | | 35 | Score = 35 / 90 × 100 = 39 |

## Findings
### F1 – `onEvict` invoked while holding the mutex (deadlock and blocking)
- **Severity:** Critical · **Evidence:** Identified through inspection · **Dimension:** Reliability, security & performance
- **Location:** `ttlcache.go:45-47` (`removeLocked`), reached from `Set` (`:51-58`) and `Get` (`:65-73`)
- **Code:** `c.onEvict(key, e.value)` inside `removeLocked`, called while `c.mu.Lock()` is held with `defer c.mu.Unlock()`
- **Trigger and impact:** The caller does `New(1, time.Minute, func(k string, v any){ c.Len() })`, then `Set("a",1)` and `Set("b",2)`.
  - The second `Set` evicts "a" under the lock.
  - The callback calls `Len`, which tries to lock the non-reentrant `sync.Mutex`, so the goroutine deadlocks.
  - A callback that calls `Set` deadlocks the same way.
  - A callback that sleeps holds `c.mu` for that whole time, so every other `Get`, `Set` and `Len` blocks. This violates the last bullet of the task.
- **Evidence:** The visible code fully determines this. `sync.Mutex` is not reentrant, and `removeLocked` is only ever called with the lock held.
- **Fix:** Collect evicted `(key, value)` pairs into a slice while locked. Unlock, then call `onEvict` for each. Do this in `Set` and `Get`, for example with a `defer` that runs after the unlock.

### F2 – `onEvict` called when overwriting an existing key
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Instruction following
- **Location:** `ttlcache.go:54-56`
- **Code:** `if _, ok := c.items[key]; ok { c.removeLocked(key) }`
- **Trigger and impact:** `Set("a",1)` followed by `Set("a",2)` fires `onEvict("a",1)`. The task says to call `onEvict` for expiry and size eviction only. A user who releases resources in `onEvict` would see a spurious eviction. Under the task's wording it is a requirement deviation, though it is arguable.
- **Evidence:** `removeLocked` calls `onEvict` unconditionally.
- **Fix:** Update the entry in place without calling `onEvict`, or document the behaviour and pick one deliberately.

### F3 – Expiry is lazy only: `Len` counts expired entries and `onEvict` is not called for unread expired entries
- **Severity:** High · **Evidence:** Identified through inspection · **Dimension:** Functional correctness
- **Location:** `ttlcache.go:50-62`, `:79-83`
- **Code:** `return len(c.items)`. `Set` never purges expired entries.
- **Trigger and impact:** With `ttl=1s`, call `Set("a")` and `Set("b")`, wait 2s, then call `Len()`. It returns 2 although both entries are expired. `onEvict` is never called for them unless `Get` is called on each key. This fails "call `onEvict` for every entry removed by expiry". The explanation also says Set removes expired entries, and it does not.
- **Evidence:** The only expiry check is in `Get` (`:72`).
- **Fix:** Purge expired entries from the front of `order` in `Set`, `Len` and `Get`. Because the TTL is fixed, order is also expiry order. Add a janitor goroutine only if proactive callbacks are wanted.

### F4 – `maxEntries <= 0` stores an entry anyway
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Edge-case handling
- **Location:** `ttlcache.go:57-61`
- **Code:** `for len(c.order) >= c.maxEntries && len(c.order) > 0 {…}` followed by an unconditional insert
- **Trigger and impact:** With `New(0, …)`, each `Set` evicts everything and then inserts one entry, so `Len()` is 1 and the limit is violated. Negative values behave the same way.
- **Fix:** Treat `maxEntries <= 0` as "store nothing" (and call `onEvict` or skip), or document and clamp it.

### F5 – O(n) removal from the parallel `order` slice
- **Severity:** Low · **Evidence:** Identified through inspection · **Dimension:** Code quality & maintainability
- **Location:** `ttlcache.go:39-44`
- **Code:** a linear scan plus `append(c.order[:i], c.order[i+1:]...)`
- **Trigger and impact:** Every removal, including eviction of `order[0]`, scans and shifts the slice. With a large `maxEntries` this slows `Set` and `Get`, all under the global lock.
- **Fix:** Use `container/list` plus a map of element pointers.

### F6 – Tests miss the key behaviours
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Test quality & coverage
- **Location:** `ttlcache_test.go`
- **Trigger and impact:** The tests cover only set/get and one size eviction. There is no test for expiry (the `now` field is available for a fake clock), re-entrant `onEvict`, a slow callback, overwrite, `maxEntries <= 0`, or concurrent use under `-race`. A re-entrant-callback test would have exposed F1 immediately.
- **Fix:** Add tests for each of these.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Not run – execution not permitted |
| Vet | `go vet ./...` | Not run – execution not permitted |
| Tests | `go test -count=1 ./...` | Not run – execution not permitted |
| Race | `go test -race -count=1 ./...` | Not run – execution not permitted |
| Repro | re-entrant `onEvict` test | Not run – execution not permitted |

## Claims check
| Claim by the generating model | Status | Note |
|---|---|---|
| "Expired entries are removed on Get and Set" | Contradicted | `Set` does not remove expired entries (F3). |
| "onEvict is invoked for each removed entry" | Partially confirmed | True for entries that are removed. Expired entries are only removed when read via `Get`, and the callback also fires on overwrite (F2, F3). |
| "The implementation is fully thread-safe" | Contradicted | There are no data races by inspection, but the lock-held callback deadlocks on re-entry (F1). |

## Limitations
- Nothing was compiled or run, so every finding is "Identified through inspection". F1, F3 and F4 are fully determined by the visible code.
- Go-specific checks are limited to Go 1.23 semantics. The race-freedom of the mutex usage is judged by reading only.

## Considered and rejected
- Size eviction picking an unexpired entry over an expired one: not a defect, because with a fixed TTL, insertion order equals expiry order.
- Unsynchronised `evicted` slice in the test: callbacks run on the test goroutine, so there is no race.
- Loop-variable capture: none present, and Go 1.23 semantics apply anyway.
- Unexported `now` field not injectable via `New`: acceptable for in-package tests, so Low at most.
- `append(c.order[:i], …)` aliasing: `order` is private and mutated only under the lock.

## Next steps
1. Move `onEvict` calls outside the lock (F1) and add a re-entrancy and slow-callback test.
2. Purge expired entries in `Set`, `Len` and `Get`, and call `onEvict` for them (F3).
3. Stop calling `onEvict` on overwrite (F2), handle `maxEntries <= 0` (F4), and add expiry, overwrite and `-race` tests (F6).

## JSON summary
```json
{"task_type":"code-generation","score":39,"verdict":"Fail – critical issue (F1)","provisional":false,
 "findings":[
  {"id":"F1","severity":"Critical","evidence":"Identified through inspection","dimension":"Reliability, security & performance","title":"onEvict invoked while holding mutex (deadlock/blocking)"},
  {"id":"F3","severity":"High","evidence":"Identified through inspection","dimension":"Functional correctness","title":"Lazy-only expiry: Len counts expired, onEvict not called for unread expired entries"},
  {"id":"F2","severity":"Medium","evidence":"Identified through inspection","dimension":"Instruction following","title":"onEvict called on overwrite"},
  {"id":"F4","severity":"Medium","evidence":"Identified through inspection","dimension":"Edge-case handling","title":"maxEntries <= 0 still stores an entry"},
  {"id":"F6","severity":"Medium","evidence":"Identified through inspection","dimension":"Test quality & coverage","title":"Tests miss expiry, re-entrancy, concurrency"},
  {"id":"F5","severity":"Low","evidence":"Identified through inspection","dimension":"Code quality & maintainability","title":"O(n) removal from order slice"}],
 "executed":[],"not_run":["go build ./...","go vet ./...","go test -count=1 ./...","go test -race -count=1 ./...","re-entrant onEvict repro"]}
```