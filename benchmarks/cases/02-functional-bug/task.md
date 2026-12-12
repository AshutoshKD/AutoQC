# Task given to the AI model
Write a generic Go function in package `chunk`:

`func Chunk[T any](items []T, size int) ([][]T, error)`

- Split `items` into consecutive chunks of length `size`. The last chunk may be shorter.
- Every input element must appear exactly once, in order.
- Return an error if `size <= 0`.
- An empty or nil input returns an empty (non-nil) result and no error.
- Chunks must not share backing arrays with each other in a way that lets appending to one chunk overwrite another.
