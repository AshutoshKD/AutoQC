# Task given to the AI model
In package `fanout`, implement:

`func Map(ctx context.Context, inputs []string, workers int, fn func(context.Context, string) (int, error)) (map[string]int, error)`

- Apply `fn` to every input using at most `workers` concurrent goroutines (`workers <= 0` means 1).
- Return a map from input to result. Duplicate inputs may be computed more than once; the map holds one entry per distinct input.
- If any call returns an error, return the first error observed and cancel the context passed to remaining calls. The returned map in that case may be nil.
- If `ctx` is cancelled, return `ctx.Err()`.
- Must not leak goroutines. Standard library only. Include tests, including a race-detector-friendly concurrency test.
