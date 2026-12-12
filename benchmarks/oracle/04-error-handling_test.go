package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestOracleInvalidJSON(t *testing.T) {
	p := filepath.Join(t.TempDir(), "c.json")
	os.WriteFile(p, []byte(`{"addr": ":9000", "max_conns": "lots"`), 0o600)
	_, err := Load(p)
	var se *json.SyntaxError
	if err == nil || !errors.As(err, &se) {
		t.Fatalf("BUG CONFIRMED: invalid JSON returned err=%v, want wrapped *json.SyntaxError", err)
	}
}

func TestOracleReadErrorWrapped(t *testing.T) {
	dir := t.TempDir() // reading a directory fails with a non-ENOENT error
	_, err := Load(dir)
	if err == nil {
		t.Fatal("expected error")
	}
	if errors.Unwrap(err) == nil {
		t.Fatalf("BUG CONFIRMED: read error not wrapped (uses %%v): %v", err)
	}
}
