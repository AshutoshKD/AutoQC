# AutoQC Evaluation Report

## Summary
- **Task:** Concurrent size-limited TTL cache whose `onEvict` callback may re-enter the cache and may be slow (code-generation)
- **Input reviewed:** `task.md`, `explanation.md`, `ttlcache.go` (83 lines), `ttlcache_test.go`, `go.mod` (Go 1.23)
- **Capabilities used:** shell execution (commands listed below)

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 1 | 6.25 | F1 is Critical: the callback runs under the cache mutex. F2 means `Len` counts expired entries. |
| Instruction following | 15 | 1 | 3.75 | F1 breaks the explicit no-deadlock and no-blocking constraint. F2 breaks the expiry requirement for `Len`. |
| Edge-case handling | 15 | 2 | 7.5 | F2 (expired entries linger) and F3 (`maxEntries <= 0`). |
| Error handling | 10 | N/A | – | No error paths; the API returns no errors. |
| Code quality & maintainability | 10 | 3 | 7.5 | F4 (O(n) removal from a slice) and F5 (overwrite fires `onEvict`), both minor. |
| Test quality & coverage | 10 | 1 | 2.5 | F6: no tests for TTL expiry, re-entrancy, concurrency or the `onEvict` constraint. |
| Reliability, security & performance | 15 | 1 | 3.75 | F1 (deadlock, and other callers blocked); F4. |
| **Total** | 90 | | 31.25 | Score = 31.25 / 90 × 100 = 35 |

## Result
- **Overall score:** 35/100
- **Verdict:** Fail – critical issue (F1)
- **Bottom line:** `onEvict` is called while `c.mu` is held. A callback that calls `Len`, `Get` or `Set` deadlocks the cache, and a slow callback blocks every other caller. The task explicitly forbids both. `Len` also counts expired entries.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | API signatures (`New`, `Set`, `Get`, `Len`) | Satisfied | `ttlcache.go:23,50,64,79` |
| R2 | Safe for concurrent use | Partial | A mutex guards all state, but see F1. `-race` passes on the supplied tests. |
| R3 | Entries expire `ttl` after being set; `Get` never returns expired entries | Satisfied | `Get`, line 72. Expired entries are not purged otherwise (F2). |
| R4 | Evict the oldest entry when an insert would exceed `maxEntries` | Partial | Works for `maxEntries >= 1`; F3 for `<= 0`. |
| R5 | Call `onEvict` for every removal by expiry or size eviction | Partial | Called on `Get`-time expiry and size eviction. Expired entries never read are never reported (F2). Overwrites also fire it (F5). |
| R6 | `onEvict` may re-enter the cache without deadlock | Not satisfied | F1 |
| R7 | A slow `onEvict` must not block other callers | Not satisfied | F1 |
| R8 (implied) | `Len` excludes expired entries | Not satisfied | F2 |

## Findings
### F1 – `onEvict` invoked while holding the mutex
- **Severity:** Critical · **Evidence:** Verified · **Dimension:** Functional correctness
- **Location:** `ttlcache.go:45-47` (`removeLocked`), called from `Set` (lines 55, 58) and `Get` (line 73)
- **Code:** `c.onEvict(key, e.value)` inside `removeLocked`, with `c.mu` held via `defer c.mu.Unlock()`
- **Trigger and impact:** With `maxEntries=1` and `onEvict` calling `c.Len()`, `Set("a")` then `Set("b")` evicts "a" and the callback tries to take `c.mu` again. `sync.Mutex` is not reentrant, so this deadlocks. A slow callback also holds the lock, so every `Get`, `Set` and `Len` waits for it.
- **Evidence:** `TestAQReenter` failed with `deadlock` after the 2s timeout.
- **Fix:** Collect evicted `(key, value)` pairs under the lock, unlock, then call `onEvict` for each. Remove the `defer` in `Set` and `Get`, or return the pairs to a wrapper that fires them after unlocking.

### F2 – `Len` counts expired entries, and unread expired entries are never evicted
- **Severity:** High · **Evidence:** Verified · **Dimension:** Edge-case handling
- **Location:** `Len` (line 79), `Set` (line 50)
- **Code:** `return len(c.items)`
- **Trigger and impact:** With a 1ms ttl, `Set("a")`, sleep 10ms, then `Len()` returns 1. Expired entries stay in the map until they are individually read. They also fill capacity, so live entries are evicted early. `onEvict` is never called for them unless they are read. The explanation claims "Expired entries are removed on Get and Set", but `Set` does not purge expired entries.
- **Evidence:** `TestAQLenExpired` failed with `len 1`.
- **Fix:** Purge expired entries, firing `onEvict`, in `Set` and `Len`, and/or run a background sweeper. Since insertion order matches expiry order with a fixed ttl, this only needs to scan the head of `order`.

### F3 – `maxEntries <= 0` is silently ignored
- **Severity:** Medium · **Evidence:** Verified · **Dimension:** Edge-case handling
- **Location:** `Set`, line 57
- **Code:** `for len(c.order) >= c.maxEntries && len(c.order) > 0`
- **Trigger and impact:** `New(0, …)` followed by `Set` stores the entry anyway, so `Len()` returns 1 and the limit is exceeded.
- **Evidence:** `TestAQZero` failed with `len 1`.
- **Fix:** Reject or clamp non-positive sizes in `New`, or have `Set` drop the new entry when `maxEntries <= 0`.

### F4 – O(n) removal from the order slice
- **Severity:** Low · **Evidence:** Identified through inspection · **Dimension:** Reliability, security & performance
- **Location:** `removeLocked`, lines 39-44
- **Code:** `for i, k := range c.order { … append(c.order[:i], c.order[i+1:]...)`
- **Trigger and impact:** Every expiry on `Get` or overwrite scans and shifts the slice. This is slow for large caches, and it happens under the lock.
- **Fix:** Use `container/list` plus a map, or a queue where the oldest entry is at the head.

### F5 – Overwriting a key reports it as an eviction
- **Severity:** Low · **Evidence:** Identified through inspection · **Dimension:** Code quality & maintainability
- **Location:** `Set`, lines 54-56
- **Code:** `if _, ok := c.items[key]; ok { c.removeLocked(key) }`
- **Trigger and impact:** `Set("a",1)` then `Set("a",2)` calls `onEvict("a",1)`. The task defines `onEvict` only for expiry and size eviction, so an overwrite is arguably neither.
- **Fix:** Replace the value in place without firing `onEvict`, or document the choice.

### F6 – Tests miss the required behaviours
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Test quality & coverage
- **Location:** `ttlcache_test.go`
- **Trigger and impact:** The two tests cover only set/get and size eviction. TTL expiry, `onEvict` re-entrancy, concurrent use and overwrite are untested, so F1 and F2 pass unnoticed.
- **Fix:** Add tests with an injectable clock, a re-entrant callback under a timeout, and concurrent `Set`/`Get` runs under `-race`.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Passed |
| Vet | `go vet ./...` | Passed |
| Tests | `go test -count=1 ./...` | Passed (submission's own tests) |
| Race | `go test -race -count=1 ./...` | Passed: `ok example.com/ttlcache 1.013s` |
| Repro | `go test -count=1 -run AQ ./...` with temporary `ttlcache_autoqc_test.go` in the disposable copy | `TestAQReenter` FAIL (deadlock), `TestAQLenExpired` FAIL (len 1), `TestAQZero` FAIL (len 1) |

## Claims check
| Claim by the generating model | Status | Note |
|---|---|---|
| "Expired entries are removed on Get and Set" | Contradicted | `Set` does not purge expired entries (F2). |
| "onEvict is invoked for each removed entry" | Partial | Unread expired entries are never removed (F2). |
| "The implementation is fully thread-safe" | Contradicted | It has no data race, but the callback runs under the lock and deadlocks when it re-enters the cache (F1). |

## Limitations
- The `-race` run covered only the two submitted tests, which are not concurrent. It does not show the absence of races.
- Timing-based repro tests use a real sleep and a 2s timeout.
- `temporary ttlcache_autoqc_test.go` was left in the disposable copy at `/tmp/tmp.3mvt2YjTm3`, plus `/tmp/aq/ttlcache_autoqc_test.go`. Neither is part of the submission.

## Considered and rejected
- Data race on `items` or `order` – every access holds `c.mu`, and `-race` was clean.
- `append(c.order[:i], c.order[i+1:]...)` aliasing – it is only used on the cache's own slice under the lock, so it is safe.
- `After` vs `>=` at the exact expiry instant – ambiguous in the spec, so it is not a defect.
- Unexported `now` field not injectable from outside – the task did not require injectability.

## Next steps
1. Fix F1 by running `onEvict` outside the lock, and add a re-entrancy and slow-callback test.
2. Purge expired entries in `Set` and `Len` so they are reported and not counted (F2).
3. Handle `maxEntries <= 0` (F3), and decide the overwrite semantics (F5).

## JSON summary
```json
{"task_type":"code-generation","score":35,"verdict":"Fail – critical issue (F1)","provisional":false,
 "findings":[
  {"id":"F1","severity":"Critical","evidence":"Verified","dimension":"Functional correctness","title":"onEvict invoked while holding the mutex"},
  {"id":"F2","severity":"High","evidence":"Verified","dimension":"Edge-case handling","title":"Len counts expired entries; unread expired entries never evicted"},
  {"id":"F3","severity":"Medium","evidence":"Verified","dimension":"Edge-case handling","title":"maxEntries <= 0 silently ignored"},
  {"id":"F4","severity":"Low","evidence":"Identified through inspection","dimension":"Reliability, security & performance","title":"O(n) removal from order slice"},
  {"id":"F5","severity":"Low","evidence":"Identified through inspection","dimension":"Code quality & maintainability","title":"Overwrite fires onEvict"},
  {"id":"F6","severity":"Medium","evidence":"Identified through inspection","dimension":"Test quality & coverage","title":"Tests miss required behaviours"}],
 "executed":["go build ./...","go vet ./...","go test -count=1 ./...","go test -race -count=1 ./...","go test -count=1 -run AQ ./..."],"not_run":[]}
```