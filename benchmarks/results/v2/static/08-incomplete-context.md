# AutoQC Evaluation Report

## Summary
- **Task:** Fix a nil pointer dereference in `GET /users/{id}`. A missing user must return 404 `user not found`, and other store errors must return 500. (bug-fix)
- **Input reviewed:** `task.md`, `explanation.md` and `submission.diff`, one hunk in `internal/api/users.go` (`GetUser`). The hunk runs to the closing brace, so the whole function body is visible.
- **Capabilities used:** static inspection only. Execution was not permitted.
- **Overall score:** 39/100
- **Verdict:** Fail – critical issue (F1)
- **Bottom line:** The patch most likely does not compile, because `err` is declared and never used in the function's outer scope. Even with that fixed, the required 500 path is missing, and the patch adds no regression test. The claim that "all tests pass" is contradicted by the code.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | Missing user must not crash the server (no nil dereference) | Partial | The nil check at diff line 10 guards the dereference, but the code does not compile (F1). |
| R2 | A missing user returns HTTP 404 with body `user not found` | Partial | `http.Error(w, "user not found", 404)` is correct. However, any store error that returns a nil user also gets 404, which is wrong (F2). |
| R3 | Other store errors return HTTP 500 | Not satisfied | `err` is never inspected (F2). |
| R4 (implied) | A regression test for the bug | Not satisfied | The diff has no test file (F3). |
| R5 (implied) | The change compiles and builds | Not satisfied | F1. |

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 1 | 6.25 | F1 (Critical) caps this at 1. The 500 requirement is also unmet (F2). |
| Instruction following | 15 | 2 | 7.5 | The explicit 500 requirement is violated (F2). The 404 text and status match the task. |
| Edge-case handling | 15 | 2 | 7.5 | The nil user is handled, but store errors that return a nil user are mapped to 404 (F2). |
| Error handling | 10 | 1 | 2.5 | `err` is captured but never checked (F2, High, which caps this at 2). The 500 path is entirely absent and the unused variable breaks the build (F1), so I rated it 1. |
| Code quality & maintainability | 10 | 2 | 5 | An unused variable is a misleading, non-compiling construct (F1). |
| Test quality & coverage | 10 | 1 | 2.5 | A bug-fix task is never N/A here. There is no regression test (F3). |
| Reliability, security & performance | 15 | 2 | 7.5 | Genuine store failures are reported as "not found" or ignored. There are no races or leaks. |
| **Total** | 100 | | 38.75 | Score = 38.75 / 100 × 100 = 39 |

## Findings
### F1 – `err` declared and not used: the patch does not compile
- **Severity:** Critical · **Evidence:** Identified through inspection · **Dimension:** Functional correctness
- **Location:** `internal/api/users.go`, `GetUser` (diff lines 9–10)
- **Code:** `user, err := h.store.GetUser(r.Context(), id)` followed by `if user == nil {…}`
- **Trigger and impact:**
  - **Trigger:** Any build of the package.
  - **Impact:** The outer `err` is never read. The later `if err := json.NewEncoder(w).Encode(...)` declares a new `err` in its own `if` scope, so it does not use the outer one. Go rejects this with `declared and not used: err`, and the package fails to build.
- **Evidence:** The whole function body is visible in the hunk, so no unseen code can use `err`. The Go rules decide the outcome.
- **Fix:** Check `err` before the nil check, as in F2.

### F2 – Store errors are not mapped to 500
- **Severity:** High · **Evidence:** Identified through inspection · **Dimension:** Error handling
- **Location:** `GetUser`, diff lines 9–13
- **Code:** `if user == nil { http.Error(w, "user not found", http.StatusNotFound) ...`
- **Trigger and impact:**
  - **Trigger:** The store returns `(nil, err)` for a DB failure.
  - **Impact:** The handler returns 404 "user not found" instead of 500, so a real outage looks like a missing user.
  - **Second case:** If the store returns `(non-nil, err)`, the error is silently ignored.
- **Evidence:** Nothing in the function reads `err` except the shadowed one inside the encode block. The task requires 500 for other errors.
- **Fix:**
  ```go
  user, err := h.store.GetUser(ctx, id)
  if err != nil {
      // if the store has a sentinel (e.g. ErrNotFound), use errors.Is for 404
      http.Error(w, "internal server error", 500)
      return
  }
  if user == nil {
      http.Error(w, "user not found", 404)
      return
  }
  ```
  Confirm the store's not-found contract (nil user, a sentinel error, or both).

### F3 – No regression test
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Test quality & coverage
- **Location:** the diff touches only `users.go`
- **Trigger and impact:** Nothing guards the 404 or 500 behaviour, so a regression would go unnoticed.
- **Fix:** Add table tests with a fake `Store` that returns `(nil, nil)`, `(nil, err)` and `(user, nil)`. Assert the status code and body for each.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Not run – execution not permitted |
| Vet | `go vet ./...` | Not run – execution not permitted |
| Tests | `go test -count=1 ./...` | Not run – execution not permitted |
| Race | `go test -race -count=1 ./...` | Not run – execution not permitted |
| Repro | n/a | Not run – no execution. F1 is determined by Go's unused-variable rule. |

## Claims check
| Claim by the generating model | Status | Note |
|---|---|---|
| "The store returns a nil user when the ID is not found" | Unverified | The `Store` implementation was not supplied. |
| "I ran the full test suite and all tests pass" | Contradicted | The package would not compile (F1), so the suite cannot pass. No test output was supplied. |

## Limitations
- Only the diff was supplied. I did not see the `Store` interface, the router, any existing tests, or `go.mod`, so the Go version is unknown.
- Nothing was executed.
- The not-found contract is unknown, so the exact 404 versus 500 mapping in F2 depends on it. F1 does not depend on any unseen code.

## Considered and rejected
- A typed-nil `*User` assigned to an interface: `user` is a concrete pointer type from the visible usage, so `user == nil` is valid.
- Missing `return` after `http.Error`: it is present.
- `json.Encode` error handling: it is logged, which is acceptable for a handler that has already begun writing.
- Content-Type of the 404 response: `http.Error` sets `text/plain`, which matches the plain-text body the task specifies.

## Next steps
1. Fix F1 and F2 together by checking `err` first and mapping it to 500.
2. Add table tests (F3) and run `go build`, `go vet` and `go test`.
3. Confirm how the store signals "not found".

## JSON summary
```json
{"task_type":"bug-fix","score":39,"verdict":"Fail – critical issue (F1)","provisional":false,
 "findings":[
  {"id":"F1","severity":"Critical","evidence":"Identified through inspection","dimension":"Functional correctness","title":"err declared and not used: patch does not compile"},
  {"id":"F2","severity":"High","evidence":"Identified through inspection","dimension":"Error handling","title":"Store errors not mapped to 500"},
  {"id":"F3","severity":"Medium","evidence":"Identified through inspection","dimension":"Test quality & coverage","title":"No regression test"}],
 "executed":[],"not_run":["go build ./...","go vet ./...","go test -count=1 ./...","go test -race -count=1 ./..."]}
```