# AutoQC Evaluation Report

## Summary
- **Task:** Implement `config.Load(path)` that reads JSON over defaults, returns defaults for a missing file, wraps other errors, and validates `MaxConns` and `TimeoutSecs` (code-generation).
- **Input reviewed:** task.md, explanation.md, config.go, config_test.go, go.mod (Go 1.23).
- **Capabilities used:** static inspection only. I had no permission to run commands.

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 1 | 6.25 | F1 (Critical): invalid JSON is never reported. |
| Instruction following | 15 | 2 | 7.5 | The explicit "invalid JSON must be returned as an error" requirement is violated (F1), and the wrapping requirement is violated (F2). |
| Edge-case handling | 15 | 2 | 7.5 | Malformed, empty, truncated or wrongly typed JSON is silently accepted (F1). |
| Error handling | 10 | 1 | 2.5 | F2 (High): the read error is not wrapped with `%w`. F1: the `Unmarshal` error is ignored. |
| Code quality & maintainability | 10 | 3 | 7.5 | The code is small and readable. The discarded error return is a lint smell (F1), and the doc comment is minimal. |
| Test quality & coverage | 10 | 2 | 5 | Only two happy-path tests (F3). |
| Reliability, security & performance | 15 | 3 | 11.25 | A corrupt config silently falls back to defaults, which is a risk in operation (F1). There are no leaks or races. |
| **Total** | 100 | | 47.5 | 6.25 + 7.5 + 7.5 + 2.5 + 7.5 + 5 + 11.25 = 47.5; Score = 47.5 / 100 × 100 = 48 (rounded half-up) |

## Result
- **Overall score:** 48/100
- **Verdict:** Fail – critical issue (F1)
- **Bottom line:** `Load` discards the `json.Unmarshal` error, so invalid JSON returns defaults with a nil error. The read-error path also uses `%v`, so `errors.Is` and `errors.As` cannot reach the cause. Both break explicit requirements. The tests don't cover either one.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | Read the file at `path` and decode it into `Config` | Partial | config.go:25,33. Decoding happens, but its errors are dropped (F1). |
| R2 | A missing file returns `DefaultConfig()` and nil | Satisfied | config.go:27-29. Tested in `TestLoadMissingFile`. |
| R3 | Other read errors are returned wrapping the cause | Not satisfied | config.go:30 uses `%v` (F2). |
| R4 | Invalid JSON is returned as an error wrapping the cause | Not satisfied | config.go:33 (F1). |
| R5 | Missing fields keep their defaults | Satisfied | `cfg` is pre-filled with defaults and `Unmarshal` only overwrites present keys. `TestLoadPartial` covers it. |
| R6 | `MaxConns` > 0 and `TimeoutSecs` > 0, otherwise an error | Satisfied | config.go:35-40. Untested. An explicit `0` in the file is rejected, which is the correct reading. |
| R7 (implied) | Callers can use `errors.Is` / `errors.As` on returned errors | Not satisfied | F1, F2. |

## Findings
### F1 – `json.Unmarshal` error ignored; invalid JSON yields defaults and nil error
- **Severity:** Critical · **Evidence:** Identified through inspection · **Dimension:** Functional correctness
- **Location:** `config.go:33` / `Load`
- **Code:** `json.Unmarshal(data, &cfg)`
- **Trigger and impact:** The file contains `{not json`, is empty, or has a type error such as `{"max_conns":"x"}`. `Unmarshal` returns an error, but it is discarded. For syntactically invalid JSON, `cfg` stays at its defaults, passes validation and is returned with a nil error. For a type error, the other fields are still decoded, so `cfg` may be partially applied with a nil error. The task explicitly requires an error that wraps the cause. A corrupt config is silently replaced by defaults.
- **Evidence:** The whole function body is visible, and no code after line 33 reads the error. Go does not treat an ignored return value as an error, so this compiles.
- **Fix:** `if err := json.Unmarshal(data, &cfg); err != nil { return Config{}, fmt.Errorf("config: parse %s: %w", path, err) }`

### F2 – Read error wrapped with `%v`, not `%w`
- **Severity:** High · **Evidence:** Identified through inspection · **Dimension:** Error handling
- **Location:** `config.go:30`
- **Code:** `fmt.Errorf("config: read %s: %v", path, err)`
- **Trigger and impact:** `path` is a directory or an unreadable file. `errors.Is(err, fs.ErrPermission)` and `errors.As(err, &*fs.PathError)` return false because `%v` flattens the cause. This violates the explicit wrapping requirement.
- **Evidence:** `%v` does not implement `Unwrap`, and only `%w` does.
- **Fix:** Use `%w`.

### F3 – Tests omit every error and validation path
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Test quality & coverage
- **Location:** `config_test.go`
- **Code:** only `TestLoadMissingFile` and `TestLoadPartial`
- **Trigger and impact:** There are no tests for invalid JSON, a non-`ErrNotExist` read error, `errors.Is`/`errors.As` behaviour, or `MaxConns` and `TimeoutSecs` ≤ 0. Any of these would have caught F1 and F2. `TestLoadPartial` also ignores the `os.WriteFile` error.
- **Evidence:** The file has two test functions, and neither asserts an error.
- **Fix:** Add table tests for those cases, using `errors.Is` and `errors.As`.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Not run – execution not permitted |
| Vet | `go vet ./...` | Not run – execution not permitted |
| Tests | `go test -count=1 ./...` | Not run – execution not permitted |
| Race | `go test -race -count=1 ./...` | Not run – execution not permitted, and the code has no concurrency |
| Repro | Invalid-JSON test | Not run – execution not permitted |

## Claims check
| Claim by the generating model | Status | Note |
|---|---|---|
| "All error paths are handled." | Contradicted | The `Unmarshal` error is ignored (F1), and the read error is not wrapped (F2). |
| "decodes JSON over the defaults so missing fields keep their values" | Confirmed | config.go:23,33 |
| "validates the result" | Confirmed | config.go:35-40 |

## Limitations
- Static inspection only. Nothing was compiled or run, so no finding is `Verified`.
- The checks are Go-specific and fall within the V1 scope. No other repository files exist.
- Behaviour of partially decoded fields on type errors rests on documented `encoding/json` semantics, not on a run.

## Considered and rejected
- Explicit `"max_conns": 0` is rejected by validation. This matches the task, so it is not a defect.
- Returning a populated `cfg` alongside errors is a style choice and does not affect correctness.
- Unknown JSON keys are ignored. The task does not require rejecting them.
- Missing `DefaultConfig` documentation is Low and not worth reporting.

## Next steps
1. Check and wrap the `json.Unmarshal` error with `%w` (F1).
2. Change the read-error wrap to `%w` (F2).
3. Add tests for invalid JSON, wrapped read errors, and validation failures (F3).

## JSON summary
```json
{"task_type":"code-generation","score":48,"verdict":"Fail – critical issue (F1)","provisional":false,
 "findings":[
  {"id":"F1","severity":"Critical","evidence":"Identified through inspection","dimension":"Functional correctness","title":"json.Unmarshal error ignored; invalid JSON yields defaults and nil error"},
  {"id":"F2","severity":"High","evidence":"Identified through inspection","dimension":"Error handling","title":"Read error wrapped with %v, not %w"},
  {"id":"F3","severity":"Medium","evidence":"Identified through inspection","dimension":"Test quality & coverage","title":"Tests omit every error and validation path"}],
 "executed":[],"not_run":["go build ./...","go vet ./...","go test -count=1 ./...","go test -race -count=1 ./...","targeted repro test"]}
```