# False-positive traps in Go

These look like bugs but usually are not. Before reporting a finding that matches one of these, confirm the specific condition that makes it a real bug in this code.

| Looks suspicious | Why it is usually fine | When it IS a bug |
|---|---|---|
| Closure captures loop variable `for _, v := range xs { go func(){ use(v) }() }` | Since **Go 1.22**, each iteration has its own variable. | `go.mod` declares `go 1.21` or earlier (or no go.mod and version unknown → at most `Potential risk`). |
| Reading from a nil map `v := m[k]` | Returns the zero value; ranging over a nil map is a no-op. | Writing to a nil map panics. |
| `append` to a nil slice | Allocates as needed. | — |
| `len(nilSlice)`, `len(nilMap)`, `len(nilChan)` | All return 0. | — |
| `defer mu.Unlock()` right after `Lock()` | Idiomatic; releases on every path including panics. | Lock is held across a long blocking call or callback inside the function. |
| Unlock without defer | Fine if every return path unlocks. | An early `return` or panic path skips the unlock — trace each path. |
| Ignoring error from `fmt.Println`, `fmt.Fprintf(os.Stderr, …)`, `(*bytes.Buffer).Write`, `(*strings.Builder).WriteString` | Errors are nil by contract or irrelevant. | Writing to a network/file writer where the error matters. |
| `defer f.Close()` ignoring the error on a read-only file | Common and acceptable. | File was written to: the Close error can indicate lost data. |
| Method with value receiver on a small struct | Fine. | The struct contains a `sync.Mutex`/`WaitGroup`/atomic, or the method is meant to mutate. |
| `sync.RWMutex` with RLock for reads | Correct pattern. | A write happens under RLock, or check-then-act upgrades without re-checking. |
| Unbuffered channel | Fine when a receiver is guaranteed. | Sender can outlive receiver (early return, ctx cancel) → leak. |
| No `nil` check on a pointer parameter | Fine if the API contract/callers never pass nil. | Task says nil is a valid input, or visible callers pass nil. |
| `time.Now()` compared without mocking | Fine for production code. | Tests depend on timing and are flaky — note under test quality, not correctness. |
| `strings.Builder` / `bytes.Buffer` without size hint | Micro-optimisation only. | — (do not report). |
| Shadowed `err` inside an inner block | Harmless if the inner err is handled inside the block. | Outer `err` is returned/checked later expecting the inner value. |
| `int` used for sizes/counts | 64-bit on all common Go platforms. | Explicit 32-bit target, or conversion to a smaller type. |
| `select {}` or blocking forever in `main`/server goroutine | Intentional. | Inside library code or a request handler. |
| Global variable | Can be fine (constants, regexps compiled once, sentinel errors). | Mutable global state accessed concurrently. |
| Missing `context` parameter | Fine for pure computation. | Function does I/O or can block, and the task/callers need cancellation. |
| Returning an internal slice | Fine if documented as read-only or freshly allocated. | Callers mutate it and corrupt internal state. |

## General traps
- **Hypothetical callers.** Do not report "if a caller passes X" unless the task allows X or visible callers do it. Use `Potential risk` instead.
- **Missing code assumed wrong.** A function you cannot see is not proof of a bug; record it as a context gap.
- **Style as defect.** Naming, comment style, or alternative idioms are Low at most, never correctness.
- **Requirement not stated.** Do not penalise for not doing something the task did not ask for, unless a competent engineer would consider it clearly implied (and mark it implied).
- **Double-reporting.** One root cause = one finding, even if it shows up in several places (list the locations).
