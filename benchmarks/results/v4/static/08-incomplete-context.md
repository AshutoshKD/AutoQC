# AutoQC Evaluation Report

## Summary
- **Task:** Fix the nil-pointer crash in `GET /users/{id}`. A missing user should return 404 with body `user not found`, and other store errors should return 500. (bug-fix)
- **Input reviewed:** `task.md`, `explanation.md` and `submission.diff` (one hunk in `internal/api/users.go`). The `Store` interface, router, `go.mod` and existing tests were not supplied.
- **Capabilities used:** static inspection only. Execution was not permitted.

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 1 | 6.25 | F1: the patch does not compile. F2: the 500 path is not implemented. Critical caps the rating at 1. |
| Instruction following | 15 | 2 | 7.5 | The explicit "other errors → 500" requirement is violated (F2). |
| Edge-case handling | 15 | 2 | 7.5 | A store that returns `(nil, err)` gets 404 instead of 500 (F2). The nil-user crash itself is handled. |
| Error handling | 10 | 1 | 2.5 | F2: `err` is captured and never inspected, so store errors are swallowed. |
| Code quality & maintainability | 10 | 2 | 5 | F1: a declared but unused variable shows the change was not checked. |
| Test quality & coverage | 10 | 1 | 2.5 | F3: there is no regression test, and this is a bug-fix task. |
| Reliability, security & performance | 15 | 3 | 11.25 | There is no crash, race or leak in the intended logic. Backend failures are misreported as "not found" (F2). |
| **Total** | 100 | | 42.5 | Score = 42.5 / 100 × 100 = 43 |

## Result
- **Overall score:** 43/100
- **Verdict:** Fail – critical issue (F1)
- **Bottom line:** The patch declares `err` and never uses it, so the package fails to compile. Even with that fixed, store errors are never mapped to 500, which the task explicitly required.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | A missing user returns 404 with body `user not found` | Partial | The nil check and `http.Error` are correct, but the code does not compile (F1). |
| R2 | Other store errors return 500 | Not satisfied | F2: `err` is never inspected. |
| R3 (implied) | No nil dereference on a missing user | Partial | The nil guard is present, but the code does not compile (F1). |
| R4 (implied) | The change builds and a regression test covers it | Not satisfied | F1 and F3. |

## Findings
### F1 – Unused variable `err` causes a compile error
- **Severity:** Critical · **Evidence:** Identified through inspection · **Dimension:** Functional correctness
- **Location:** `internal/api/users.go:~23`, `GetUser`
- **Code:** `user, err := h.store.GetUser(r.Context(), id)`
- **Trigger and impact:** Any build of the package fails with `declared and not used: err`. The only later `err` is `if err := json.NewEncoder(w).Encode(...)`, which is a new variable scoped to that `if`. The outer `err` is never read.
- **Evidence:** The hunk runs through the closing brace of `GetUser`, so the whole function body is visible. Go reports an unused local variable as a compile error. This is not a guess about unseen code.
- **Fix:** Use `err` before the nil check, as in F2.

### F2 – Store errors are not mapped to 500, and a `(nil, err)` result becomes 404
- **Severity:** High · **Evidence:** Identified through inspection · **Dimension:** Error handling
- **Location:** `internal/api/users.go:~23-27`
- **Code:** `if user == nil { http.Error(w, "user not found", http.StatusNotFound) ... }`
- **Trigger and impact:** If the store returns `(nil, someDBError)`, for example on a connection failure, the handler replies 404 "user not found". If a store returned `(non-nil, err)`, the error would be ignored completely. The task requires 500 for non-missing errors.
- **Evidence:** There is no branch on `err` anywhere in the function. The not-found signal is inferred only from `user == nil`.
- **Fix:**
  ```go
  user, err := h.store.GetUser(ctx, id)
  if err != nil {
      if errors.Is(err, store.ErrNotFound) { 404 } else { log; 500 }
      return
  }
  if user == nil { 404; return }
  ```
  Use whatever not-found convention the store actually defines.

### F3 – No regression test
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Test quality & coverage
- **Location:** `submission.diff` (no `_test.go` change)
- **Code:** None. The diff touches only `users.go`.
- **Trigger and impact:** Nothing guards the 404 or 500 behaviour. This is a bug-fix task, so a missing regression test is rated ≤ 1.
- **Evidence:** The diff contains a single file.
- **Fix:** Add table-driven handler tests for not-found, store error and success, using a fake store.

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
| "The store returns a nil user when the ID is not found" | Unverified | The store code was not supplied. |
| "I ran the full test suite and all tests pass" | Contradicted | The patch contains a compile error (F1), so the package's tests could not have run and passed. This is an inference from the code, not from execution. |

## Limitations
- This is a diff-only review with no execution. The `Store` contract, whether a not-found sentinel error exists, `go.mod` and the existing tests were not visible.
- F1 does not depend on unseen code. The unused variable is fully determined by the visible function body.

## Considered and rejected
- A claim that `if err := ...` reuses the outer `err` – rejected, because `:=` in the `if` creates a new variable. This is why F1 stands.
- Nil-check ordering and a possible typed-nil interface – not reportable without seeing the `Store` return type.
- Missing `Content-Type` on the error response – `http.Error` sets `text/plain`, which is acceptable for the requested body.

## Next steps
1. Use `err` correctly: branch on not-found versus other errors and return 500 for the rest (F1 and F2).
2. Add handler regression tests for 404, 500 and 200 (F3).
3. Build and test before claiming that tests pass.

## JSON summary
```json
{"task_type":"bug-fix","score":43,"verdict":"Fail – critical issue (F1)","provisional":false,
 "findings":[
  {"id":"F1","severity":"Critical","evidence":"Identified through inspection","dimension":"Functional correctness","title":"Unused variable err causes compile error"},
  {"id":"F2","severity":"High","evidence":"Identified through inspection","dimension":"Error handling","title":"Store errors not mapped to 500; (nil, err) returns 404"},
  {"id":"F3","severity":"Medium","evidence":"Identified through inspection","dimension":"Test quality & coverage","title":"No regression test"}],
 "executed":[],"not_run":["go build ./...","go vet ./...","go test -count=1 ./...","go test -race -count=1 ./..."]}
```