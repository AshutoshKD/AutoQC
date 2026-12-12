# Task given to the AI model
Bug report for package `pager`: `Page(items, page, perPage)` panics with "slice bounds out of range" when `page` points past the last page (for example 10 items, page 5, perPage 3). It should instead return an empty slice. Also, a `page` less than 1 or `perPage` less than 1 should return `ErrInvalidPage`.

Fix the bug with a minimal change and add a regression test. Do not change the function signature:
`func Page[T any](items []T, page, perPage int) ([]T, error)` (pages are 1-based).

The original code before the fix is in `original.go.txt`; the submission is `submission.diff` and the resulting files in this directory.
