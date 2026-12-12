package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadMissingFile(t *testing.T) {
	cfg, err := Load(filepath.Join(t.TempDir(), "nope.json"))
	if err != nil || cfg != DefaultConfig() {
		t.Fatalf("got %+v, %v", cfg, err)
	}
}

func TestLoadPartial(t *testing.T) {
	p := filepath.Join(t.TempDir(), "c.json")
	os.WriteFile(p, []byte(`{"addr":":9000"}`), 0o600)
	cfg, err := Load(p)
	if err != nil || cfg.Addr != ":9000" || cfg.MaxConns != 100 {
		t.Fatalf("got %+v, %v", cfg, err)
	}
}
