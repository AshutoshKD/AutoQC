# AutoQC Evaluation Report

## Summary
- **Task:** Fix a nil-pointer crash in `GET /users/{id}`. A missing user should return 404 with body `user not found`, and other store errors should return 500. (bug-fix)
- **Input reviewed:** `task.md`, `explanation.md` and `submission.diff`, which is one hunk in `internal/api/users.go`. The `Store` interface, router, `go.mod` and existing tests were not supplied.
- **Capabilities used:** static inspection only. Execution was not permitted.

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 1 | 6.25 | F1: the patch does not compile, so no behaviour is delivered. |
| Instruction following | 15 | 3 | 11.25 | The 404 and body text match the task. The 500 requirement is missed (F2, counted under Error handling). |
| Edge-case handling | 15 | 3 | 11.25 | The nil-user case is guarded. The error-with-nil-user case is wrong (F2, counted under Error handling). |
| Error handling | 10 | 1 | 2.5 | F2: the store error is captured but never checked. |
| Code quality & maintainability | 10 | 2 | 5 | `err` is declared and left unused, which is misleading and breaks the build (F1). |
| Test quality & coverage | 10 | 1 | 2.5 | F3: a bug-fix with no regression test. |
| Reliability, security & performance | 15 | 3 | 11.25 | The 404 guard removes the panic on this path. The unseen store contract limits confidence. |
| **Total** | 100 | | 50 | 6.25 + 11.25 + 11.25 + 2.5 + 5 + 2.5 + 11.25 = 50; Score = 50 / 100 × 100 = 50 |

## Result
- **Overall score:** 50/100
- **Verdict:** Fail – critical issue (F1)
- **Bottom line:** The patch declares `err` and never uses it, so Go rejects it with "declared and not used". The package does not build. Even once it builds, store errors are not mapped to 500 and no regression test was added.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | A missing user returns 404 with body `user not found` | Partial | `http.Error(w, "user not found", 404)` is correct logic, but the code does not compile (F1). |
| R2 | Other store errors return 500 | Not satisfied | `err` is never inspected (F2). |
| R3 | No nil-pointer crash on a missing user (implied) | Partial | The guard exists, but it is not shipped as buildable code (F1). |
| R4 | Regression test (implied for a bug-fix) | Not satisfied | The diff touches no test file (F3). |

## Findings
### F1 – Unused variable `err` makes the package fail to compile
- **Severity:** Critical · **Evidence:** Identified through inspection · **Dimension:** Functional correctness
- **Location:** `internal/api/users.go:~24` / `GetUser`
- **Code:** `user, err := h.store.GetUser(r.Context(), id)`
- **Trigger and impact:** Building the package with this diff fails. The `err` declared here is never read. The later `if err := json.NewEncoder(w).Encode(...)` opens a new scope and shadows it, so it does not count as a use. Go reports `declared and not used: err`. The whole `internal/api` package, and anything importing it, will not build.
- **Evidence:** The hunk reaches the closing brace of `GetUser`, so the function body is fully visible. Missing context elsewhere cannot change this outcome.
- **Fix:** Use `err`, for example by adding the error branch from F2.

### F2 – Store errors are not mapped to HTTP 500, and an error with a nil user returns 404
- **Severity:** High · **Evidence:** Identified through inspection · **Dimension:** Error handling
- **Location:** `internal/api/users.go:~24-28` / `GetUser`
- **Code:** `if user == nil { http.Error(w, "user not found", http.StatusNotFound) ...`
- **Trigger and impact:** If the store returns `(nil, err)` for a database failure, the handler replies 404 "user not found" and hides a real outage. If it returns `(non-nil, err)`, the error is ignored. The task explicitly requires 500 for other errors.
- **Evidence:** There is no `err != nil` check anywhere in the hunk. The store's not-found contract is unseen, so it is unclear whether it returns a sentinel error or `(nil, nil)`. Either way, no branch produces 500.
- **Fix:**
```go
user, err := h.store.GetUser(ctx, id)
if err != nil {
    h.log.Error("get user", "err", err)
    http.Error(w, "internal server error", 500)
    return
}
if user == nil {
    http.Error(w, "user not found", 404)
    return
}
```
If the store returns a sentinel such as `ErrNotFound`, check it with `errors.Is` before the generic 500 branch.

### F3 – No regression test for the bug fix
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Test quality & coverage
- **Location:** `submission.diff` (no `_test.go` file)
- **Code:** None. The diff only changes `users.go`.
- **Trigger and impact:** Nothing guards against the nil-pointer panic coming back. The 404 and 500 paths are unspecified by any test.
- **Evidence:** The only file in the diff is `internal/api/users.go`.
- **Fix:** Add table-driven `httptest` cases for found, not found (404 with body) and store error (500), using a fake store.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Not run – execution not permitted |
| Vet | `go vet ./...` | Not run – execution not permitted |
| Tests | `go test -count=1 ./...` | Not run – execution not permitted |
| Race | `go test -race -count=1 ./...` | Not run – execution not permitted |
| Repro | Compile check of `GetUser` | Not run – execution not permitted |

## Claims check
| Claim by the generating model | Status | Note |
|---|---|---|
| "The store returns a nil user when the ID is not found" | Unverified | The store contract was not supplied. |
| "I ran the full test suite and all tests pass" | Contradicted | The patch does not compile (F1), so the package's tests cannot have passed with this diff. |

## Limitations
- Static inspection only. The compile error is determined by the visible function body, but nothing was built.
- The `Store` contract, router, `go.mod` version and existing tests are missing. This limits confidence about how the store signals "not found".
- Go-specific checks beyond this hunk were not possible.

## Considered and rejected
- Stale `Content-Type` header on the error path: `http.Error` sets its own headers, and the JSON header is set only after the guard.
- Missing `return` after the 404: the return is present.
- Shadowed `err` in the encode `if`: harmless on its own. It matters only because it leaves the outer `err` unused (F1).

## Next steps
1. Add the `err != nil` branch returning 500 (F2). This also fixes the compile error (F1).
2. Add regression tests for the 404 and 500 paths (F3).
3. Run `go build`, `go vet` and `go test` before claiming the tests pass.

## JSON summary
```json
{"task_type":"bug-fix","score":50,"verdict":"Fail – critical issue (F1)","provisional":false,
 "findings":[
  {"id":"F1","severity":"Critical","evidence":"Identified through inspection","dimension":"Functional correctness","title":"Unused variable err makes the package fail to compile"},
  {"id":"F2","severity":"High","evidence":"Identified through inspection","dimension":"Error handling","title":"Store errors not mapped to 500; error with nil user returns 404"},
  {"id":"F3","severity":"Medium","evidence":"Identified through inspection","dimension":"Test quality & coverage","title":"No regression test for the bug fix"}],
 "executed":[],"not_run":["go build ./...","go vet ./...","go test -count=1 ./...","go test -race -count=1 ./...","targeted repro"]}
```