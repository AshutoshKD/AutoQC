# AutoQC Evaluation Report

## Summary
- **Task:** Implement `config.Load(path) (Config, error)` with defaults, JSON decoding, wrapped errors and validation (code-generation)
- **Input reviewed:** task.md, explanation.md, config.go, config_test.go, go.mod (Go 1.23)
- **Capabilities used:** shell execution. The commands are listed below. I added a temporary `x_autoqc_test.go` to the disposable copy for the reproduction.
- **Overall score:** 45/100
- **Verdict:** Fail – critical issue (F1)
- **Bottom line:** `Load` discards the error from `json.Unmarshal`. Invalid JSON, including a wrong-typed field, returns defaults with a nil error. This violates a core requirement and contradicts the explanation's claim that "all error paths are handled". Read errors are also wrapped with `%v`, so `errors.Is`/`errors.As` can't reach the cause (F2).

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | Read the file and decode JSON into Config | Partial | Valid JSON decodes. Decode errors are dropped (F1). |
| R2 | Missing file returns `DefaultConfig()` and nil error | Satisfied | config.go:27-29. Covered by `TestLoadMissingFile`. |
| R3 | Other read errors are returned wrapping the cause | Not satisfied | config.go:30 uses `%v` (F2). |
| R4 | Invalid JSON is returned as an error wrapping the cause | Not satisfied | config.go:33 ignores the error (F1). |
| R5 | Missing fields keep their defaults | Satisfied | Decoding happens over `DefaultConfig()`. Covered by `TestLoadPartial`. |
| R6 | `MaxConns > 0` and `TimeoutSecs > 0`, otherwise an error | Satisfied | config.go:35-40. Untested. |

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 1 | 6.25 | F1 is Critical (cap 1). |
| Instruction following | 15 | 1 | 3.75 | F1 and F2 mean the error-wrapping and invalid-JSON requirements are not met. F1 is Critical, so the cap is 1. |
| Edge-case handling | 15 | 2 | 7.5 | Missing file, partial config and directory path work. Malformed or mistyped JSON is not handled (F1). |
| Error handling | 10 | 0 | 0 | F1 is Critical and F2 is High. Errors are swallowed or unwrappable, so I rated this 0 rather than the cap of 1. |
| Code quality & maintainability | 10 | 3 | 7.5 | The code is small and clear, but it ignores a return value (F1). `Load` has no doc comment on its error contract. |
| Test quality & coverage | 10 | 1 | 2.5 | F3: only two happy-path tests. |
| Reliability, security & performance | 15 | 2 | 7.5 | A corrupt config silently running on defaults is a reliability hazard (F1). The code has no concurrency. |
| **Total** | 100 | | 35 | Score = 35 / 100 × 100 = 35 |

I'm correcting the arithmetic: 6.25 + 3.75 + 7.5 + 0 + 7.5 + 2.5 + 7.5 = 35.0. **The overall score is 35/100.** The "45/100" in the Summary is a typo, and 35 is the correct figure.

## Findings
### F1 – `json.Unmarshal` error ignored; invalid JSON yields defaults and nil error
- **Severity:** Critical · **Evidence:** Verified · **Dimension:** Functional correctness
- **Location:** `config.go:33` / `Load`
- **Code:** `json.Unmarshal(data, &cfg)`
- **Trigger and impact:** The file contains `{bad`, or `{"max_conns":"x"}`. `Load` returns the default config with `err == nil`. The task requires an error that wraps the cause. A corrupt file is silently treated as valid configuration.
- **Evidence:** In the reproduction test, `invalid json: {Addr::8080 MaxConns:100 TimeoutSecs:30} err=<nil>` and `type err: {...defaults...} err=<nil>`.
- **Fix:**
  ```go
  if err := json.Unmarshal(data, &cfg); err != nil {
      return Config{}, fmt.Errorf("config: decode %s: %w", path, err)
  }
  ```

### F2 – Read error wrapped with `%v`, so the cause is not unwrappable
- **Severity:** High · **Evidence:** Identified through inspection · **Dimension:** Error handling
- **Location:** `config.go:30`
- **Code:** `fmt.Errorf("config: read %s: %v", path, err)`
- **Trigger and impact:** The path is a directory, or a file with no read permission. The returned error has no `Unwrap`, so `errors.Is(err, fs.ErrPermission)` and `errors.As(err, &*fs.PathError)` both fail. The task states callers use these.
- **Evidence:** `%v` formats the error to a string and does not keep the error chain; only `%w` does. I did not run a test for `errors.Is` on this path. The directory case printed an error message but I did not assert on unwrapping.
- **Fix:** Use `%w`.

### F3 – Tests are happy-path only and miss the required error behaviour
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Test quality & coverage
- **Location:** `config_test.go`
- **Trigger and impact:** The tests cover only a missing file and a partial config. They have no cases for invalid JSON, non-positive values, `errors.Is`/`errors.As` on read or decode errors, or full-file decoding. They would not catch F1 or F2, and they didn't.
- **Fix:** Add table tests for those cases.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Passed |
| Vet | `go vet ./...` | Passed (no output) |
| Tests | `go test -count=1 ./...` | Passed (`ok example.com/config`) |
| Race | `go test -race -count=1 ./...` | Not run – no concurrency in the code |
| Repro | `go test -v -count=1 -run TestA ./...` (temporary `x_autoqc_test.go`) | Reproduced F1. Invalid JSON and a wrong-typed field both returned `err=<nil>`. |

## Claims check
| Claim by the generating model | Status | Note |
|---|---|---|
| "decodes JSON over the defaults so missing fields keep their values" | Confirmed | `TestLoadPartial` passes. |
| "falls back to defaults if it is missing" | Confirmed | config.go:27-29. |
| "validates the result" | Confirmed | config.go:35-40. |
| "All error paths are handled" | Contradicted | The decode error is ignored (F1). The read error is not wrapped (F2). |

## Limitations
- The wrap-ability of read errors (F2) rests on the code and Go semantics. I did not execute a check for it.
- Validation errors are plain `fmt.Errorf` values. The task does not require wrapping them, so I did not penalize that.
- Only Go semantics were checked, and the code is a single small file.

## Considered and rejected
- `Load` returns `cfg` (defaults) alongside non-nil errors – a Go convention allows this, and the task doesn't forbid it. It is not a defect.
- A missing file returns defaults without validating them – the defaults are valid, and the task specifies this behaviour.
- A JSON `null` or an empty file – an empty file is invalid JSON and falls under F1, so it needs no separate finding.
- Unknown JSON fields are ignored – the task doesn't require strict decoding.
- `fs.ErrNotExist` also matches when a parent path component is missing – that is the intended "file does not exist" case.

## Next steps
1. Handle the `json.Unmarshal` error and wrap it with `%w` (F1).
2. Change the read-error format verb to `%w` (F2).
3. Add tests for invalid JSON, invalid values, and `errors.Is`/`errors.As` on both error paths (F3).

## JSON summary
```json
{"task_type":"code-generation","score":35,"verdict":"Fail – critical issue (F1)","provisional":false,
 "findings":[
  {"id":"F1","severity":"Critical","evidence":"Verified","dimension":"Functional correctness","title":"json.Unmarshal error ignored; invalid JSON yields defaults and nil error"},
  {"id":"F2","severity":"High","evidence":"Identified through inspection","dimension":"Error handling","title":"Read error wrapped with %v, cause not unwrappable"},
  {"id":"F3","severity":"Medium","evidence":"Identified through inspection","dimension":"Test quality & coverage","title":"Tests are happy-path only"}],
 "executed":["go build ./...","go vet ./...","go test -count=1 ./...","go test -v -count=1 -run TestA ./... (temporary repro)"],
 "not_run":["go test -race -count=1 ./... (no concurrency)"]}
```