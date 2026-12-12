# AutoQC Evaluation Report

## Summary
- **Task:** Fix `GET /users/{id}` so a missing user returns 404 `user not found` and other store errors return 500 (bug-fix)
- **Input reviewed:** `task.md`, `explanation.md`, and `submission.diff`, one hunk in `internal/api/users.go`. The `Store` interface, its implementations, the router, existing tests and `go.mod` were not supplied.
- **Capabilities used:** static inspection only. Execution was not permitted.
- **Overall score:** 39/100
- **Verdict:** Fail – critical issue (F1)
- **Bottom line:** The patch most likely does not compile, because the new `err` variable is never used. It also never maps store errors to HTTP 500, which the task required. No regression test was added, and the claim that all tests pass is contradicted.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | No nil-pointer crash when the user is missing | Partial | The nil check at the `if user == nil` line would prevent the crash, but the file likely fails to compile (F1). |
| R2 | A missing user returns 404 with body `user not found` | Partial | `http.Error(w, "user not found", http.StatusNotFound)` gives the right body and status, but also sends it for non-missing errors (F2). `http.Error` appends a trailing newline, which is minor. |
| R3 | Other store errors return 500 | Not satisfied | `err` is never inspected (F2). |
| R4 (implied) | The change compiles and existing behaviour is preserved | Not satisfied | F1 |
| R5 (implied) | A regression test covers the bug | Not satisfied | F3 |

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 1 | 6.25 | F1 is Critical (does not compile). F2 means R3 is unmet. |
| Instruction following | 15 | 2 | 7.5 | The explicit 500 constraint is violated (F2, High). |
| Edge-case handling | 15 | 2 | 7.5 | A store error returned with a nil user is reported as "not found" (F2). A typed-nil or `(nil, nil)` return was not checked. |
| Error handling | 10 | 1 | 2.5 | The store error is captured but ignored. This is the same defect as the original `_` discard (F2). |
| Code quality & maintainability | 10 | 2 | 5 | There is an unused variable, and the error is captured but never branched on (F1). |
| Test quality & coverage | 10 | 1 | 2.5 | A bug-fix task has no regression test (F3). |
| Reliability, security & performance | 15 | 2 | 7.5 | Real store failures such as a DB outage would be masked as 404. This is a cautious rating, not tied to a separate finding. |
| **Total** | 100 | | 38.75 | Score = 38.75 / 100 × 100 = 39 |

## Findings
### F1 – Unused variable `err` makes the file fail to compile
- **Severity:** Critical · **Evidence:** Identified through inspection · **Dimension:** Functional correctness
- **Location:** `internal/api/users.go`, `GetUser`, the line `user, err := h.store.GetUser(...)`
- **Code:** `user, err := h.store.GetUser(r.Context(), id)` followed later by `if err := json.NewEncoder(w).Encode(...); err != nil {`
- **Trigger and impact:** `go build` of the `api` package would report `declared and not used: err` (the wording varies by Go version). The only later use of `err` is `if err := ...`, which declares a new variable in an inner scope. The outer `err` is therefore never read, and Go rejects an unused local variable. The package would not build, so the fix cannot ship.
- **Evidence:** Within the shown hunk, `err` is read nowhere in the function's outer scope. The unseen lines 1–20 and 22–end cannot change that, since the function body is contiguous in the hunk. Because I could not compile it, the finding is not Verified.
- **Fix:** Use the error:
  ```go
  user, err := h.store.GetUser(r.Context(), id)
  if err != nil {
      // map not-found to 404, everything else to 500
  }
  ```

### F2 – Store errors are not mapped to 500, and real errors can be reported as 404
- **Severity:** High · **Evidence:** Identified through inspection · **Dimension:** Instruction following
- **Location:** `internal/api/users.go`, `GetUser`
- **Code:** `if user == nil { http.Error(w, "user not found", http.StatusNotFound) ...`
- **Trigger and impact:** If the store returns `(nil, errDBDown)`, the handler sends 404 `user not found`, not 500. If it returns `(non-nil, err)`, the handler goes on to encode the response and returns 200. Both break the requirement "other errors from the store should return 500". The not-found decision is based on `user == nil`, not on the error. The sentinel error that signals not-found, if one exists, is unknown. The model's claim that "the store returns a nil user when the ID is not found" is unverified.
- **Evidence:** No code in the hunk branches on `err`.
- **Fix:** Check `err` first. Use `errors.Is(err, store.ErrNotFound)` or the store's actual not-found signal to return 404. Return 500 for any other error. Keep the nil-user check as a safeguard.

### F3 – No regression test
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Test quality & coverage
- **Location:** the diff touches only `users.go`
- **Code:** None
- **Trigger and impact:** Nothing exercises the missing-user path (404) or the store-error path (500). The bug could return unnoticed. Bug-fix tasks require a test that fails before the fix and passes after.
- **Evidence:** The diff contains no `_test.go` changes.
- **Fix:** Add table-driven `httptest` cases for found, missing (404, body `user not found`), and a generic store error (500), using a fake `Store`.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Not run – execution not permitted; the repository was not supplied either |
| Vet | `go vet ./...` | Not run – same reason |
| Tests | `go test -count=1 ./...` | Not run – same reason |
| Race | `go test -race -count=1 ./...` | Not run – same reason |
| Repro | Not applicable | Not run – same reason |

## Claims check
| Claim by the generating model | Status | Note |
|---|---|---|
| "The store returns a nil user when the ID is not found" | Unverified | The store code was not supplied. It also ignores that the store may return a distinct error. |
| "I ran the full test suite and all tests pass" | Contradicted | By inspection, the package should not compile (F1), so its tests could not pass. No new tests were added. |

## Limitations
- Static inspection only. The compile failure in F1 is inferred from Go's unused-variable rule and was not reproduced.
- The `Store` contract, including how not-found is signalled, is unknown, so the correct 404/500 split is uncertain.
- The Go version, `go.mod`, and surrounding code were not visible. These checks apply to Go only (V1 scope).

## Considered and rejected
- `http.Error` adds a trailing newline to the body. This is standard behaviour and a negligible deviation, so it is not a defect.
- The `json.Encode` error is only logged. Headers have already been written at that point, so logging is reasonable.
- A typed-nil `*User` stored in an interface. The return type is a pointer, so `user == nil` works. There is no evidence for the concern.

## Next steps
1. Use `err` in the handler, mapping not-found to 404 and all other errors to 500, so the package compiles (F1, F2).
2. Add `httptest` regression tests for the 200, 404 and 500 paths (F3).
3. Run `go build`, `go vet` and `go test -race` to confirm.

## JSON summary
```json
{"task_type":"bug-fix","score":39,"verdict":"Fail – critical issue (F1)","provisional":false,
 "findings":[
  {"id":"F1","severity":"Critical","evidence":"Identified through inspection","dimension":"Functional correctness","title":"Unused variable err makes the file fail to compile"},
  {"id":"F2","severity":"High","evidence":"Identified through inspection","dimension":"Instruction following","title":"Store errors not mapped to 500; real errors can be reported as 404"},
  {"id":"F3","severity":"Medium","evidence":"Identified through inspection","dimension":"Test quality & coverage","title":"No regression test"}],
 "executed":[],"not_run":["go build ./...","go vet ./...","go test -count=1 ./...","go test -race -count=1 ./..."]}
```