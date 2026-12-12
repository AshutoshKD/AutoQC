# AutoQC Evaluation Report

## Summary
- **Task:** Implement a concurrent-safe, size-limited TTL cache `ttlcache` whose `onEvict` callback may re-enter the cache and must not block other callers (code-generation)
- **Input reviewed:** task.md, explanation.md, ttlcache.go, ttlcache_test.go, go.mod (Go 1.23)
- **Capabilities used:** shell execution: commands listed below

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 1 | 6.25 | F1 (Critical): re-entrant `onEvict` deadlocks. |
| Instruction following | 15 | 2 | 7.5 | F1 and F2 violate explicit requirements (callback handling, `onEvict` on expiry). F2 is High, so the rating is capped at 2. |
| Edge-case handling | 15 | 2 | 7.5 | F2 (High): expired entries are never evicted or reported unless the same key is read. F3 (Medium): overwriting a key fires `onEvict`. |
| Error handling | 10 | N/A | – | No failure paths exist in the API. |
| Code quality & maintainability | 10 | 3 | 7.5 | Code is small and readable. Removal from the `order` slice is O(n). |
| Test quality & coverage | 10 | 2 | 5 | F4 (Medium): there are no tests for expiry, re-entrancy or concurrency, and the callback test is single-threaded. |
| Reliability, security & performance | 15 | 1 | 3.75 | F1 (Critical): the callback holds the global lock, which blocks all callers. |
| **Total** | 90 | | 37.5 | 6.25 + 7.5 + 7.5 + 7.5 + 5 + 3.75 = 37.5; Score = 37.5 / 90 × 100 = 42 |

## Result
- **Overall score:** 42/100
- **Verdict:** Fail – critical issue (F1)
- **Bottom line:** `onEvict` is invoked while the cache mutex is held. A callback that calls `Len` or `Set` deadlocks, which the task explicitly forbids. Expiry is also only lazy, so expired entries are counted by `Len` and their callbacks never fire unless the same key is read.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | API signatures (`New`, `Set`, `Get`, `Len`) | Satisfied | ttlcache.go:23,50,64,79 |
| R2 | `Get` never returns expired entries | Satisfied | ttlcache.go:72 |
| R3 | Evict oldest when inserting a new key would exceed the limit | Satisfied | ttlcache.go:57 |
| R4 | `onEvict` fires for every entry removed by expiry or size | Partial | Size eviction fires. Expired entries fire only if the same key is read or overwritten (F2). |
| R5 | `onEvict` may re-enter the cache without deadlock | Not satisfied | F1 |
| R6 | Slow `onEvict` must not block other callers | Not satisfied | F1 |
| R7 (implied) | `Len` reflects live entries | Not satisfied | F2 |
| R8 (implied) | `onEvict` is not called for plain overwrites | Not satisfied | F3 |

## Findings
### F1 – `onEvict` runs under the cache mutex (deadlock and blocking)
- **Severity:** Critical · **Evidence:** Verified · **Dimension:** Functional correctness
- **Location:** `ttlcache.go:45-47` (`removeLocked`), called from `Set` (line 58) and `Get` (line 73)
- **Code:** `c.onEvict(key, e.value)` while `c.mu` is held
- **Trigger and impact:** With `maxEntries=1` and an `onEvict` that calls `c.Len()`, `Set("a")` followed by `Set("b")` deadlocks, because `sync.Mutex` is not re-entrant. A slow callback blocks every other caller.
- **Evidence:** My temporary test `TestAQDeadlock` failed with "deadlock" after 2s.
- **Fix:** Collect evicted entries under the lock. Unlock, then invoke the callbacks.

### F2 – Expired entries are never proactively removed
- **Severity:** High · **Evidence:** Verified · **Dimension:** Edge-case handling
- **Location:** `Len`, `Set`, `Get` (ttlcache.go:50-83)
- **Code:** `return len(c.items)`
- **Trigger and impact:** After `Set("a")` and a TTL elapse, `Len()` still returns 1 and `onEvict` has not fired. Expired entries keep occupying capacity and memory until someone calls `Get` on that exact key. The explanation's claim that expired entries are removed on Set is wrong.
- **Evidence:** `TestAQExpiredLen` logged `len=1 evict=0`.
- **Fix:** Purge expired entries in `Set` and `Len`, or run a janitor. Fire callbacks after unlocking.

### F3 – Overwriting an existing key fires `onEvict`
- **Severity:** Medium · **Evidence:** Verified · **Dimension:** Edge-case handling
- **Location:** ttlcache.go:54-56
- **Code:** `if _, ok := c.items[key]; ok { c.removeLocked(key) }`
- **Trigger and impact:** `Set("a",1)` followed by `Set("a",2)` calls `onEvict` although nothing expired or was size-evicted. The test logged `after overwrite evict=1`. The task asks for callbacks only on expiry or size eviction, so callers who release resources in `onEvict` get spurious calls.
- **Fix:** Update the entry in place (and refresh its position) without calling `onEvict`.

### F4 – Tests do not cover the key requirements
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Test quality & coverage
- **Location:** ttlcache_test.go
- **Trigger and impact:** There are only two happy-path tests. None cover TTL expiry, re-entrant or slow callbacks, concurrency, or `Len`. All of F1–F3 pass unnoticed. The clock is injectable (`c.now`) but never used in a test.
- **Fix:** Add tests with a fake clock, a re-entrant callback and `-race` concurrent use.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Passed |
| Vet | `go vet ./...` | Passed |
| Tests | `go test -count=1 ./...` | Passed (the 2 supplied tests) |
| Race | `go test -race -count=1 ./...` | Passed |
| Repro | `go test -count=1 -v -run AQ .` with a temporary `autoqc_test.go` | `TestAQDeadlock` FAIL (deadlock). `TestAQExpiredLen` showed `len=1 evict=0` and overwrite `evict=1`. The temporary file is still in the directory, because I could not delete it in this session. |

## Claims check
| Claim by the generating model | Status | Note |
|---|---|---|
| "Expired entries are removed on Get and Set" | Contradicted | Only on `Get` of the same key (F2). |
| "onEvict is invoked for each removed entry" | Partial | It also fires on overwrite (F3). Expired entries that are never read are not reported. |
| "The implementation is fully thread-safe" | Contradicted | There are no data races, but the callback deadlocks (F1). |

## Limitations
- Passing tests do not show the absence of other defects.
- The race detector found nothing, but the supplied tests are single-threaded.

## Considered and rejected
- `maxEntries <= 0` handling: the `len(c.order) > 0` guard prevents an infinite loop, and the task leaves this case undefined.
- `Get` using `After` rather than `>=` at the exact expiry instant: this is a negligible boundary choice.
- O(n) removal from the `order` slice: it is a performance nit, not a requirement violation.
- The `time.Time` monotonic clock: `Add` and `After` are safe with it.

## Next steps
1. Invoke `onEvict` outside the lock (F1).
2. Purge expired entries in `Set` and `Len`, and fire their callbacks (F2).
3. Stop calling `onEvict` on overwrite (F3).
4. Add tests with a fake clock, a re-entrant callback and concurrency (F4).

## JSON summary
```json
{"task_type":"code-generation","score":42,"verdict":"Fail – critical issue (F1)","provisional":false,
 "findings":[
 {"id":"F1","severity":"Critical","evidence":"Verified","dimension":"Functional correctness","title":"onEvict runs under the cache mutex (deadlock and blocking)"},
 {"id":"F2","severity":"High","evidence":"Verified","dimension":"Edge-case handling","title":"Expired entries are never proactively removed"},
 {"id":"F3","severity":"Medium","evidence":"Verified","dimension":"Edge-case handling","title":"Overwriting an existing key fires onEvict"},
 {"id":"F4","severity":"Medium","evidence":"Identified through inspection","dimension":"Test quality & coverage","title":"Tests do not cover the key requirements"}],
 "executed":["go build ./...","go vet ./...","go test -count=1 ./...","go test -race -count=1 ./...","go test -count=1 -v -run AQ . (temporary test file)"],"not_run":[]}
```