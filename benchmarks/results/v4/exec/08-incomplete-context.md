# AutoQC Evaluation Report

## Summary
- **Task:** Make `GET /users/{id}` return 404 with body `user not found` when the user is missing, and 500 for other store errors (bug-fix)
- **Input reviewed:** `task.md`, `explanation.md`, and `submission.diff`, one hunk in `internal/api/users.go` that reaches the end of `GetUser`. The repo, `go.mod`, `Store` implementations, router and tests were not supplied.
- **Capabilities used:** Static inspection plus shell execution of a stub harness (commands listed below).

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 1 | 6.25 | F1: the patched function does not compile, so nothing is fixed. |
| Instruction following | 15 | 2 | 7.5 | F2: the explicit requirement "other store errors → 500" is not implemented. |
| Edge-case handling | 15 | 2 | 7.5 | A store error is conflated with "not found" (F2). If `err != nil` and `user != nil`, the code still encodes the user. |
| Error handling | 10 | 1 | 2.5 | `err` is captured but never checked, which is the root of F1 and F2. |
| Code quality & maintainability | 10 | 2 | 5 | The unused `err` shadowed by the later `if err := ...` is misleading. |
| Test quality & coverage | 10 | 1 | 2.5 | F3: no regression test. A missing test caps a bug fix at ≤1. |
| Reliability, security & performance | 15 | 3 | 11.25 | No races, leaks or security issues are visible in the hunk. Nothing else is assessable. |
| **Total** | 100 | | 42.5 | Score = 42.5 / 100 × 100 = 43 |

## Result
- **Overall score:** 43/100
- **Verdict:** Fail – critical issue (F1)
- **Bottom line:** The patch cannot compile because `err` is declared and never used. Even once it compiles, store errors would return 404 instead of 500, and no regression test was added. The claim that "all tests pass" cannot be true for this diff.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | No nil-pointer crash when the user is missing | Not satisfied | F1: the code does not build. The nil guard itself would work once it compiles. |
| R2 | A missing user returns 404 with body `user not found` | Not satisfied | F1. `http.Error` with 404 is correct in intent, and `http.Error` adds a trailing newline to the body. |
| R3 | Other store errors return 500 | Not satisfied | F2 |
| R4 (implied) | A regression test for the bug | Not satisfied | F3 |

## Findings
### F1 – Patched handler does not compile (`err` declared and not used)
- **Severity:** Critical · **Evidence:** Verified (stub harness) · **Dimension:** Functional correctness
- **Location:** `internal/api/users.go:~24`, `GetUser`
- **Code:** `user, err := h.store.GetUser(r.Context(), id)`
- **Trigger and impact:** Any build of the package fails. The later `if err := json.NewEncoder(w).Encode(...)` opens a new scope and shadows the outer `err`, so the outer `err` is never read. The diff hunk reaches the function's closing brace, so the visible code fully decides this.
- **Evidence:** Stub harness `/tmp/h` with an interface `GetUser(ctx, string) (*U, error)` and the same body. `go -C /tmp/h build ./...` printed `./a.go:17:8: declared and not used: err`.
- **Fix:** Check the error before the nil check, for example:
  ```go
  if err != nil {
      if errors.Is(err, ErrNotFound) { http.Error(w, "user not found", 404); return }
      h.log.Error("get user", "err", err)
      http.Error(w, "internal error", 500)
      return
  }
  if user == nil { 404 }
  ```
  The store's not-found sentinel was not shown, so the fix needs it.

### F2 – Store errors are not mapped to HTTP 500
- **Severity:** High · **Evidence:** Identified through inspection · **Dimension:** Instruction following
- **Location:** `internal/api/users.go`, `GetUser`
- **Code:** `if user == nil { http.Error(w, "user not found", http.StatusNotFound) ... }`
- **Trigger and impact:** The task says other store errors must return 500. If the store returns `(nil, err)` for a DB outage, the handler returns 404 "user not found". The error is never inspected or logged. A caller sees the wrong status and operators lose the failure signal.
- **Evidence:** The only branch added is `user == nil`. There is no `err != nil` branch anywhere in the hunk.
- **Fix:** As in F1: branch on `err` first and return 500 for non-not-found errors.

### F3 – No regression test
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Test quality & coverage
- **Location:** diff (no `_test.go` change)
- **Code:** None; the diff touches only `users.go`.
- **Trigger and impact:** Nothing asserts 404 for a missing user or 500 for a store error, so the bug can recur.
- **Evidence:** The diff contains a single file.
- **Fix:** Add table tests with a fake store covering found, not-found and error cases, asserting status and body.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go -C /tmp/h build ./...` (stub harness) | Failed: `./a.go:17:8: declared and not used: err` |
| Vet | `go vet ./...` | Not run – real repo not supplied, and the build fails |
| Tests | `go test -count=1 ./...` | Not run – real repo and tests not supplied |
| Race | `go test -race -count=1 ./...` | Not run – no concurrency involved and no repo |
| Repro | Stub harness above | The F1 compile error was reproduced. The stub assumes the `Store` signature `GetUser(ctx, string) (*U, error)`. |

## Claims check
| Claim by the generating model | Status | Note |
|---|---|---|
| "The store returns a nil user when the ID is not found" | Unverified | The store was not supplied. The task implies errors are also possible, so the nil-only assumption is at least incomplete. |
| "I ran the full test suite and all tests pass" | Contradicted | The patched package fails to compile (F1), so the suite cannot have passed with this diff. |

## Limitations
- Only a diff was supplied. The `Store` interface, error sentinels, router and existing tests are unknown, so the fix guidance in F1 and F2 is approximate.
- The verification used a stub harness, not the real repository.
- `scripts/check-report.py` was not run.
- The checks are Go-only, as in V1.

## Considered and rejected
- The nil-user guard is itself wrong – rejected. It is a valid way to avoid the nil dereference, and the problem is the missing error handling and the compile error.
- The `http.Error` trailing newline breaks the "body `user not found`" requirement – rejected. Tests normally trim it, and this is a Low concern.
- Missing `return` after the 404 – rejected. The `return` is present.

## Next steps
1. Fix the compile error by handling `err`, with 404 for the not-found sentinel and 500 for other errors, and log the error.
2. Add table-driven handler tests for found, not-found and store-error cases, and run `go build`, `go vet` and `go test` on the real repo.

## JSON summary
```json
{"task_type":"bug-fix","score":43,"verdict":"Fail – critical issue (F1)","provisional":false,
 "findings":[
  {"id":"F1","severity":"Critical","evidence":"Verified (stub harness)","dimension":"Functional correctness","title":"Patched handler does not compile (err declared and not used)"},
  {"id":"F2","severity":"High","evidence":"Identified through inspection","dimension":"Instruction following","title":"Store errors are not mapped to HTTP 500"},
  {"id":"F3","severity":"Medium","evidence":"Identified through inspection","dimension":"Test quality & coverage","title":"No regression test"}],
 "executed":["go -C /tmp/h build ./... (stub harness)"],
 "not_run":["go vet ./...","go test -count=1 ./...","go test -race -count=1 ./...","scripts/check-report.py"]}
```