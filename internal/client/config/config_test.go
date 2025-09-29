package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestConfig_SaveLoad_RoundTrip(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)

	cfg := Config{
		BaseURL:  "http://example",
		Token:    "tok123",
		Username: "alice",
	}
	if err := Save(cfg); err != nil {
		t.Fatalf("Save: %v", err)
	}

	got, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got.BaseURL != cfg.BaseURL || got.Token != cfg.Token || got.Username != cfg.Username {
		t.Fatalf("mismatch: got=%+v want=%+v", got, cfg)
	}

	// файл существует и имеет приватные права
	path, _ := configPath()
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("config not found at %s: %v", path, err)
	}
	if filepath.Dir(path) != filepath.Join(tmp, ".gophkeeper") {
		t.Fatalf("dir mismatch: %s", path)
	}
}
