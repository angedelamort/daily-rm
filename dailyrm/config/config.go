package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Config is stored at ~/.config/daily-reader/config.json.
type Config struct {
	ServerURL        string `json:"server_url"`
	DeviceID         string `json:"device_id"`
	Token            string `json:"token"`
	FontSize         string `json:"font_size"`
	FullRefreshEvery int    `json:"full_refresh_every"`
}

func Default() *Config {
	return &Config{FontSize: "medium", FullRefreshEvery: 6}
}

func DefaultPath() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		home = "/home/root"
	}
	return filepath.Join(home, ".config", "daily-reader", "config.json")
}

func CacheDir() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		home = "/home/root"
	}
	return filepath.Join(home, ".cache", "daily-rm")
}

func LoadOrCreate(path string) (*Config, string, error) {
	if path == "" {
		path = DefaultPath()
	}
	b, err := os.ReadFile(path)
	if err != nil {
		if !os.IsNotExist(err) {
			return nil, path, err
		}
		c := Default()
		if err := Save(path, c); err != nil {
			return nil, path, err
		}
		return c, path, nil
	}
	var c Config
	if err := json.Unmarshal(b, &c); err != nil {
		return nil, path, err
	}
	if c.FontSize == "" {
		c.FontSize = "medium"
	}
	if c.FullRefreshEvery <= 0 {
		c.FullRefreshEvery = 6
	}
	return &c, path, nil
}

func Save(path string, c *Config) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, append(b, '\n'), 0o600); err != nil {
		return err
	}
	return nil
}
