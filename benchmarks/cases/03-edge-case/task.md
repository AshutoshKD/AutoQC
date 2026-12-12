# Task given to the AI model
In package `stats`, implement:

`func Median(values []float64) (float64, error)`

- Return the median of `values`. For an even count, return the mean of the two middle values.
- Return `ErrEmpty` (an exported sentinel error) when `values` is empty or nil.
- Do not modify the caller's slice.
- Include tests.
