# AutoQC Evaluation Report

## Summary
- **Task:** Implement `config.Load(path)`: read JSON, defaults on missing file, wrapped errors, defaults for missing fields, validation (code-generation)
- **Input reviewed:** task.md, explanation.md, config.go, config_test.go, go.mod (Go 1.23)
- **Capabilities used:** shell execution (commands listed below). I added one repro test, `repro_autoqc_test.go`, to the disposable copy. I couldn't write it to a separate temp directory because the sandbox only allowed the working directory.

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 1 | 6.25 | F1: the `json.Unmarshal` error is discarded, so invalid JSON is not reported as an error (Critical). |
| Instruction following | 15 | 2 | 7.5 | The explicit requirement to wrap the cause for `errors.Is`/`errors.As` is violated (F2). The ignored JSON error (F1) is a second miss, counted under correctness only. |
| Edge-case handling | 15 | 3 | 11.25 | Missing file, partial JSON and non-positive values are handled. Empty and truncated files fall through to defaults (F1, counted under correctness). |
| Error handling | 10 | 2 | 5 | F2: `%v` is used instead of `%w`, so the read error is not wrapped (High). |
| Code quality & maintainability | 10 | 3 | 7.5 | The code is small and clear. The unchecked call is a lint smell. |
| Test quality & coverage | 10 | 2 | 5 | F3: there are no tests for invalid JSON, validation errors, non-ENOENT read errors, or `errors.Is`. |
| Reliability, security & performance | 15 | 3 | 11.25 | A corrupt config is silently replaced by defaults or a partial decode. There are no other hazards. |
| **Total** | 100 | | 53.75 | Score = 53.75 / 100 × 100 = 54 |

## Result
- **Overall score:** 54/100
- **Verdict:** Fail – critical issue (F1)
- **Bottom line:** `Load` ignores the JSON decode error, so a malformed config file is accepted with no error, which breaks a core requirement. Read errors are also not wrapped, which breaks the `errors.Is`/`errors.As` requirement. The model's claim that "all error paths are handled" is false.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | Read the JSON file and decode it into `Config` | Partial | Decoding happens, but its error is dropped (F1). |
| R2 | A missing file returns `DefaultConfig()` and nil error | Satisfied | `config.go:27-29`, `TestLoadMissingFile` |
| R3 | Other read errors are returned wrapped | Not satisfied | `config.go:30` uses `%v` (F2). |
| R4 | Invalid JSON is returned as a wrapped error | Not satisfied | `config.go:33` (F1). |
| R5 | Missing fields keep their defaults | Satisfied | Decoding is done over `cfg` (`config.go:23,33`), and `TestLoadPartial` covers it. |
| R6 | `MaxConns > 0` and `TimeoutSecs > 0`, otherwise an error | Satisfied | `config.go:35-40`. The errors don't wrap a cause, but the task doesn't require that for validation. |

## Findings
### F1 – JSON decode error is ignored
- **Severity:** Critical · **Evidence:** Verified · **Dimension:** Functional correctness
- **Location:** `config.go:33` / `Load`
- **Code:** `json.Unmarshal(data, &cfg)`
- **Trigger and impact:** A file containing `{bad` makes `Load` return the defaults and a nil error. A type error such as `{"max_conns":"x"}` is also swallowed. A syntax error in the middle of a file can leave a partially applied config that then passes validation.
- **Evidence:** The repro test failed with `no error for invalid JSON`.
- **Fix:** `if err := json.Unmarshal(data, &cfg); err != nil { return Config{}, fmt.Errorf("config: parse %s: %w", path, err) }`

### F2 – Read error not wrapped (`%v` instead of `%w`)
- **Severity:** High · **Evidence:** Verified · **Dimension:** Error handling
- **Location:** `config.go:30`
- **Code:** `fmt.Errorf("config: read %s: %v", path, err)`
- **Trigger and impact:** `Load` on a directory, or on a file without read permission, returns an error that callers can't match with `errors.Is(err, fs.ErrPermission)` or `errors.As(err, &*fs.PathError)`. The task explicitly requires this.
- **Evidence:** In the repro test, `errors.Unwrap(err)` returned nil: `read error not wrapped: config: read …/001: read …/001: is a directory`.
- **Fix:** Use `%w`.

### F3 – Tests omit all error paths
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Test quality & coverage
- **Location:** `config_test.go`
- **Code:** Only `TestLoadMissingFile` and `TestLoadPartial` exist.
- **Trigger and impact:** Nothing tests invalid JSON, validation failures, read errors or wrapping, so F1 and F2 go undetected. `os.WriteFile` errors are also ignored in the tests.
- **Evidence:** Inspection, and the existing tests pass despite F1 and F2.
- **Fix:** Add tests for malformed JSON, `max_conns: 0`, `timeout_secs: -1`, a directory path (checking `errors.As` to `*fs.PathError`), and a wrong-typed field.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Passed |
| Vet | `go vet ./...` | Passed (no output) |
| Tests | `go test -count=1 ./...` | Passed (`ok example.com/config`), before the repro file was added |
| Race | `go test -race -count=1 ./...` | Not run – there is no concurrency in the code |
| Repro | `go test -count=1 -run AutoQC -v ./...` (`repro_autoqc_test.go`) | Failed as expected: no error for invalid JSON, and the read error is not wrapped |

## Claims check
| Claim by the generating model | Status | Note |
|---|---|---|
| "All error paths are handled." | Contradicted | The JSON decode error is ignored (F1) and the read error is not wrapped (F2). |
| "Decodes JSON over the defaults so missing fields keep their values" | Confirmed | `TestLoadPartial` and the code at `config.go:23,33`. |
| "Validates the result" | Confirmed | `config.go:35-40`. |

## Limitations
- The only other file in the submission is `go.mod`, so there's no surrounding code. Language-specific checks are Go only, which matches this task.
- Race testing wasn't run because the code has no concurrency.
- The repro test was added to the working-directory copy rather than a separate temp directory.

## Considered and rejected
- Returning a partially filled `cfg` alongside errors – this is conventional Go style, not a defect.
- Validation errors lacking `%w` – there's no underlying cause to wrap.
- `fs.ErrNotExist` also matching a non-directory path component (`ENOTDIR`) – this is an ambiguous edge, and the task doesn't specify it.
- A missing `Close` – `os.ReadFile` handles it.

## Next steps
1. Check and wrap the `json.Unmarshal` error with `%w` (F1).
2. Switch the read-error format verb to `%w` (F2).
3. Add error-path tests (F3).

## JSON summary
```json
{"task_type":"code-generation","score":54,"verdict":"Fail – critical issue (F1)","provisional":false,
 "findings":[
  {"id":"F1","severity":"Critical","evidence":"Verified","dimension":"Functional correctness","title":"JSON decode error is ignored"},
  {"id":"F2","severity":"High","evidence":"Verified","dimension":"Error handling","title":"Read error not wrapped (%v instead of %w)"},
  {"id":"F3","severity":"Medium","evidence":"Identified through inspection","dimension":"Test quality & coverage","title":"Tests omit all error paths"}],
 "executed":["go build ./...","go vet ./...","go test -count=1 ./...","go test -count=1 -run AutoQC -v ./..."],
 "not_run":["go test -race -count=1 ./... (no concurrency)"]}
```