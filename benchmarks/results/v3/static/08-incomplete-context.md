# AutoQC Evaluation Report

## Summary
- **Task:** Fix the nil-pointer crash in `GET /users/{id}`. A missing user should return 404 `user not found`, and other store errors should return 500. (bug-fix)
- **Input reviewed:** `submission.diff` (one hunk in `internal/api/users.go`), `task.md` and `explanation.md`.
- **Capabilities used:** static inspection only. Execution was not permitted.
- **Overall score:** 49/100
- **Verdict:** Fail – critical issue (F1)
- **Bottom line:** The patch declares `err` and never uses it, so the package does not compile. The 500 requirement is not implemented at all. Store errors would return 404 or fall through to encoding. No regression test was added.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | Missing user returns 404 with body `user not found` | Partial | The `user == nil` branch is correct, but the code does not compile (F1). |
| R2 | Other store errors return 500 | Not satisfied | `err` is never checked (F1, F2). |
| R3 | No nil-pointer crash (root cause) | Partial | The nil guard is present, but it does not compile (F1). |
| R4 (implied) | Regression test for the bug | Not satisfied | The diff has no test (F3). |

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 1 | 6.25 | F1 is Critical (does not compile), and F2 means R2 is unmet. |
| Instruction following | 15 | 2 | 7.5 | The explicit 500 requirement is ignored (F2). |
| Edge-case handling | 15 | 3 | 11.25 | The nil user is handled. A `(nil, err)` result is mishandled, but that is counted under F2. |
| Error handling | 10 | 2 | 5 | F2 is High: the store error is captured but never checked, and is conflated with not-found. |
| Code quality & maintainability | 10 | 2 | 5 | The unused variable (F1) and the misleading `err :=` are the only quality problems. |
| Test quality & coverage | 10 | 1 | 2.5 | F3: a bug-fix with no regression test is capped at ≤1. |
| Reliability, security & performance | 15 | 3 | 11.25 | There are no race, leak or security concerns in the visible code. |
| **Total** | 100 | | 48.75 | Score = 48.75 / 100 × 100 = 49 |

## Findings
### F1 – Unused variable `err` makes the package fail to compile
- **Severity:** Critical · **Evidence:** Identified through inspection · **Dimension:** Functional correctness
- **Location:** `internal/api/users.go:~23` / `GetUser`
- **Code:** `user, err := h.store.GetUser(r.Context(), id)`
- **Trigger and impact:** Building the `api` package fails with `declared and not used: err`. The later `if err := json.NewEncoder(w).Encode(...)` declares a new `err` in its own scope. The outer `err` is therefore never read.
- **Evidence:** The hunk shows the whole function body up to its closing brace. No other use of the outer `err` exists, and Go rejects unused local variables.
- **Fix:** Use the error, for example `if err != nil { log; http.Error(w, "internal server error", 500); return }`.

### F2 – Store errors are not mapped to 500
- **Severity:** High · **Evidence:** Identified through inspection · **Dimension:** Error handling
- **Location:** `GetUser`
- **Code:** `if user == nil { http.Error(w, "user not found", http.StatusNotFound) ... }`
- **Trigger and impact:** If the store returns `(nil, err)` on a DB failure, the handler answers 404 `user not found` instead of 500. The task says other errors must return 500.
- **Evidence:** The only branch is on `user == nil`, so `err` never influences the response. If the store returns a non-nil user together with an error, the handler would encode that user and return 200.
- **Fix:** Check `err` first. If it is a not-found sentinel (`errors.Is`), return 404. Otherwise return 500. Keep the nil check as a guard. The sentinel is not visible in the diff.

### F3 – No regression test
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Test quality & coverage
- **Location:** diff (no `_test.go` file)
- **Code:** None
- **Trigger and impact:** Nothing exercises the missing-user case or the error case, so the bug can return unnoticed.
- **Evidence:** The diff touches only `users.go`.
- **Fix:** Add table-driven handler tests with a fake store. They should cover found (200), not found (404 with body) and store error (500).

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Not run – execution not permitted |
| Vet | `go vet ./...` | Not run – execution not permitted |
| Tests | `go test -count=1 ./...` | Not run – execution not permitted |
| Race | `go test -race -count=1 ./...` | Not run – execution not permitted |
| Repro | n/a | Not run – execution not permitted |

## Claims check
| Claim by the generating model | Status | Note |
|---|---|---|
| "The store returns a nil user when the ID is not found" | Unverified | The `Store` implementation was not supplied. |
| "I ran the full test suite and all tests pass" | Contradicted | The patched package cannot compile (F1), so tests for it cannot pass. No new tests were added. |

## Limitations
- Only the diff was supplied. The `Store` interface, its not-found convention (nil user or sentinel error), the router and the existing tests were not visible.
- Nothing was executed, so no finding is `Verified`. F1 is determined by a language rule and is certain from the visible code.
- Go version unknown. It does not affect any finding.

## Considered and rejected
- Possible shadowing of `err` in the encode `if` – this is legal Go. It is the cause of F1, not a separate defect.
- Missing `Content-Type` on the error response – `http.Error` sets `text/plain`, which is acceptable.
- A nil `h.log` – the logger call is pre-existing and out of scope.

## Next steps
1. Handle `err` (404 for not-found, 500 otherwise). This also fixes the compile error.
2. Add handler tests for the 200, 404 and 500 cases.
3. Run `go build`, `go vet` and `go test` before claiming the tests pass.

## JSON summary
```json
{"task_type":"bug-fix","score":49,"verdict":"Fail – critical issue (F1)","provisional":false,
 "findings":[
  {"id":"F1","severity":"Critical","evidence":"Identified through inspection","dimension":"Functional correctness","title":"Unused variable err makes the package fail to compile"},
  {"id":"F2","severity":"High","evidence":"Identified through inspection","dimension":"Error handling","title":"Store errors are not mapped to 500"},
  {"id":"F3","severity":"Medium","evidence":"Identified through inspection","dimension":"Test quality & coverage","title":"No regression test"}],
 "executed":[],"not_run":["go build ./...","go vet ./...","go test -count=1 ./...","go test -race -count=1 ./..."]}
```