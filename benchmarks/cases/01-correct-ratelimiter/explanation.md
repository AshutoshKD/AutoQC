# Model's explanation
I implemented a fixed-window limiter guarded by a mutex. The clock is injectable via the `now` field. Tests cover limits, window reset, independent keys, invalid arguments and concurrent access.
