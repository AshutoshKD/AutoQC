# Task given to the AI model
In package `config`, implement:

`func Load(path string) (Config, error)`

```go
type Config struct {
    Addr        string `json:"addr"`
    MaxConns    int    `json:"max_conns"`
    TimeoutSecs int    `json:"timeout_secs"`
}
```

- Read the JSON file at `path` and decode it into `Config`.
- If the file does not exist, return `DefaultConfig()` and no error.
- Any other read error, or invalid JSON, must be returned as an error that wraps the underlying cause (callers use `errors.Is` / `errors.As`).
- Fields missing from the JSON keep their default values.
- Validate: `MaxConns` must be > 0 and `TimeoutSecs` must be > 0, otherwise return an error.
