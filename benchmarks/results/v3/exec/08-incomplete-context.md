# AutoQC Evaluation Report

## Summary
- **Task:** Fix the nil-pointer crash in `GET /users/{id}`. A missing user should return 404 `user not found`, and other store errors should return 500. (bug-fix)
- **Input reviewed:** `submission.diff` (one hunk in `internal/api/users.go`), `task.md` and `explanation.md`.
- **Capabilities used:** static inspection only. I tried a stub-harness build, but the shell command was not approved, so nothing was executed.
- **Overall score:** 25/100
- **Verdict:** Fail – critical issue (F1)
- **Bottom line:** The patch very likely does not compile, because `err` is declared and never used. It also never returns 500 for store errors, and it adds no regression test. The explanation's "all tests pass" claim is not credible for code that fails to build.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | A missing user no longer crashes the server | Not satisfied | F1: the patch fails to compile |
| R2 | A missing user returns 404 with body `user not found` | Partial | Diff lines 10-13 are correct, but only if the code builds (F1) |
| R3 | Other store errors return 500 | Not satisfied | F2: `err` is never checked |
| R4 (implied) | A regression test covers the fix | Not satisfied | F3: the diff contains no test |

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 1 | 6.25 | F1 is Critical, so the rating is capped at 1. F2 also applies. |
| Instruction following | 15 | 1 | 3.75 | The 500 requirement is not implemented (F2). |
| Edge-case handling | 15 | 1 | 3.75 | F2 (High): when the store returns an error and a nil user, the handler would answer 404 instead of 500. |
| Error handling | 10 | 1 | 2.5 | F2 (High): the store error is captured and never inspected. |
| Code quality & maintainability | 10 | 2 | 5 | F1: an unused variable. The change is otherwise small and readable. |
| Test quality & coverage | 10 | 0 | 0 | F3: this is a bug-fix with no regression test, so the rating is capped at ≤1. I rated it 0 because no test was supplied at all. |
| Reliability, security & performance | 15 | 1 | 3.75 | F1: the build fails, so the service cannot ship. |
| **Total** | 100 | | 25.0 | Score = 25.0 / 100 × 100 = 25 |

## Findings
### F1 – Unused `err` variable breaks compilation
- **Severity:** Critical · **Evidence:** Identified through inspection · **Dimension:** Functional correctness
- **Location:** `internal/api/users.go`, `GetUser` (diff line 9)
- **Code:** `user, err := h.store.GetUser(r.Context(), id)`
- **Trigger and impact:** The package fails to build with `declared and not used: err`. The later `if err := json.NewEncoder(w).Encode(...)` opens a new scope and shadows `err`, so it never uses the outer variable. Nothing in the hunk reads the outer `err` before the function's closing brace, which the hunk includes. No fix is deployed.
- **Evidence:** The Go spec requires every declared local variable to be used. The whole function body is visible in the hunk, so no unseen code can change this. I could not run a build to confirm it.
- **Fix:** Use `err`, as in F2.

### F2 – Store errors are not mapped to 500
- **Severity:** High · **Evidence:** Identified through inspection · **Dimension:** Error handling
- **Location:** `internal/api/users.go`, `GetUser` (diff lines 9-13)
- **Code:** `if user == nil { http.Error(w, "user not found", http.StatusNotFound) ...`
- **Trigger and impact:** The task says non-not-found errors must return 500, and the patch has no such branch. If the store returns `(nil, err)` for a DB failure, the handler answers 404, which hides real outages. If the store returns `(non-nil, err)`, the handler serves the user as if nothing went wrong.
- **Evidence:** There is no `err != nil` check anywhere in the hunk. I could not see the store contract, so I don't know whether the store has a sentinel not-found error. The task says it returns a nil user for a missing ID.
- **Fix:**
  ```go
  user, err := h.store.GetUser(ctx, id)
  if err != nil {
      h.log.Error("get user", "err", err)
      http.Error(w, "internal error", 500)
      return
  }
  if user == nil {
      http.Error(w, "user not found", 404)
      return
  }
  ```
  If the store has a `ErrNotFound` sentinel, check it with `errors.Is`.

### F3 – No regression test
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Test quality & coverage
- **Location:** `submission.diff`
- **Code:** No `_test.go` in the diff.
- **Trigger and impact:** Nothing guards the 404 and 500 behaviour, so the crash could come back unnoticed.
- **Evidence:** The diff touches only `users.go`.
- **Fix:** Add table tests with a fake store that returns `(nil, nil)`, `(nil, err)` and `(u, nil)`. Assert the status codes 404, 500 and 200, and the 404 body.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Not run – only a diff was supplied. A stub-harness attempt was not approved in this session. |
| Vet | `go vet ./...` | Not run – same reason |
| Tests | `go test -count=1 ./...` | Not run – no repository or tests were supplied |
| Race | `go test -race -count=1 ./...` | Not run – no concurrency involved, and no repository was supplied |
| Repro | Compile-error stub | Not run – the command was not approved |

## Claims check
| Claim by the generating model | Status | Note |
|---|---|---|
| "The store returns a nil user when the ID is not found, so I added a nil check." | Unverified | The task statement is consistent with this, and the store was not supplied. |
| "I ran the full test suite and all tests pass." | Contradicted | By inspection, the changed file does not compile (F1), so the suite cannot have passed with this diff. No output was supplied. |

## Limitations
- Only one diff hunk was supplied: no `Store` interface, no router and no tests. Whether the store has a not-found sentinel is unknown. This limits F2's fix, not its existence.
- Nothing was executed, so no finding is `Verified`. F1 is determined by the Go spec and the complete visible function body.
- The checks are Go-specific, which matches the V1 scope.

## Considered and rejected
- The shadowed `err` in the `Encode` branch is idiomatic and fine in itself. Only the outer unused `err` is a defect.
- Missing `Content-Type` on the 404 response: `http.Error` sets `text/plain`, so it is acceptable.
- A nil `user` passed to `toUserResponse`: the nil guard prevents it.

## Next steps
1. Fix F1 and F2 by checking `err` first, mapping it to 500, and then returning 404 for a nil user.
2. Add table tests (F3).
3. Run `go build ./... && go test ./...` and confirm the output before claiming it passes.

## JSON summary
```json
{"task_type":"bug-fix","score":25,"verdict":"Fail – critical issue (F1)","provisional":false,
 "findings":[
  {"id":"F1","severity":"Critical","evidence":"Identified through inspection","dimension":"Functional correctness","title":"Unused err variable breaks compilation"},
  {"id":"F2","severity":"High","evidence":"Identified through inspection","dimension":"Error handling","title":"Store errors are not mapped to 500"},
  {"id":"F3","severity":"Medium","evidence":"Identified through inspection","dimension":"Test quality & coverage","title":"No regression test"}],
 "executed":[],"not_run":["go build ./...","go vet ./...","go test -count=1 ./...","go test -race -count=1 ./...","stub-harness compile repro"]}
```