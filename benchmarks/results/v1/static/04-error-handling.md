# AutoQC Evaluation Report

## Summary
- **Task:** Implement `config.Load(path)`, which reads JSON over defaults, returns defaults when the file is missing, wraps errors, and validates `MaxConns` and `TimeoutSecs` (code-generation).
- **Input reviewed:** `task.md`, `explanation.md`, `config.go`, `config_test.go`, `go.mod` (Go 1.23).
- **Capabilities used:** static inspection only. Execution was not permitted.
- **Overall score:** 48/100
- **Verdict:** Fail – critical issue (F1)
- **Bottom line:** `Load` discards the `json.Unmarshal` error, so invalid JSON is accepted and returns defaults with a nil error. The read-error path also uses `%v` instead of `%w`, so the cause can't be matched with `errors.Is` or `errors.As`. Both break explicit requirements, and the explanation's claim that "all error paths are handled" is false.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | Read the JSON file and decode it into `Config` | Partial | `config.go:25,33`. Decode failures are ignored (F1). |
| R2 | A missing file returns `DefaultConfig()` and a nil error | Satisfied | `config.go:27-29`. The `fs.ErrNotExist` check is correct. |
| R3 | Other read errors must be returned wrapping the cause | Not satisfied | `config.go:30` uses `%v` (F2). |
| R4 | Invalid JSON must be returned as an error wrapping the cause | Not satisfied | `config.go:33` (F1). |
| R5 | Missing fields keep their defaults | Satisfied | `cfg` is pre-seeded with defaults before `Unmarshal`. |
| R6 | `MaxConns > 0` and `TimeoutSecs > 0`, otherwise error | Satisfied | `config.go:35-40`. Untested (F3). |
| R7 (implied) | Empty or truncated files are errors | Not satisfied | An empty file is invalid JSON and is ignored (F1). |

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 1 | 6.25 | F1 is Critical: the invalid-JSON requirement is not implemented. |
| Instruction following | 15 | 2 | 7.5 | F2 violates the explicit "wraps the underlying cause" constraint. The signature is correct. |
| Edge-case handling | 15 | 2 | 7.5 | Empty, truncated and wrong-type JSON are silently accepted (F1). The missing-file and zero/negative cases are handled. |
| Error handling | 10 | 1 | 2.5 | The `Unmarshal` error is ignored (F1) and the read error isn't wrapped (F2, High). |
| Code quality & maintainability | 10 | 3 | 7.5 | Short and idiomatic. The only gaps are the ignored error and the missing doc detail. |
| Test quality & coverage | 10 | 2 | 5 | F3. Only two happy-path tests; nothing covers errors or validation. |
| Reliability, security & performance | 15 | 3 | 11.25 | A corrupt config silently falls back to defaults, which is operationally risky. This is covered mainly by F1. |
| **Total** | 100 | | 47.5 | Score = 47.5 / 100 × 100 = 48 |

## Findings
### F1 – Invalid JSON is silently ignored
- **Severity:** Critical · **Evidence:** Identified through inspection · **Dimension:** Functional correctness
- **Location:** `config.go:33` / `Load`
- **Code:** `json.Unmarshal(data, &cfg)`
- **Trigger and impact:**
  - A file containing `{not json`, an empty file, or `{"max_conns":"abc"}` produces an `Unmarshal` error that is discarded.
  - `Load` then validates the default values, which pass, and returns `(DefaultConfig(), nil)`.
  - The task requires an error wrapping the cause. Callers can't detect a corrupt config.
  - With a type error such as `{"addr":":1","max_conns":"x"}`, `Unmarshal` fills the fields it can before failing. The result is a partially applied config with no error.
- **Evidence:** The return value of `json.Unmarshal` is never assigned or checked. `go vet` does not flag this, but errcheck would.
- **Fix:**
  ```go
  if err := json.Unmarshal(data, &cfg); err != nil {
      return Config{}, fmt.Errorf("config: parse %s: %w", path, err)
  }
  ```

### F2 – Read error does not wrap the cause
- **Severity:** High · **Evidence:** Identified through inspection · **Dimension:** Error handling
- **Location:** `config.go:30`
- **Code:** `fmt.Errorf("config: read %s: %v", path, err)`
- **Trigger and impact:**
  - If `path` is a directory, or the file is unreadable (`fs.ErrPermission`), the returned error is flattened to a string.
  - `errors.Is(err, fs.ErrPermission)` and `errors.As(err, &*fs.PathError)` both return false.
  - This directly violates the requirement that callers use `errors.Is` / `errors.As`.
- **Evidence:** `%v` does not implement `Unwrap`; only `%w` does.
- **Fix:** Use `%w`.

### F3 – Tests cover only two happy paths
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Test quality & coverage
- **Location:** `config_test.go`
- **Trigger and impact:**
  - There is no test for invalid JSON, a wrapped read error, `MaxConns <= 0`, `TimeoutSecs <= 0`, or an empty file.
  - Tests for the first two would have caught F1 and F2.
  - The `os.WriteFile` error is ignored in `TestLoadPartial` (`config_test.go:18`).
- **Fix:** Add table tests for those cases, using `errors.Is` or `errors.As` for the wrapping checks.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Not run – execution not permitted |
| Vet | `go vet ./...` | Not run – execution not permitted |
| Tests | `go test -count=1 ./...` | Not run – execution not permitted |
| Race | `go test -race -count=1 ./...` | Not run – no concurrency; execution not permitted |
| Repro | Invalid-JSON file → expect an error | Not run – execution not permitted |

## Claims check
| Claim by the generating model | Status | Note |
|---|---|---|
| "All error paths are handled" | Contradicted | The JSON decode error is discarded (F1) and the read error isn't wrapped (F2). |
| "Decodes JSON over the defaults so missing fields keep their values" | Confirmed | `cfg` is pre-seeded, then unmarshalled over. |
| "Falls back to defaults if it is missing" | Confirmed | `config.go:27-29`. |

## Limitations
- Nothing was compiled or run, so all findings come from inspection. They are straightforward from the code and don't depend on unseen context.
- Go-specific checks are limited to this single file. No other files or callers were supplied.

## Considered and rejected
- Returning a partially filled `cfg` alongside errors: this is a style choice, and the task doesn't specify the return value on error.
- Using `errors.Is(err, fs.ErrNotExist)` instead of `os.IsNotExist`: this is correct and idiomatic.
- Unknown JSON fields being accepted: the task doesn't require strictness.
- `Unmarshal` into a pre-populated struct: this correctly preserves defaults for missing keys. An explicit JSON `null` leaves the field unchanged.
- Zero `MaxConns` from an omitted key: the default of 100 applies, so validation behaves correctly.

## Next steps
1. Check and wrap the `json.Unmarshal` error with `%w` (F1).
2. Change `%v` to `%w` on the read error (F2).
3. Add error-path and validation tests, including an `errors.Is` check on the wrapped errors (F3).

## JSON summary
```json
{"task_type":"code-generation","score":48,"verdict":"Fail – critical issue (F1)","provisional":false,
 "findings":[
  {"id":"F1","severity":"Critical","evidence":"Identified through inspection","dimension":"Functional correctness","title":"Invalid JSON is silently ignored"},
  {"id":"F2","severity":"High","evidence":"Identified through inspection","dimension":"Error handling","title":"Read error does not wrap the cause"},
  {"id":"F3","severity":"Medium","evidence":"Identified through inspection","dimension":"Test quality & coverage","title":"Tests cover only two happy paths"}],
 "executed":[],"not_run":["go build ./...","go vet ./...","go test -count=1 ./...","go test -race -count=1 ./...","targeted repro"]}
```