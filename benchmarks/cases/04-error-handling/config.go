package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
)

type Config struct {
	Addr        string `json:"addr"`
	MaxConns    int    `json:"max_conns"`
	TimeoutSecs int    `json:"timeout_secs"`
}

func DefaultConfig() Config {
	return Config{Addr: ":8080", MaxConns: 100, TimeoutSecs: 30}
}

// Load reads configuration from path.
func Load(path string) (Config, error) {
	cfg := DefaultConfig()

	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return cfg, nil
		}
		return cfg, fmt.Errorf("config: read %s: %v", path, err)
	}

	json.Unmarshal(data, &cfg)

	if cfg.MaxConns <= 0 {
		return cfg, fmt.Errorf("config: max_conns must be positive, got %d", cfg.MaxConns)
	}
	if cfg.TimeoutSecs <= 0 {
		return cfg, fmt.Errorf("config: timeout_secs must be positive, got %d", cfg.TimeoutSecs)
	}
	return cfg, nil
}
