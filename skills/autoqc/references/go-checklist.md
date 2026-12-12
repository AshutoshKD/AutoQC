# Go review checklist

Prompts for thought, grouped by area. Only raise a finding when the visible code actually exhibits the problem and you can describe the trigger.

## Correctness
- Off-by-one in loops, slicing (`s[i:j]` bounds), and pagination; `len` vs `cap`.
- Integer overflow/truncation on conversions (`int64`→`int32`, `len()` into `uint8`), division by zero.
- Slice aliasing: `append` on a sub-slice overwriting the parent; returning internal slices/maps that callers can mutate.
- Map iteration order assumed to be stable.
- String vs rune indexing on non-ASCII input.
- Floating-point equality, rounding of money values.
- `time` handling: zero `time.Time`, time zones, `time.Since` with monotonic clock, TTL boundaries (`>` vs `>=`).
- Typed nil assigned to an interface (`var p *T = nil; var i I = p; i != nil`).
- Variable shadowing with `:=` inside `if`/`for` blocks, especially `err`.
- Switch fallthrough assumptions; missing `default`.

## Error handling
- Ignored errors (`_ =` or unchecked return) where failure changes behaviour.
- Comparing wrapped errors with `==` instead of `errors.Is`; wrapping with `%v` instead of `%w` when callers need to inspect.
- Returning a nil error with an invalid value, or a non-nil value with an error the caller ignores.
- `panic` in library code for recoverable conditions.
- Partial writes / partial state on error (no rollback).

## Resources
- `resp.Body.Close()` missing (and body not drained when reuse matters).
- `rows.Close()` and `rows.Err()` missing after iterating `*sql.Rows`; `tx.Rollback()` missing on error paths.
- Files/timers/tickers not closed/stopped; `time.After` in a long loop allocating timers.
- `defer` inside a loop delaying cleanup until function exit.
- `http.Client` without timeout for outbound calls; missing `context` propagation.

## Concurrency
- Shared map/slice/struct fields accessed from multiple goroutines without a lock or atomic; check every access path, including reads.
- Lock held while calling user callbacks, sending on channels, or doing I/O → deadlock or latency hazard (re-entrancy if the callback calls back into the locked type).
- Inconsistent lock ordering across methods → deadlock.
- `sync.Mutex`/`sync.WaitGroup` copied by value (value receivers on types containing a mutex, passing by value).
- `wg.Add` called inside the goroutine instead of before `go`.
- Goroutine leaks: goroutines blocked forever on send/receive when the consumer exits early; no `ctx.Done()` select.
- Closing a channel twice, closing from the receiver side, sending on a closed channel, or closing a nil channel.
- Unbuffered channel sends with no guaranteed receiver.
- `select` with `default` creating busy loops.
- Check-then-act races (read under RLock, then write under Lock without re-checking).
- `context.WithCancel/WithTimeout` without calling `cancel`.

## Security
- SQL built with string concatenation/`fmt.Sprintf` of user input.
- Path traversal: joining user input into file paths without cleaning/validating against a root.
- Command injection via `exec.Command("sh", "-c", userInput)`.
- Secrets logged or returned in errors; weak randomness (`math/rand`) for tokens.
- Missing input size limits (`io.ReadAll` on untrusted bodies).

## Performance
- Quadratic loops over large inputs where the task implies scale; repeated string concatenation in loops; unnecessary allocations in hot paths. Only report when the task context makes scale relevant.

## Bug-fix specific
- Does the patch address the root cause, or only mask the symptom (e.g. adding a nil check that hides a lifecycle bug)?
- Are all call sites of the changed function still correct?
- Is there a regression test reproducing the original bug?
- Did the patch change unrelated behaviour (scope creep)?

## Hallucination checks
- Calls to functions, methods, or packages that do not exist in the Go standard library or the visible code (e.g. `strings.Reverse`, `slices.Unique`, `sync.Map.Len`). Verify against your knowledge of the Go version in use; if unsure, mark as `Potential risk` and recommend `go build`.
