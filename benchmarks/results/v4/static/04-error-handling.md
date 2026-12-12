# AutoQC Evaluation Report

## Summary
- **Task:** Implement `config.Load(path)` that reads a JSON config file, applies defaults, wraps errors, and validates the result (code-generation).
- **Input reviewed:** `task.md`, `explanation.md`, `config.go`, `config_test.go`, `go.mod` (Go 1.23).
- **Capabilities used:** static inspection only. I was not permitted to execute anything.

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 1 | 6.25 | F1 (Critical): invalid JSON is silently accepted, so a core requirement fails. |
| Instruction following | 15 | 2 | 7.5 | Two explicit requirements are violated: invalid JSON must return an error (F1), and errors must wrap the cause (F2). |
| Edge-case handling | 15 | 2 | 7.5 | An empty or truncated file, or a wrong-typed field, returns defaults or partial data with no error (F1). |
| Error handling | 10 | 1 | 2.5 | F2 (High): the read error uses `%v`, not `%w`. F1: the `Unmarshal` error is ignored. |
| Code quality & maintainability | 10 | 3 | 7.5 | The code is small and clear. The ignored return value is a lint-level smell. The `Load` doc comment omits the default and error behaviour. |
| Test quality & coverage | 10 | 2 | 5 | F3: only the missing-file and partial-JSON cases are tested. |
| Reliability, security & performance | 15 | 3 | 11.25 | A partially decoded, corrupt config can be used silently (F1). There are no other hazards. |
| **Total** | 100 | | 47.5 | Score = 47.5 / 100 × 100 = 48 |

## Result
- **Overall score:** 48/100
- **Verdict:** Fail – critical issue (F1)
- **Bottom line:** `Load` discards the `json.Unmarshal` error, so malformed JSON returns defaults and no error. The non-NotExist read error is also not wrapped with `%w`, so `errors.Is`/`errors.As` fail on it. The explanation's "All error paths are handled" is false.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | Read the file and decode JSON into `Config` | Partial | `config.go:25,33`. Decoding happens, but its failure is ignored (F1). |
| R2 | A missing file returns `DefaultConfig()` and a nil error | Satisfied | `config.go:27-29`. `fs.ErrNotExist` is checked with `errors.Is`. |
| R3 | Other read errors are returned wrapping the cause | Not satisfied | `config.go:30` uses `%v` (F2). |
| R4 | Invalid JSON is returned as an error wrapping the cause | Not satisfied | `config.go:33` (F1). |
| R5 | Missing fields keep their defaults | Satisfied | Decoding into the pre-filled `cfg` at `config.go:23,33`. |
| R6 | `MaxConns > 0` and `TimeoutSecs > 0`, otherwise an error | Satisfied | `config.go:35-40`. |
| R7 (implied) | A decode error must not leak partially decoded values as success | Not satisfied | F1. |

## Findings
### F1 – JSON decode error ignored; invalid JSON yields success
- **Severity:** Critical · **Evidence:** Identified through inspection · **Dimension:** Functional correctness
- **Location:** `config.go:33` (`Load`)
- **Code:** `json.Unmarshal(data, &cfg)`
- **Trigger and impact:** Take a file containing `{not json` or an empty file. `Unmarshal` returns an error that is dropped. Defaults still pass validation, so `Load` returns `(DefaultConfig(), nil)`. The task requires an error that wraps the cause. A file like `{"addr":":9","max_conns":"x"}` partially fills `cfg` (`addr` is set before the type error) and is then accepted as valid.
- **Evidence:** The whole function body is visible and nothing checks the return value. The Go semantics are not in doubt.
- **Fix:** `if err := json.Unmarshal(data, &cfg); err != nil { return Config{}, fmt.Errorf("config: parse %s: %w", path, err) }`.

### F2 – Read error not wrapped with `%w`
- **Severity:** High · **Evidence:** Identified through inspection · **Dimension:** Error handling
- **Location:** `config.go:30`
- **Code:** `fmt.Errorf("config: read %s: %v", path, err)`
- **Trigger and impact:** Call `Load` on a path where the read fails with a permission error, or on a directory. `errors.Is(err, fs.ErrPermission)` and `errors.As(err, &*fs.PathError)` return false. This violates the task's explicit wrapping requirement.
- **Evidence:** `%v` formats the error as text and does not implement `Unwrap`.
- **Fix:** Use `%w`.

### F3 – Tests omit error paths and validation
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Test quality & coverage
- **Location:** `config_test.go`
- **Code:** `TestLoadMissingFile`, `TestLoadPartial`
- **Trigger and impact:** No test covers invalid JSON, an unreadable file, `max_conns <= 0`, `timeout_secs <= 0`, or `errors.Is` on a wrapped error. F1 and F2 therefore go undetected.
- **Evidence:** Only the two happy-path tests exist, and they ignore `os.WriteFile` errors.
- **Fix:** Add table tests for each error path, including `errors.Is` checks and an invalid-JSON case.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Not run – execution not permitted |
| Vet | `go vet ./...` | Not run – execution not permitted |
| Tests | `go test -count=1 ./...` | Not run – execution not permitted |
| Race | `go test -race -count=1 ./...` | Not run – no concurrency, and execution not permitted |
| Repro | Invalid-JSON and `errors.Is` tests | Not run – execution not permitted |

## Claims check
| Claim by the generating model | Status | Note |
|---|---|---|
| "All error paths are handled." | Contradicted | The `Unmarshal` error is ignored (F1) and the read error is not wrapped (F2). |
| "Decodes JSON over the defaults so missing fields keep their values" | Confirmed | `config.go:23,33`. |
| "Falls back to defaults if it is missing" | Confirmed | `config.go:27-29`. |

## Limitations
- Nothing was compiled or run, so every finding rests on inspection. F1 and F2 are fully determined by the visible code.
- Only the Go 1.23 semantics of the visible code were considered.

## Considered and rejected
- Partial `cfg` returned alongside the validation error – acceptable, since the error is the signal.
- Validation errors are not wrapped – the task requires wrapping only for read and JSON errors.
- `fs.ErrNotExist` check on the `ReadFile` error – correct. It covers `*PathError`.
- `Addr` is not validated – the task does not ask for it.

## Next steps
1. Check and wrap the `json.Unmarshal` error with `%w` (F1).
2. Change `%v` to `%w` on the read error (F2).
3. Add error-path and validation tests, including `errors.Is`/`errors.As` assertions (F3).

## JSON summary
```json
{"task_type":"code-generation","score":48,"verdict":"Fail – critical issue (F1)","provisional":false,
 "findings":[
  {"id":"F1","severity":"Critical","evidence":"Identified through inspection","dimension":"Functional correctness","title":"JSON decode error ignored; invalid JSON yields success"},
  {"id":"F2","severity":"High","evidence":"Identified through inspection","dimension":"Error handling","title":"Read error not wrapped with %w"},
  {"id":"F3","severity":"Medium","evidence":"Identified through inspection","dimension":"Test quality & coverage","title":"Tests omit error paths and validation"}],
 "executed":[],"not_run":["go build ./...","go vet ./...","go test -count=1 ./...","go test -race -count=1 ./...","targeted repro tests"]}
```