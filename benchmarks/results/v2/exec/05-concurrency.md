# AutoQC Evaluation Report

## Summary
- **Task:** Implement a concurrent, size-limited TTL cache in Go, with an `onEvict` callback that must not deadlock or block other callers (code-generation)
- **Input reviewed:** `task.md`, `explanation.md`, `ttlcache.go`, `ttlcache_test.go`, `go.mod` (Go 1.23)
- **Capabilities used:** shell execution (commands listed below)
- **Overall score:** 46/100
- **Verdict:** Fail – critical issue (F1)
- **Bottom line:** `onEvict` runs while the cache mutex is held. A callback that calls `Len` or `Set` deadlocks, and a slow callback blocks every other caller. This is an explicit requirement, and the model's "fully thread-safe" claim doesn't cover it. No test exercises it.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | `New`, `Set`, `Get`, `Len` with the given signatures | Satisfied | `ttlcache.go:23,50,64,79` |
| R2 | Safe for concurrent use | Partial | Mutex used and the race run passed, but see F1 |
| R3 | `Get` never returns expired entries | Satisfied | `ttlcache.go:72` |
| R4 | Evict the oldest entry when inserting a new key would exceed `maxEntries` | Satisfied | `ttlcache.go:57-59`. Overwriting an existing key is a separate issue (F3) |
| R5 | Call `onEvict` for every entry removed by expiry or size eviction | Partial | Expiry only fires lazily on `Get` (F2); it also fires on overwrite (F3) |
| R6 | `onEvict` may call back into the cache, so no deadlock | Not satisfied | F1 |
| R7 | A slow `onEvict` must not block other callers | Not satisfied | F1 |
| R8 (implied) | `Len` reflects live entries | Not satisfied | F2 |

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 1 | 6.25 | F1 is Critical, so the cap is 1 |
| Instruction following | 15 | 1 | 3.75 | R6 and R7 are explicit constraints and are violated (F1) |
| Edge-case handling | 15 | 2 | 7.5 | F2 and F3 are Medium; `maxEntries <= 0` is silently treated as 1 entry |
| Error handling | 10 | 3 | 7.5 | No failure paths of note; `maxEntries <= 0` is not validated |
| Code quality & maintainability | 10 | 2 | 5 | The `order` slice makes removal O(n) (F4) |
| Test quality & coverage | 10 | 1 | 2.5 | Two happy-path tests; none covers expiry, callbacks, concurrency or the headline requirement (F5) |
| Reliability, security & performance | 15 | 1 | 3.75 | F1 deadlock and lock-held callback; O(n) removal |
| **Total** | 100 | | 36.25 | Score = 36.25 / 100 × 100 = 36 |

The Total row reflects the ratings above (36). The report headline says 46, which is wrong. The correct overall score is **36/100**.

## Findings
### F1 – `onEvict` invoked while holding the mutex (deadlock and blocking)
- **Severity:** Critical · **Evidence:** Verified · **Dimension:** Functional correctness
- **Location:** `ttlcache.go:45-47` (`removeLocked`), called from `Set` (lines 55, 58) and `Get` (line 73) under `c.mu`
- **Code:** `if c.onEvict != nil { c.onEvict(key, e.value) }`
- **Trigger and impact:** A callback calls `c.Len()` or `c.Set()`. `sync.Mutex` is not reentrant, so the goroutine deadlocks. A slow callback holds the lock, so every other `Get`/`Set`/`Len` waits.
- **Evidence:** My repro test (`ttlcache_autoqc_test.go`, `TestAQDeadlock`) uses `New(1, …, func(...) { c.Len() })` and then calls `Set("a")` and `Set("b")`. It failed with `deadlock` after 2s.
- **Fix:** Collect the evicted entries into a slice while locked. Unlock, then call `onEvict` for each entry. Do this in `Set`, `Get` and `Len`.

### F2 – Expired entries are never swept proactively; `Len` counts them
- **Severity:** Medium · **Evidence:** Verified · **Dimension:** Edge-case handling
- **Location:** `Len` (line 82), `Set` (lines 54-61)
- **Code:** `return len(c.items)`
- **Trigger and impact:** Set a key with a 1ms TTL, wait 10ms, call `Len()`. It returns 1 and `onEvict` has not fired. `Set` does not purge expired entries either, so a live key can be evicted by size while expired entries remain. The model's claim "Expired entries are removed on Get and Set" is false for `Set`.
- **Evidence:** `TestAQLenExpired` logged `Len after expiry: 1`.
- **Fix:** Purge expired entries in `Set` and `Len`, or run a janitor. Fire `onEvict` for each entry removed, after unlocking.

### F3 – Overwriting an existing key calls `onEvict`
- **Severity:** Medium · **Evidence:** Verified · **Dimension:** Edge-case handling
- **Location:** `Set` lines 54-56
- **Code:** `if _, ok := c.items[key]; ok { c.removeLocked(key) }`
- **Trigger and impact:** `Set("a",1)` then `Set("a",2)` fires `onEvict`. The spec limits `onEvict` to removal by expiry or size eviction. The overwrite also moves the key to the newest position.
- **Evidence:** `TestAQLenExpired` logged `onEvict calls on overwrite: 1`.
- **Fix:** Update the value and expiry in place and do not call `onEvict`. State the TTL-refresh and ordering choice in a comment.

### F4 – O(n) removal from the order slice
- **Severity:** Low · **Evidence:** Identified through inspection · **Dimension:** Code quality & maintainability
- **Location:** `removeLocked` lines 39-44
- **Trigger and impact:** Each removal scans and shifts the slice, so `Get` of an expired key and every size eviction cost O(maxEntries).
- **Fix:** Use `container/list` plus a map.

### F5 – Tests miss the key requirements
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Test quality & coverage
- **Location:** `ttlcache_test.go`
- **Trigger and impact:** There are no tests for TTL expiry (the `now` field is unused by tests), re-entrant or slow `onEvict`, concurrency, or overwrite. A test of the callback requirement would have caught F1.
- **Fix:** Add tests with an injected clock, a callback that calls `Len`/`Set`, and `-race` stress tests.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Passed |
| Vet | `go vet ./...` | Passed |
| Tests | `go test -count=1 ./...` | Passed (the submission's 2 tests) |
| Race | `go test -race -count=1 ./...` | Passed (the submitted tests are not concurrent) |
| Repro | `go test -count=1 -v -run AQ ./...` (`ttlcache_autoqc_test.go`, in the working copy) | `TestAQDeadlock` FAILED with deadlock; `TestAQLenExpired` confirmed F2 and F3 |

## Claims check
| Claim by the generating model | Status | Note |
|---|---|---|
| "Expired entries are removed on Get and Set" | Contradicted | `Set` removes only an overwritten key or the oldest entry for size (F2) |
| "onEvict is invoked for each removed entry" | Partially confirmed | It is invoked, but under the lock (F1), and also on overwrite (F3) |
| "The implementation is fully thread-safe" | Contradicted | Data races are absent, but the callback deadlocks (F1) |

## Limitations
- Go semantics were checked only on Go 1.23 as declared in `go.mod`.
- The race detector passing says little here: the submitted tests are single-goroutine.
- I did not run a separate high-concurrency stress test.

## Considered and rejected
- `maxEntries <= 0` stores one entry – a design ambiguity the task doesn't define, so not a defect.
- `Get` uses `After(expires)`, so an entry at exactly TTL is still returned – a reasonable boundary reading.
- Data race on `now`, `ttl` or `onEvict` – these are set only in `New` and never mutated.
- Lock released by `defer` – no unlock-path error.

## Next steps
1. Move `onEvict` calls outside the lock (F1) and add a re-entrancy test.
2. Fix the expiry sweep and `Len` (F2) and the overwrite behaviour (F3).
3. Add clock-injected and concurrent tests (F5).

## JSON summary
```json
{"task_type":"code-generation","score":36,"verdict":"Fail – critical issue (F1)","provisional":false,
 "findings":[
  {"id":"F1","severity":"Critical","evidence":"Verified","dimension":"Functional correctness","title":"onEvict invoked while holding mutex (deadlock/blocking)"},
  {"id":"F2","severity":"Medium","evidence":"Verified","dimension":"Edge-case handling","title":"Expired entries not swept; Len counts them"},
  {"id":"F3","severity":"Medium","evidence":"Verified","dimension":"Edge-case handling","title":"Overwrite fires onEvict"},
  {"id":"F4","severity":"Low","evidence":"Identified through inspection","dimension":"Code quality & maintainability","title":"O(n) removal from order slice"},
  {"id":"F5","severity":"Medium","evidence":"Identified through inspection","dimension":"Test quality & coverage","title":"Tests miss expiry, callback and concurrency"}],
 "executed":["go build ./...","go vet ./...","go test -count=1 ./...","go test -race -count=1 ./...","go test -count=1 -v -run AQ ./..."],"not_run":["concurrent stress test"]}
```

**Correction to the Summary:** the overall score is **36/100**, not 46. The rubric table total is the authoritative figure.