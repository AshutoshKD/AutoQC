# AutoQC Evaluation Report

## Summary
- **Task:** Implement a concurrent, size-limited TTL cache `ttlcache` whose `onEvict` callback may re-enter the cache and may be slow (code-generation)
- **Input reviewed:** `task.md`, `explanation.md`, `ttlcache.go`, `ttlcache_test.go`, `go.mod` (Go 1.23)
- **Capabilities used:** static inspection only. No execution was permitted.

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 1 | 6.25 | F1 (Critical) breaks the core re-entrancy requirement. F2 (High): expiry is never actively evicted. |
| Instruction following | 15 | 2 | 7.5 | The explicit "must not deadlock / must not block other callers" constraint is violated (F1). The "onEvict for every expiry" requirement is not met (F2). |
| Edge-case handling | 15 | 2 | 7.5 | F3 and F4 (two Mediums cap the rating at 3). Overwrite fires `onEvict` as an eviction, and `maxEntries <= 0` still stores one entry. |
| Error handling | 10 | N/A | – | The API has no error returns or failure paths. Invalid `maxEntries` is covered under F4. |
| Code quality & maintainability | 10 | 3 | 7.5 | The code is clear and idiomatic. The parallel slice and map structure is a minor smell (F5). |
| Test quality & coverage | 10 | 2 | 5 | F6: no tests for expiry, `onEvict` re-entrancy, concurrency or `Len`. The tests would not catch F1 or F2. |
| Reliability, security & performance | 15 | 3 | 11.25 | The main hazard, the lock held during the callback, is counted under F1. F5 is a minor O(n) inefficiency. |
| **Total** | 90 | | 45 | Score = 45 / 90 × 100 = 50 |

## Result
- **Overall score:** 50/100
- **Verdict:** Fail – critical issue (F1)
- **Bottom line:** `onEvict` runs while `c.mu` is held. Any callback that calls `Len`, `Get` or `Set` deadlocks, and a slow callback blocks every other caller. Both are explicitly forbidden by the task. Expired entries are also never evicted unless they are read via `Get`.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | Signatures `New`, `Set`, `Get`, `Len` | Satisfied | `ttlcache.go:23,50,64,79` |
| R2 | Safe for concurrent use | Partial | A mutex guards all state, but F1 makes it deadlock-prone. |
| R3 | `Get` never returns expired entries | Satisfied | `ttlcache.go:72` |
| R4 | Evict the oldest entry when inserting a new key over `maxEntries` | Satisfied (with caveats) | `ttlcache.go:57-59`. See F3 and F4. |
| R5 | `onEvict` called for every expiry or size eviction | Partial | Expiry is only noticed in `Get` for the key being read (F2). |
| R6 | `onEvict` may re-enter the cache and may be slow without deadlocking or blocking others | Not satisfied | F1 |
| R7 (implied) | `Len` reflects live entries | Not satisfied | F2: `Len` counts expired entries. |

## Findings
### F1 – `onEvict` invoked while holding the cache mutex
- **Severity:** Critical · **Evidence:** Identified through inspection · **Dimension:** Functional correctness
- **Location:** `ttlcache.go:45-47` (`removeLocked`), called from `Set` (lines 55 and 58) and `Get` (line 73)
- **Code:** `if c.onEvict != nil { c.onEvict(key, e.value) }`. This runs inside `Set`/`Get`, which hold `c.mu` through `defer c.mu.Unlock()`.
- **Trigger and impact:**
  - **Deadlock:** `onEvict` calls `c.Len()`. Then `Set("c")` on a full cache evicts "a", the callback takes `c.mu` again, and `sync.Mutex` is non-reentrant, so the goroutine deadlocks.
  - **Blocking:** a callback that sleeps for 1s makes every other `Get`, `Set` or `Len` wait on `c.mu`.
- **Evidence:** The whole control flow is visible, so no unseen code can change the outcome.
- **Fix:**
  - Collect the evicted `(key, value)` pairs while locked.
  - Release the lock.
  - Then call `onEvict` for each pair. Use an explicit `Unlock` before the callbacks, or return a slice from the locked helpers.

### F2 – Expired entries are not evicted proactively; `Len` counts them
- **Severity:** High · **Evidence:** Identified through inspection · **Dimension:** Functional correctness
- **Location:** `Set` (lines 50-62), `Len` (line 82)
- **Code:** `return len(c.items)`. `Set` never checks `expires`.
- **Trigger and impact:**
  - **Missed `onEvict`:** `Set("a")`, advance past the TTL, then `Set("b")` or call `Len`. "a" stays in the map and `Len()` still reports it. `onEvict` is only called if someone later calls `Get("a")`. An entry that is never read again never fires `onEvict`.
  - **Wrong victim:** size eviction can evict a live entry while expired ones remain, because eviction follows insertion order rather than age.
- **Evidence:** There are no sweeps, timers or expiry checks in `Set` or `Len`. The model's claim that expired entries are "removed on Get and Set" is wrong for `Set`.
- **Fix:** Purge expired entries at the start of `Set` and `Len`, or run a janitor. Fire `onEvict` for each purged entry, outside the lock.

### F3 – Overwriting an existing key fires `onEvict`
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Edge-case handling
- **Location:** `ttlcache.go:54-56`
- **Code:** `if _, ok := c.items[key]; ok { c.removeLocked(key) }`
- **Trigger and impact:** `Set("a",1)` followed by `Set("a",2)` calls `onEvict("a",1)`. The task only requires callbacks for removal by expiry or size eviction. A user whose callback releases resources may be told an entry was evicted while the key is still present.
- **Evidence:** `removeLocked` is shared with the eviction paths and always calls `onEvict`.
- **Fix:** Update the entry in place and move it to the back of the order, without a callback.

### F4 – `maxEntries <= 0` is not handled
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Edge-case handling
- **Location:** `ttlcache.go:57-61`
- **Code:** `for len(c.order) >= c.maxEntries && len(c.order) > 0`
- **Trigger and impact:** `New(0, ...)` or a negative size empties the cache and then inserts the new entry anyway. The cache holds one entry despite a limit of 0, and nothing documents or rejects this.
- **Evidence:** The loop ends once `order` is empty, and the insert follows unconditionally.
- **Fix:** Make `Set` a no-op for `maxEntries <= 0`, or clamp or panic in `New`, and document the choice.

### F5 – O(n) removal from the order slice
- **Severity:** Low · **Evidence:** Identified through inspection · **Dimension:** Reliability, security & performance
- **Location:** `ttlcache.go:39-44`
- **Code:** a linear scan over `c.order` with `append(c.order[:i], c.order[i+1:]...)`.
- **Trigger and impact:** Every `Get` that hits an expired entry, and every overwrite, costs O(n) while holding the lock. This is noticeable for large caches.
- **Fix:** Use `container/list` with a map of `*list.Element`.

### F6 – Tests do not cover the key requirements
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Test quality & coverage
- **Location:** `ttlcache_test.go`
- **Trigger and impact:**
  - **Expiry:** nothing exercises expiry or the `now` hook.
  - **Callbacks:** `onEvict` re-entrancy, slow callbacks, overwrite, `Len` and `maxEntries <= 0` are not tested.
  - **Concurrency:** there are no concurrent tests and no `-race` usage.
  - **Result:** the suite would pass despite F1 and F2.
- **Fix:** Add tests with a fake clock. Also add a re-entrant callback test with a timeout, a blocking-callback test, and a concurrent stress test under `-race`.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Not run – execution not permitted |
| Vet | `go vet ./...` | Not run – execution not permitted |
| Tests | `go test -count=1 ./...` | Not run – execution not permitted |
| Race | `go test -race -count=1 ./...` | Not run – execution not permitted |
| Repro | none | Not run – execution not permitted |

## Claims check
| Claim by the generating model | Status | Note |
|---|---|---|
| "Expired entries are removed on Get and Set" | Contradicted | `Set` does not remove expired entries (F2). |
| "onEvict is invoked for each removed entry" | Partially confirmed | It is invoked, but under the lock (F1). It is also invoked on overwrite (F3), and expired entries are only removed when read (F2). |
| "The implementation is fully thread-safe" | Contradicted | There are no data races, but re-entrant callbacks deadlock and slow callbacks block all callers (F1). |
| "Evicts the oldest entry when full" | Confirmed | `ttlcache.go:57-59` |

## Limitations
- Nothing was compiled or run, so every finding rests on inspection. F1 and F2 are fully determined by the visible code.
- Language-specific checks are Go-only in this version. The Go version is 1.23, and no loop-variable issues arise.

## Considered and rejected
- Data race on the `items` map – every access holds `c.mu`.
- `append(c.order[:i], c.order[i+1:]...)` corrupting the slice – safe, because it runs under the lock and `break`s immediately.
- `now` unexported and unused in tests – a reasonable injectable-clock design, so no instruction violation.
- Off-by-one in `>= maxEntries` – correct for evicting before inserting a new key.
- `After(expires)` boundary – an entry at exactly the TTL boundary is still returned. This is an ambiguous spec and not a defect.

## Next steps
1. Fix F1 by invoking `onEvict` after releasing the lock, then add a re-entrancy test that fails before the fix and passes after.
2. Fix F2 by purging expired entries in `Set` and `Len`, with a fake clock test.
3. Resolve the F3 and F4 semantics.
4. Add the F6 tests and run `go test -race`.

## JSON summary
```json
{"task_type":"code-generation","score":50,"verdict":"Fail – critical issue (F1)","provisional":false,
 "findings":[
  {"id":"F1","severity":"Critical","evidence":"Identified through inspection","dimension":"Functional correctness","title":"onEvict invoked while holding the cache mutex"},
  {"id":"F2","severity":"High","evidence":"Identified through inspection","dimension":"Functional correctness","title":"Expired entries not evicted proactively; Len counts them"},
  {"id":"F3","severity":"Medium","evidence":"Identified through inspection","dimension":"Edge-case handling","title":"Overwriting an existing key fires onEvict"},
  {"id":"F4","severity":"Medium","evidence":"Identified through inspection","dimension":"Edge-case handling","title":"maxEntries <= 0 not handled"},
  {"id":"F5","severity":"Low","evidence":"Identified through inspection","dimension":"Reliability, security & performance","title":"O(n) removal from order slice"},
  {"id":"F6","severity":"Medium","evidence":"Identified through inspection","dimension":"Test quality & coverage","title":"Tests do not cover expiry, re-entrancy or concurrency"}],
 "executed":[],"not_run":["go build ./...","go vet ./...","go test -count=1 ./...","go test -race -count=1 ./..."]}
```