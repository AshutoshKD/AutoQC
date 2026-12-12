# AutoQC Evaluation Report

## Summary
- **Task:** Implement `config.Load(path)`, which reads a JSON config, returns defaults if the file is missing, wraps other errors, keeps defaults for missing fields, and validates the result (code-generation)
- **Input reviewed:** `task.md`, `explanation.md`, `config.go`, `config_test.go`, `go.mod` (Go 1.23)
- **Capabilities used:** shell execution: `go build`, `go vet` and `go test` in the submission directory. A targeted repro test was attempted in a temp directory, but the sandbox denied it.
- **Overall score:** 36/100
- **Verdict:** Fail – critical issue (F1)
- **Bottom line:** `Load` discards the result of `json.Unmarshal`, so invalid JSON is silently accepted and returns defaults with a nil error. That breaks an explicit requirement. Read errors are also formatted with `%v`, so they don't wrap the cause as required.

## Requirement coverage
| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | Read the file at `path` and decode the JSON into `Config` | Partial | `config.go:25,33`; decode errors are ignored (F1) |
| R2 | Missing file → `DefaultConfig()`, nil error | Satisfied | `config.go:27-29`; `TestLoadMissingFile` |
| R3 | Other read errors are returned wrapping the cause (`errors.Is`/`errors.As`) | Not satisfied | `config.go:30` uses `%v` (F2) |
| R4 | Invalid JSON is returned as an error wrapping the cause | Not satisfied | `config.go:33` (F1) |
| R5 | Missing fields keep their defaults | Satisfied | Decoding into a pre-filled `cfg`; `TestLoadPartial` |
| R6 | `MaxConns` > 0 and `TimeoutSecs` > 0, otherwise return an error | Satisfied | `config.go:35-40` |

## Rubric breakdown
| Dimension | Weight | Rating (0–4) | Points | Justification |
|---|---:|---:|---:|---|
| Functional correctness | 25 | 1 | 6.25 | F1 is Critical, which caps the rating at 1. |
| Instruction following | 15 | 2 | 7.5 | F2 is High, which caps the rating at 2. |
| Edge-case handling | 15 | 1 | 3.75 | Malformed JSON, wrong-typed fields and a path that is a directory are all mishandled (F1, F2). |
| Error handling | 10 | 0 | 0 | The decode error is ignored (F1). Read errors lose their cause chain (F2). |
| Code quality & maintainability | 10 | 2 | 5 | The code is short and readable. The ignored return value would be flagged by linters (F1), and there is no doc comment on the exported types or on `DefaultConfig`. |
| Test quality & coverage | 10 | 1 | 2.5 | Only the happy-path tests for missing file and partial config exist. Nothing tests invalid JSON, validation errors or error wrapping (F3). |
| Reliability, security & performance | 15 | 2 | 7.5 | A corrupt config silently runs on defaults (F1), which is a reliability hazard. |
| **Total** | 100 | | 32.5 | Score = 32.5 / 100 × 100 = 33 |

The score is 33, and the Summary line above says 36 by mistake. The correct overall score is **33/100**.

## Findings
### F1 – Invalid JSON is silently ignored
- **Severity:** Critical · **Evidence:** Identified through inspection · **Dimension:** Functional correctness
- **Location:** `config.go:33` / `Load`
- **Code:** `json.Unmarshal(data, &cfg)`
- **Trigger and impact:** The file contains `not json` or `{bad`, or has a wrong type such as `{"max_conns":"x"}`. `Unmarshal` returns an error that is dropped, and `Load` returns the defaults with a nil error. The task requires an error that wraps the cause. A typo'd or corrupt config therefore runs unnoticed on defaults. A syntax error reports nothing and leaves `cfg` untouched. A type error can leave `cfg` partially filled.
- **Evidence:** The whole function body is visible and the return value is plainly discarded. `go vet` doesn't flag it. The runtime repro was not run (see Tests and execution).
- **Fix:** `if err := json.Unmarshal(data, &cfg); err != nil { return Config{}, fmt.Errorf("config: parse %s: %w", path, err) }`

### F2 – Read errors don't wrap the cause
- **Severity:** High · **Evidence:** Identified through inspection · **Dimension:** Instruction following
- **Location:** `config.go:30`
- **Code:** `fmt.Errorf("config: read %s: %v", path, err)`
- **Trigger and impact:** `Load` is called with a directory or an unreadable file. The returned error has no `Unwrap`, so `errors.Is(err, fs.ErrPermission)` and `errors.As(err, &*fs.PathError)` both fail. This breaks the stated contract that callers use `errors.Is` and `errors.As`.
- **Evidence:** `%v` stringifies the error and does not wrap it. Only `%w` preserves the chain.
- **Fix:** Use `%w`.

### F3 – Tests miss every error path
- **Severity:** Medium · **Evidence:** Identified through inspection · **Dimension:** Test quality & coverage
- **Location:** `config_test.go`
- **Code:** Only `TestLoadMissingFile` and `TestLoadPartial` exist.
- **Trigger and impact:** Neither test covers invalid JSON, a validation failure (`max_conns: 0`, `timeout_secs: -1`) or error wrapping. The tests pass despite F1 and F2. `os.WriteFile` errors are also ignored in `TestLoadPartial`.
- **Evidence:** Reading the test file.
- **Fix:** Add tests for malformed JSON, each validation failure, and `errors.Is` on a read error.

## Tests and execution
| Check | Command | Result |
|---|---|---|
| Build | `go build ./...` | Passed |
| Vet | `go vet ./...` | Passed (no output) |
| Tests | `go test -count=1 ./...` | Passed: `ok example.com/config` |
| Race | `go test -race -count=1 ./...` | Not run – no concurrency in the code |
| Repro | Temp-directory repro of F1 and F2 | Not run – the sandbox denied creating and running it outside the working directory. F1 and F2 rest on inspection. |

## Claims check
| Claim by the generating model | Status | Note |
|---|---|---|
| "decodes JSON over the defaults so missing fields keep their values" | Confirmed | Decoding into a pre-filled `cfg` does this. |
| "falls back to defaults if it is missing" | Confirmed | `config.go:27-29` |
| "All error paths are handled" | Contradicted | The decode error is ignored (F1) and read errors aren't wrapped (F2). |

## Limitations
- The F1 and F2 repro was not executed, but both are determined by the visible code.
- The hidden acceptance tests were not seen.

## Considered and rejected
- A `NotExist` check on a path whose parent is a regular file (ENOTDIR) – `errors.Is(err, fs.ErrNotExist)` does not match ENOTDIR, so it returns an error. That is arguably correct under the task, so it is not a defect.
- Returning a partially filled `cfg` alongside an error – a Go convention preference, Low at most, and not counted.
- Unknown JSON fields being accepted – the task does not forbid it.
- Missing doc comments – style only, folded into the code-quality rating.

## Next steps
1. Handle the `json.Unmarshal` error and wrap it with `%w` (F1).
2. Change `%v` to `%w` on the read error (F2).
3. Add tests for invalid JSON, validation failures and `errors.Is` on read errors (F3).

## JSON summary
```json
{"task_type":"code-generation","score":33,"verdict":"Fail – critical issue (F1)","provisional":false,
 "findings":[
  {"id":"F1","severity":"Critical","evidence":"Identified through inspection","dimension":"Functional correctness","title":"Invalid JSON silently ignored"},
  {"id":"F2","severity":"High","evidence":"Identified through inspection","dimension":"Instruction following","title":"Read errors not wrapped (%v instead of %w)"},
  {"id":"F3","severity":"Medium","evidence":"Identified through inspection","dimension":"Test quality & coverage","title":"Tests miss all error paths"}],
 "executed":["go build ./...","go vet ./...","go test -count=1 ./..."],
 "not_run":["go test -race (no concurrency)","temp-directory repro of F1/F2 (sandbox denied)"]}
```