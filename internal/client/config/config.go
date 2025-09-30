// Package config содержит конфиг CLI для GophKeeper.
package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

// Config — конфигурация CLI: базовый URL, токен, имя пользователя и last_sync.
type Config struct {
	BaseURL  string `json:"base_url"`
	Token    string `json:"token"`
	Username string `json:"username"`
	LastSync string `json:"last_sync,omitempty"` // RFC3339
}

func configPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(home, ".gophkeeper")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.json"), nil
}

// Load читает конфиг из ~/.gophkeeper/config.json.
func Load() (Config, error) {
	path, err := configPath()
	if err != nil {
		return Config{}, err
	}
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return Config{}, nil
	}
	if err != nil {
		return Config{}, err
	}
	var c Config
	if err := json.Unmarshal(b, &c); err != nil {
		return Config{}, err
	}
	return c, nil
}

// Save сохраняет конфиг в ~/.gophkeeper/config.json (права 0600).
func Save(c Config) error {
	path, err := configPath()
	if err != nil {
		return err
	}
	b, _ := json.MarshalIndent(c, "", "  ")
	return os.WriteFile(path, b, 0o600)
}
