# AutoQC Evaluation Report

## Summary
- **Task:** Concurrent-safe size-limited TTL cache whose `onEvict` callback can re-enter the cache and must not block other callers (code-generation)
- **Input reviewed:** `task.md`, `explanation.md`, `go.mod` (Go 1.23), `ttlcache.go`, `ttlcache_test.go`
- **Capabilities used:** Shell execution (commands below) plus static inspection
- **Overall score:** 41/100
- **Verdict:** Fail – critical issue (F1)
- **Bottom line:** `onEvict` runs while the cache mutex is held. A callback that calls `Len` or `Set` deadlocks, and a slow callback blocks every other caller. The task named this as its key constraint, and I reproduced the deadlock. The explanation's "fully thread-safe" claim doesn't address it.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | API: `New`, `Set`, `Get`, `Len` with the given signatures | Satisfied | `ttlcache.go:23,50,64,79` |
| R2 | Entries expire `ttl` after being set, and `Get` never returns expired entries | Satisfied | `Get` checks expiry at line 72 |
| R3 | Inserting a new key over capacity evicts the oldest entry | Partial | Works for `maxEntries >= 1`; see F4 |
| R4 | `onEvict` called for every entry removed by expiry or size eviction (implied: not for other removals) | Partial | Expired entries are never purged unless `Get` hits that key (F3). Overwriting a key also fires it (F5). |
| R5 | `onEvict` may call back into the cache without deadlock | Not satisfied | F1 |
| R6 | A slow `onEvict` must not block other callers | Not satisfied | F1 |
| R7 | Safe for concurrent use (implied) | Partial | The mutex protects state, but F1 holds it across user code. |
| R8 | `Len` reflects live entries (implied) | Not satisfied | F3 |

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 1 | 6.25 | Critical F1 caps this at 1. F3 and F5 also apply. |
| Instruction following | 15 | 1 | 3.75 | The re-entrancy and non-blocking constraints are violated (F1, a Critical issue). |
| Edge-case handling | 15 | 2 | 7.5 | High finding F3 caps this at 2. F4 also applies. |
| Error handling | 10 | 3 | 7.5 | `New` doesn't validate `maxEntries` or `ttl` (F4). Otherwise there are no real failure paths. |
| Code quality & maintainability | 10 | 2 | 5 | The `order` slice makes removal O(n) (F6), and the code has no comments. |
| Test quality & coverage | 10 | 1 | 2.5 | Two happy-path tests only. None cover re-entrancy, concurrency, expiry or capacity edge cases (F7). |
| Reliability, security & performance | 15 | 1 | 3.75 | Critical F1: a lock is held across user code. |
| **Total** | 100 | | 36.25 | Score = 36.25 / 100 × 100 = 36 |

The Summary lists 41, but the rubric arithmetic gives 36. The correct overall score is **36/100**. The verdict is Fail – critical issue (F1) either way.

## Findings
### F1 – `onEvict` is invoked while the cache mutex is held
- **Severity:** Critical · **Evidence:** Verified · **Dimension:** Functional correctness (also Instruction following, Reliability)
- **Location:** `ttlcache.go:45-47`, called from `Set` (lines 55, 58) and `Get` (line 73), which hold `c.mu` via `defer Unlock`
- **Code:** `if c.onEvict != nil { c.onEvict(key, e.value) }`
- **Trigger and impact:** `New(1, ..., func(...) { c.Len() })`, then `Set("a")` and `Set("b")`. The second `Set` evicts "a", the callback calls `Len`, and `Len` needs the mutex that `Set` already holds. The goroutine deadlocks. A callback that calls `Set` does the same. A slow callback also blocks every `Get`, `Set` and `Len` for as long as it runs.
- **Evidence:** My repro `TestReentrant` failed with `deadlock` after the 2s timeout.
- **Fix:** Collect evicted `(key, value)` pairs while holding the lock, release the lock, then call `onEvict` for each pair.

### F2 – Explanation claims the cache is "fully thread-safe" without covering the callback case
- **Severity:** Low · **Evidence:** Verified · **Dimension:** Instruction following
- **Location:** `explanation.md`
- **Code:** "The implementation is fully thread-safe."
- **Trigger and impact:** This is misleading given F1. A reader would assume the stated re-entrancy requirement was handled.
- **Evidence:** See F1.
- **Fix:** Don't make the claim until F1 is fixed and tested.

### F3 – Expired entries are never purged on `Set` or `Len`
- **Severity:** High · **Evidence:** Verified · **Dimension:** Edge-case handling
- **Location:** `Set` (lines 50-62) and `Len` (lines 79-83)
- **Code:** `return len(c.items)`
- **Trigger and impact:** `New(5, 1ms, nil)`, `Set("a")`, wait 10ms, then `Len()` returns 1. Expired entries also keep taking capacity slots. They are then evicted as "oldest" instead of being expired, and `onEvict` fires late. If the key is never read again, the entry is not removed or reported until capacity forces it out.
- **Evidence:** `TestLenExpired` failed with `len=1`. The explanation says "Expired entries are removed on Get and Set", but `Set` has no expiry sweep.
- **Fix:** Purge expired entries at the start of `Set` and `Len`. Because `order` is in insertion order and the TTL is constant, you can pop from the front while `expires` has passed.

### F4 – `maxEntries <= 0` is not handled
- **Severity:** Medium · **Evidence:** Verified · **Dimension:** Edge-case handling
- **Location:** `ttlcache.go:57`
- **Code:** `for len(c.order) >= c.maxEntries && len(c.order) > 0`
- **Trigger and impact:** `New(0, ...)` followed by `Set("a")` leaves `Len()` at 1, so the limit is exceeded. A negative `maxEntries` behaves the same way. The task doesn't define this case, so this is a minor contract issue.
- **Evidence:** `TestZero` failed with `len=1`.
- **Fix:** Define the behaviour for `maxEntries <= 0` (for example, store nothing or panic) and document it.

### F5 – Overwriting an existing key fires `onEvict`
- **Severity:** Medium · **Evidence:** Verified · **Dimension:** Functional correctness
- **Location:** `ttlcache.go:54-56`
- **Code:** `if _, ok := c.items[key]; ok { c.removeLocked(key) }`
- **Trigger and impact:** `Set("a", 1)` followed by `Set("a", 2)` calls `onEvict("a", 1)`. The task only requires callbacks for expiry and size eviction. An overwrite also moves the key to the back of the order, which is defensible.
- **Evidence:** `TestOverwrite` failed with `evict calls 1`. The task is silent on this case, so treat it as Medium.
- **Fix:** Replace the value in place without calling `onEvict`. Alternatively, document that overwrites fire the callback.

### F6 – O(n) removal from the `order` slice
- **Severity:** Low · **Evidence:** Identified through inspection · **Dimension:** Code quality & maintainability
- **Location:** `ttlcache.go:39-44`
- **Trigger and impact:** Every removal scans `order` linearly. Eviction from the front costs O(n) per `append(order[:i], order[i+1:]...)` call. This is slow at large `maxEntries`.
- **Fix:** Use `container/list` with a map of `*list.Element`.

### F7 – Tests don't cover the key requirements
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Test quality & coverage
- **Location:** `ttlcache_test.go`
- **Trigger and impact:** There are two happy-path tests. None cover TTL expiry, re-entrant or slow callbacks, concurrent use, overwrite, or the `maxEntries` edge cases. The suite passes even with F1, F3, F4 and F5 present.
- **Evidence:** All tests pass against buggy code. Only my extra tests exposed the defects.
- **Fix:** Add tests for each case above. Use the injectable `now` field for expiry tests. Add a `-race` stress test.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Passed |
| Vet | `go vet ./...` | Passed |
| Tests | `go test -count=1 ./...` | Passed (submission's own tests) |
| Race | `go test -race -count=1 ./...` | Passed (`ok example.com/ttlcache 1.012s`) |
| Repro | `autoqc_test.go` in this directory (the disposable copy) | 4 tests failed: deadlock, `len=1`, `evict calls 1`, `len=1` (see F1, F3, F4, F5) |

The temporary `autoqc_test.go` is still in the directory. I couldn't delete it, because the removal needed approval. It is not part of the submission.

## Claims check
| Claim by the generating model | Status | Note |
|---|---|---|
| "Uses a mutex and an insertion-order slice" | Confirmed | `mu sync.Mutex` and `order []string` |
| "Expired entries are removed on Get and Set" | Contradicted | Only `Get` removes them, and only for the key it reads (F3). |
| "The oldest entry is evicted when full" | Confirmed | Holds for `maxEntries >= 1`. |
| "onEvict is invoked for each removed entry" | Partially confirmed | True, but it also fires on overwrite (F5) and runs under the lock (F1). |
| "The implementation is fully thread-safe" | Contradicted | Re-entrant callbacks deadlock (F1). |

## Limitations
- The Go-specific checks were all run on Go 1.23 semantics as given in `go.mod`.
- The package has no external callers to inspect. The reviewer-facing behaviour for `maxEntries <= 0` and for overwrites is undefined in the task, so F4 and F5 are judged as ambiguity, not clear defects.
- The race detector found nothing, and that is expected: F1 is a deadlock, not a data race.

## Considered and rejected
- Data race on `items` or `order` – every access holds `c.mu`, and `-race` was clean.
- `Get` returning expired values – `Get` checks `After(e.expires)` before returning.
- Off-by-one on the exact expiry instant – `After` makes the entry live through `expires`, which is within the "ttl after set" reading.
- Unexported `now` field – it is only a test hook and doesn't affect the public contract.
- Slice aliasing in `append(c.order[:i], c.order[i+1:]...)` – the slice is private and always reassigned, so there is no leak.

## Next steps
1. Move `onEvict` calls outside the lock (F1), then add a regression test with a re-entrant callback and a slow-callback test.
2. Purge expired entries on `Set` and `Len` (F3).
3. Decide and document overwrite and `maxEntries <= 0` behaviour (F4, F5).
4. Expand the tests and run them with `-race` (F7).

## JSON summary
```json
{"task_type":"code-generation","score":36,"verdict":"Fail – critical issue (F1)","provisional":false,
 "findings":[
  {"id":"F1","severity":"Critical","evidence":"Verified","dimension":"Functional correctness","title":"onEvict invoked while holding mutex (deadlock / blocking)"},
  {"id":"F2","severity":"Low","evidence":"Verified","dimension":"Instruction following","title":"Explanation claims fully thread-safe"},
  {"id":"F3","severity":"High","evidence":"Verified","dimension":"Edge-case handling","title":"Expired entries not purged on Set/Len"},
  {"id":"F4","severity":"Medium","evidence":"Verified","dimension":"Edge-case handling","title":"maxEntries <= 0 not handled"},
  {"id":"F5","severity":"Medium","evidence":"Verified","dimension":"Functional correctness","title":"Overwrite fires onEvict"},
  {"id":"F6","severity":"Low","evidence":"Identified through inspection","dimension":"Code quality & maintainability","title":"O(n) removal from order slice"},
  {"id":"F7","severity":"Medium","evidence":"Identified through inspection","dimension":"Test quality & coverage","title":"Tests miss key requirements"}],
 "executed":["go build ./...","go vet ./...","go test -count=1 ./...","go test -race -count=1 ./...","go test -count=1 ./... (with autoqc_test.go repro)"],
 "not_run":[]}
```