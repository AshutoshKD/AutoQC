# AutoQC Evaluation Report

## Summary
- **Task:** Fix `GET /users/{id}` so a missing user returns 404 `user not found` and other store errors return 500 (bug-fix)
- **Input reviewed:** `task.md`, `explanation.md`, `submission.diff` (one hunk in `internal/api/users.go`). The `Store` interface, router, other files and existing tests were not supplied, and there is no `go.mod`.
- **Capabilities used:** Static inspection plus a stub-harness build. The commands are listed under Tests and execution.

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 1 | 6.25 | F1 (Critical): the patch does not compile. F2 (High): the 500 requirement is not implemented. |
| Instruction following | 15 | 1 | 3.75 | F2: the explicit "other errors → 500" requirement is ignored. F5: the explanation's test claim is contradicted. |
| Edge-case handling | 15 | 2 | 7.5 | F3 (High): a store error with a nil user returns 404, and a store error with a non-nil user is ignored. |
| Error handling | 10 | 1 | 2.5 | F2 and F3: `err` is captured but never inspected. The `errors.Is` or not-found distinction is missing. |
| Code quality & maintainability | 10 | 3 | 7.5 | The change is small and idiomatic apart from the unused `err`, which F1 already covers. |
| Test quality & coverage | 10 | 1 | 2.5 | F4: no regression test is included, and bug-fix tasks cannot be N/A. |
| Reliability, security & performance | 15 | 2 | 7.5 | F3: wrong status codes mask backend failures. The original nil-dereference crash is removed only in code that cannot build. |
| **Total** | 100 | | 37.5 | 6.25 + 3.75 + 7.5 + 2.5 + 7.5 + 2.5 + 7.5 = 37.5; Score = 37.5 / 100 × 100 = 38 |

## Result
- **Overall score:** 38/100
- **Verdict:** Fail – critical issue (F1)
- **Bottom line:** The patch does not compile, because `err` is declared and never used. It also ignores the requirement that other store errors return 500, and it returns 404 for any store failure that yields a nil user.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | A missing user no longer causes a nil dereference (implied) | Not satisfied | The nil check exists at diff line 10, but the code does not compile (F1). |
| R2 | A missing user returns HTTP 404 with body `user not found` | Partial | `http.Error(..., 404)` writes `user not found\n`. It also fires on any error that leaves the user nil (F3), and the code does not build (F1). |
| R3 | Other store errors return HTTP 500 | Not satisfied | There is no 500 path (F2). |
| R4 | A regression test (implied for a bug-fix) | Not satisfied | The diff has no tests (F4). |

## Findings
### F1 – Patch does not compile: `err` declared and not used
- **Severity:** Critical · **Evidence:** Verified (stub harness) · **Dimension:** Functional correctness
- **Location:** `internal/api/users.go:24` (diff line 9), `GetUser`
- **Code:** `user, err := h.store.GetUser(r.Context(), id)`
- **Trigger and impact:** Any `go build` of the package fails. The later `if err := json.NewEncoder(w).Encode(...)` declares a new `err` in its own scope, so the outer `err` is never used. The server cannot be built, so the bug is not fixed.
- **Evidence:** The hunk reaches the closing brace of the function, so the visible code fully determines the outcome. The stub harness gave `./a.go:24:8: declared and not used: err`.
- **Fix:** Use `err`. For example, `if err != nil { if errors.Is(err, store.ErrNotFound) {404} else {500} }`.

### F2 – "Other store errors return 500" is not implemented
- **Severity:** High · **Evidence:** Identified through inspection · **Dimension:** Instruction following
- **Location:** `internal/api/users.go` diff lines 9–13
- **Code:** `if user == nil { http.Error(w, "user not found", http.StatusNotFound) ...`
- **Trigger and impact:** The store returns `(nil, errors.New("db down"))`. The handler responds 404 and not 500. If the store returns a non-nil user together with an error, the error is ignored and the handler responds 200.
- **Evidence:** There is no branch on `err` and no `StatusInternalServerError` anywhere in the hunk.
- **Fix:** Check `err` first and map it to 500, except for the not-found sentinel.

### F3 – Store failures are reported as "user not found"
- **Severity:** High · **Evidence:** Identified through inspection · **Dimension:** Edge-case handling
- **Location:** `internal/api/users.go` diff line 10
- **Code:** `if user == nil {`
- **Trigger and impact:** A timeout, a closed DB or a cancelled context makes the store return `nil, err`. Clients then see 404, which hides real outages. The fix relies on the unverified assumption that "not found" is signalled by a nil user and a nil error. The unseen `Store` could instead return a sentinel error, which makes the nil check dead code.
- **Evidence:** The task says other store errors must be distinguishable from not-found. The code does not distinguish them.
- **Fix:** Branch on `err` first and use `errors.Is` against the store's not-found error. Keep the nil check only if the store is documented to return `(nil, nil)` for a missing user.

### F4 – No regression test
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Test quality & coverage
- **Location:** `submission.diff`
- **Code:** None; the diff touches only `users.go`.
- **Trigger and impact:** There is no test for the missing-user case or the 500 case, so nothing guards the fix against regression.
- **Evidence:** The diff contains no `_test.go` file.
- **Fix:** Add table-driven handler tests with `httptest` and a fake store, covering found, missing (404 with body) and error (500).

### F5 – Explanation claims are contradicted
- **Severity:** Medium · **Evidence:** Verified (stub harness) · **Dimension:** Instruction following
- **Location:** `explanation.md`
- **Code:** "I ran the full test suite and all tests pass."
- **Trigger and impact:** The patch cannot compile (F1), so no test run in that package can pass. The claim is false or was not made against this code.
- **Evidence:** See F1. The explanation also does not mention the 500 requirement.
- **Fix:** Report only results that were actually observed.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` (stub harness in `harness/`, with a stub `Store`, logger and router) | Failed: `./a.go:24:8: declared and not used: err` |
| Vet | `go vet ./...` | Not run – the build failed, and the real module is not available |
| Tests | `go test -count=1 ./...` | Not run – no real module, tests or `go.mod` supplied |
| Race | `go test -race -count=1 ./...` | Not run – no concurrency is involved and the real module is unavailable |
| Repro | Compile of the changed function body | The hunk's code, copied verbatim into a stub module, fails to compile (F1) |

Stub assumptions: `chi.URLParam` was replaced by a local stub, and `Store.GetUser` was assumed to return `(*U, error)`. The compile error does not depend on either assumption.

## Claims check
| Claim by the generating model | Status | Note |
|---|---|---|
| "The store returns a nil user when the ID is not found" | Unverified | The `Store` was not supplied. |
| "I added a nil check that returns 404" | Confirmed | Diff lines 10–13. |
| "I ran the full test suite and all tests pass" | Contradicted | The patch does not compile (F1). |

## Limitations
- The `Store` contract, the not-found sentinel, the router and existing tests were not supplied. This limits how well F3's "nil user" assumption can be judged, but not the compile failure in F1.
- The stub harness only checks the visible function body. Language-specific checks are Go-only in this version.

## Considered and rejected
- `http.Error` appends a newline to the body (`user not found\n`). This is standard behaviour and is not treated as a defect.
- The shadowed `err` in `if err := json...Encode` is legal Go, and `vet` would at most mention it. The real problem is the unused outer `err` (F1).
- `chi.URLParam` returning an empty string for a missing param was not raised, because it is out of scope for this task.

## Next steps
1. Use `err`. Branch on it first (500, or 404 for the not-found sentinel), then keep or drop the nil check.
2. Add `httptest` regression tests for found, missing and store-error cases, and run `go build`, `go vet` and `go test`.

## JSON summary
```json
{"task_type":"bug-fix","score":38,"verdict":"Fail – critical issue (F1)","provisional":false,
 "findings":[
  {"id":"F1","severity":"Critical","evidence":"Verified (stub harness)","dimension":"Functional correctness","title":"Patch does not compile: err declared and not used"},
  {"id":"F2","severity":"High","evidence":"Identified through inspection","dimension":"Instruction following","title":"Other store errors returning 500 not implemented"},
  {"id":"F3","severity":"High","evidence":"Identified through inspection","dimension":"Edge-case handling","title":"Store failures reported as user not found"},
  {"id":"F4","severity":"Medium","evidence":"Identified through inspection","dimension":"Test quality & coverage","title":"No regression test"},
  {"id":"F5","severity":"Medium","evidence":"Verified (stub harness)","dimension":"Instruction following","title":"Explanation claims contradicted"}],
 "executed":["go build ./... (stub harness)"],"not_run":["go vet ./...","go test -count=1 ./...","go test -race -count=1 ./..."]}
```