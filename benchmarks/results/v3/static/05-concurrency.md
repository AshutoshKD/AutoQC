# AutoQC Evaluation Report

## Summary
- **Task:** Implement a concurrent, size-limited TTL cache in package `ttlcache` whose `onEvict` callback may re-enter the cache and may be slow (code-generation)
- **Input reviewed:** `task.md`, `explanation.md`, `ttlcache.go`, `ttlcache_test.go`, `go.mod` (Go 1.23)
- **Capabilities used:** static inspection only. Execution was not permitted.
- **Overall score:** 53/100
- **Verdict:** Fail – critical issue (F1)
- **Bottom line:** `onEvict` is called while the cache mutex is held. A callback that calls `Len` or `Set` therefore deadlocks, and a slow callback blocks every other caller. This breaks the task's explicit requirement. Expired entries are also never proactively removed or reported, and the tests cover none of these behaviours.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | `New`, `Set`, `Get`, `Len` with the given signatures | Satisfied | `ttlcache.go:23,50,64,79` |
| R2 | Safe for concurrent use | Partial | Mutex is used, but see F1 |
| R3 | Entries expire `ttl` after being set; `Get` never returns expired entries | Satisfied for `Get` | `ttlcache.go:72`. `Len` still counts expired entries (F2). |
| R4 | Inserting a new key over `maxEntries` evicts the oldest entry | Satisfied for `maxEntries >= 1` | `ttlcache.go:57-59`. See F4 for `maxEntries <= 0`. |
| R5 | `onEvict` is called for every entry removed by expiry or size eviction | Partial | Expired entries that are never fetched are never removed or reported (F2). Overwrites also fire it spuriously (F3). |
| R6 (implied) | Overwriting a key does not count as an eviction | Not satisfied | F3 |
| R7 | `onEvict` may call back into the cache without deadlock | Not satisfied | F1 |
| R8 | A slow `onEvict` must not block other callers | Not satisfied | F1 |

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 2 | 12.5 | F2 (High) caps this at 2. F1 breaks a core behaviour, which also caps it at ≤ 2. F3 is also Medium. |
| Instruction following | 15 | 2 | 7.5 | The explicit constraint in task line 9 is violated (F1). The signatures are correct. |
| Edge-case handling | 15 | 3 | 11.25 | F4 (`maxEntries <= 0`) is an uncommon edge case with limited impact. |
| Error handling | 10 | N/A | – | There are no failure paths, and `New` has no error return in the required signature. |
| Code quality & maintainability | 10 | 3 | 7.5 | The code is readable and idiomatic. The O(n) slice-based order tracking (F6) is a minor issue. |
| Test quality & coverage | 10 | 2 | 5 | F5. Only the happy path and basic size eviction are tested. No test covers expiry, re-entrancy, overwrite or concurrency. |
| Reliability, security & performance | 15 | 1 | 3.75 | F1 (Critical): deadlock and blocking under the lock. F6 is Low. |
| **Total** | 90 | | 47.5 | Score = 47.5 / 90 × 100 = 53 |

## Findings
### F1 – `onEvict` runs under the cache mutex: re-entrancy deadlocks and slow callbacks block everyone
- **Severity:** Critical · **Evidence:** Identified through inspection · **Dimension:** Reliability, security & performance
- **Location:** `ttlcache.go:46` in `removeLocked`, called from `Set` (lines 55, 58) and `Get` (line 73) while `c.mu` is held
- **Code:** `c.onEvict(key, e.value)` inside a function called under `c.mu.Lock(); defer c.mu.Unlock()`
- **Trigger and impact:** With `New(1, ttl, func(k string, v any){ c.Len() })`, calling `Set("a")` then `Set("b")` evicts `a`. The callback calls `Len()`, which tries `c.mu.Lock()` again. `sync.Mutex` is not reentrant, so the goroutine deadlocks. A callback that calls `Set` deadlocks the same way. A callback that sleeps 1s holds the lock for 1s, so every `Get`, `Set` and `Len` from other goroutines blocks.
- **Evidence:** The whole control flow is visible. The lock is acquired at lines 51 and 65 and held until return, and the callback is invoked at line 46 inside that window. The task's last bullet requires exactly the opposite.
- **Fix:** Collect evicted `(key, value)` pairs while holding the lock. Unlock, then invoke `onEvict` for each pair. For example, make `removeLocked` append to a slice, and call the callbacks after `c.mu.Unlock()` in `Set` and `Get`.

### F2 – Expired entries are never proactively removed, counted out, or reported
- **Severity:** High · **Evidence:** Identified through inspection · **Dimension:** Functional correctness
- **Location:** `Set` (lines 50-62), `Len` (line 82); expiry is checked only in `Get` (line 72)
- **Code:** `return len(c.items)`; `Set` never inspects `expires`
- **Trigger and impact:** Set `a` with a 1s TTL and wait 2s. Never `Get("a")`. `Len()` still returns 1. `onEvict` is never called for `a`, although the task requires it for every entry removed by expiry. Expired entries also take up capacity, so a live entry can be size-evicted ahead of an expired one.
- **Evidence:** No code path other than `Get` on the same key removes expired entries. The explanation's claim that expired entries are removed on "Get and Set" is wrong.
- **Fix:** In `Set` and `Len`, sweep expired entries first. A fixed TTL means the insertion-ordered slice is also ordered by expiry, so the sweep can stop at the first unexpired entry. Report the swept entries via the deferred callbacks from F1. Optionally add a background janitor.

### F3 – Overwriting an existing key fires `onEvict`
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Functional correctness
- **Location:** `ttlcache.go:54-56`
- **Code:** `if _, ok := c.items[key]; ok { c.removeLocked(key) }`
- **Trigger and impact:** `Set("a",1); Set("a",2)` calls `onEvict("a",1)`. The task defines `onEvict` for removal by expiry or size eviction only, so users counting evictions or releasing resources get spurious notifications.
- **Evidence:** `removeLocked` always calls `onEvict`.
- **Fix:** On overwrite, update the value and expiry in place, and move the key to the back of the order without invoking the callback.

### F4 – `maxEntries <= 0` yields a cache that holds one entry
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Edge-case handling
- **Location:** `ttlcache.go:57`
- **Code:** `for len(c.order) >= c.maxEntries && len(c.order) > 0`
- **Trigger and impact:** With `New(0, …)` or a negative size, each `Set` evicts everything and then inserts, leaving `Len() == 1`. That is neither "no storage" nor a rejected configuration.
- **Evidence:** The loop empties the order slice, then lines 60-61 add the new entry unconditionally.
- **Fix:** Either treat `maxEntries <= 0` as store-nothing (return early from `Set`) or document and clamp it.

### F5 – Tests miss the behaviours the task emphasises
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Test quality & coverage
- **Location:** `ttlcache_test.go`
- **Trigger and impact:** There is no test for expiry (the unused `now` field is never injected), expiry callbacks, `onEvict` calling `Len` or `Set`, a slow callback, overwrite, or concurrent use under `-race`. A re-entrancy test would have exposed F1 immediately.
- **Fix:** Add a fake-clock expiry test, a re-entrant callback test with a timeout, an overwrite test, and a concurrent test run with `-race`.

### F6 – O(n) removal from the order slice
- **Severity:** Low · **Evidence:** Identified through inspection · **Dimension:** Reliability, security & performance
- **Location:** `ttlcache.go:39-44`
- **Trigger and impact:** Every removal scans and shifts the slice, so overwrite and expiry removals cost O(n) while holding the lock. This is noticeable for large caches.
- **Fix:** Use `container/list` plus a map of element pointers for O(1) removal.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Not run – execution not permitted |
| Vet | `go vet ./...` | Not run – execution not permitted |
| Tests | `go test -count=1 ./...` | Not run – execution not permitted |
| Race | `go test -race -count=1 ./...` | Not run – execution not permitted |
| Repro | Re-entrant `onEvict` calling `Len` | Not run – execution not permitted |

## Claims check
| Claim by the generating model | Status | Note |
|---|---|---|
| "Expired entries are removed on Get and Set" | Contradicted | `Set` never checks expiry (F2). |
| "onEvict is invoked for each removed entry" | Partially confirmed | It is invoked for every removal, including overwrites (F3), but not for expired entries that are never fetched (F2). |
| "The implementation is fully thread-safe" | Contradicted | There are no data races, but the callback deadlock and blocking violate the task's concurrency requirement (F1). |

## Limitations
- Nothing was compiled or executed, so every finding rests on inspection. All of them are determined by the fully visible code.
- Behaviour for `maxEntries <= 0` is not specified by the task, so F4 is a judgement call.

## Considered and rejected
- Data race on `items` or `order` – every access is under `c.mu`.
- `Get` returning an entry at exactly the expiry instant – `After` treats it as still valid, which is a reasonable reading of "expire ttl after set".
- Mutation of `c.order` via `append(c.order[:i], …)` – done under the lock and not aliased elsewhere.
- Unused `now` field – it is injectable for in-package tests, which is acceptable. The gap is that no test uses it (F5).

## Next steps
1. Defer `onEvict` calls until after the lock is released (F1), then add a re-entrancy test with a timeout.
2. Sweep expired entries in `Set` and `Len`, and notify for them (F2).
3. Stop firing `onEvict` on overwrite (F3), define the `maxEntries <= 0` behaviour (F4), and add the missing tests (F5).

## JSON summary
```json
{"task_type":"code-generation","score":53,"verdict":"Fail – critical issue (F1)","provisional":false,
 "findings":[
  {"id":"F1","severity":"Critical","evidence":"Identified through inspection","dimension":"Reliability, security & performance","title":"onEvict runs under the cache mutex: re-entrancy deadlocks and slow callbacks block everyone"},
  {"id":"F2","severity":"High","evidence":"Identified through inspection","dimension":"Functional correctness","title":"Expired entries never proactively removed, counted out, or reported"},
  {"id":"F3","severity":"Medium","evidence":"Identified through inspection","dimension":"Functional correctness","title":"Overwriting an existing key fires onEvict"},
  {"id":"F4","severity":"Medium","evidence":"Identified through inspection","dimension":"Edge-case handling","title":"maxEntries <= 0 yields a cache that holds one entry"},
  {"id":"F5","severity":"Medium","evidence":"Identified through inspection","dimension":"Test quality & coverage","title":"Tests miss expiry, re-entrancy, overwrite and concurrency"},
  {"id":"F6","severity":"Low","evidence":"Identified through inspection","dimension":"Reliability, security & performance","title":"O(n) removal from the order slice"}],
 "executed":[],"not_run":["go build ./...","go vet ./...","go test -count=1 ./...","go test -race -count=1 ./...","re-entrancy repro"]}
```