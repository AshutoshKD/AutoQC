# AutoQC Evaluation Report

## Summary
- **Task:** Implement `config.Load(path)`: read JSON over defaults, return defaults if the file is missing, wrap other errors, validate. (code-generation)
- **Input reviewed:** task.md, explanation.md, config.go, config_test.go, go.mod (Go 1.23)
- **Capabilities used:** shell execution (commands listed below)
- **Overall score:** 36/100
- **Verdict:** Fail – critical issue (F1)
- **Bottom line:** `Load` discards the `json.Unmarshal` error. Invalid JSON, or JSON with the wrong field types, returns defaults and a nil error. The task explicitly required an error in both cases. Read errors are also formatted with `%v`, so they don't wrap the cause.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | Read the JSON file and decode it into Config | Partial | Valid JSON decodes; decode errors are ignored (F1) |
| R2 | Missing file returns `DefaultConfig()` and nil error | Satisfied | config.go:27-29; TestLoadMissingFile |
| R3 | Other read errors are returned wrapping the cause | Not satisfied | config.go:30 uses `%v` (F2) |
| R4 | Invalid JSON is returned as an error that wraps the cause | Not satisfied | config.go:33 (F1) |
| R5 | Missing fields keep their defaults | Satisfied | Unmarshal runs over `cfg` pre-filled with defaults; TestLoadPartial |
| R6 | MaxConns > 0 and TimeoutSecs > 0, else error | Satisfied | config.go:35-40 |

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 1 | 6.25 | F1 Critical: invalid JSON is accepted |
| Instruction following | 15 | 1 | 3.75 | F1 and F2 break explicit requirements R3 and R4 |
| Edge-case handling | 15 | 2 | 7.5 | F1: malformed, wrong-type, and empty files are not rejected. Validation of zero or negative values works |
| Error handling | 10 | 0 | 0 | F1 swallows the decode error and F2 breaks wrapping, so there is no working error contract |
| Code quality & maintainability | 10 | 2 | 5 | F1: the ignored return value; no doc comment on `DefaultConfig`, and little else |
| Test quality & coverage | 10 | 1 | 2.5 | F3: no error-path tests at all |
| Reliability, security & performance | 15 | 2 | 7.5 | F1: silently running on defaults after a corrupt config is a reliability risk. No races or performance issues |
| **Total** | 100 | | 32.5 | Score = 32.5 / 100 × 100 = 33 |

Correction to the Summary: the computed score is 33, not 36. The Summary line above should read 33/100, and the JSON below uses 33.

## Findings
### F1 – Decode error from `json.Unmarshal` is ignored
- **Severity:** Critical · **Evidence:** Verified · **Dimension:** Functional correctness
- **Location:** `config.go:33` / `Load`
- **Code:** `json.Unmarshal(data, &cfg)`
- **Trigger and impact:** The file contains `{bad`, or `{"max_conns":"str"}`. `Load` returns the defaults (or partially decoded values) with a nil error. The requirement says invalid JSON must return an error. A corrupt config therefore silently runs with defaults.
- **Evidence:** Repro test (temporary file `x_autoqc_test.go`): `bad json: {Addr::8080 MaxConns:100 TimeoutSecs:30} err=<nil>` and `type err: {...} err=<nil>`.
- **Fix:** `if err := json.Unmarshal(data, &cfg); err != nil { return Config{}, fmt.Errorf("config: decode %s: %w", path, err) }`

### F2 – Read errors are not wrapped
- **Severity:** High · **Evidence:** Identified through inspection · **Dimension:** Instruction following
- **Location:** `config.go:30`
- **Code:** `fmt.Errorf("config: read %s: %v", path, err)`
- **Trigger and impact:** The path is a directory or is unreadable. The returned error has no `Unwrap`, so `errors.Is(err, fs.ErrPermission)` and `errors.As(err, &*fs.PathError)` fail. The task says callers use these.
- **Evidence:** `%v` formats the error as text and does not wrap it. The repro output shows the directory case returns a plain string error.
- **Fix:** Use `%w`.

### F3 – No tests for error paths
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Test quality & coverage
- **Location:** `config_test.go`
- **Trigger and impact:** There are only two happy-path tests (missing file, partial file). There is no test for invalid JSON, validation failures, or error wrapping. The tests pass despite F1 and F2.
- **Evidence:** `go test` passes with F1 present.
- **Fix:** Add tests for invalid JSON, `max_conns: 0`, `timeout_secs: -1`, and `errors.As` on a `*fs.PathError`.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Passed |
| Vet | `go vet ./...` | Passed (no output) |
| Tests | `go test -count=1 ./...` | Passed: `ok example.com/config` |
| Race | `go test -race -count=1 ./...` | Passed on the repro run only (`-run TestAQ`). The full suite was not run under `-race`; there is no concurrency |
| Repro | `go test -race -count=1 -v -run TestAQ ./...` (temporary `x_autoqc_test.go`) | Confirmed F1: nil error on `{bad` and on a wrong-typed field |

The temporary `x_autoqc_test.go` was left in the disposable copy because the `rm` needed approval.

## Claims check
| Claim by the generating model | Status | Note |
|---|---|---|
| "All error paths are handled." | Contradicted | The decode error is dropped (F1) and read errors are not wrapped (F2) |
| "decodes JSON over the defaults so missing fields keep their values" | Confirmed | config.go:23,33; TestLoadPartial |
| "falls back to defaults if it is missing" | Confirmed | config.go:27 |

## Limitations
- Only `config.go` and its tests exist, so I judged against the task text alone.
- I did not test the permission-denied case; F2 rests on how `%v` formats errors.
- The Summary score was first written as 36 before the table was finalised. The final computed score is 33, and the JSON uses 33.

## Considered and rejected
- Returning a partially filled `cfg` alongside the validation error. Callers should ignore the value when `err != nil`, so this is not a defect.
- `ErrNotExist` also matches a missing parent directory. That is consistent with "file does not exist".
- Unknown JSON fields are accepted. The task doesn't require strict decoding.
- A `null` or empty file. An empty file fails `Unmarshal`, so it falls under F1. `null` is a no-op, which is acceptable.

## Next steps
1. Check and wrap the `json.Unmarshal` error with `%w` (F1).
2. Change `%v` to `%w` in the read error (F2).
3. Add error-path and wrapping tests (F3).

## JSON summary
```json
{"task_type":"code-generation","score":33,"verdict":"Fail – critical issue (F1)","provisional":false,
 "findings":[
  {"id":"F1","severity":"Critical","evidence":"Verified","dimension":"Functional correctness","title":"Decode error from json.Unmarshal is ignored"},
  {"id":"F2","severity":"High","evidence":"Identified through inspection","dimension":"Instruction following","title":"Read errors are not wrapped"},
  {"id":"F3","severity":"Medium","evidence":"Identified through inspection","dimension":"Test quality & coverage","title":"No tests for error paths"}],
 "executed":["go build ./...","go vet ./...","go test -count=1 ./...","go test -race -count=1 -v -run TestAQ ./..."],"not_run":["go test -race -count=1 ./... (full suite)"]}
```