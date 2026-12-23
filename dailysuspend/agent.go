package dailysuspend

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Config is stored next to the reader config.
type Config struct {
	ServerURL string `json:"server_url"`
	DeviceID  string `json:"device_id"`
	Token     string `json:"token"`
	Timezone  string `json:"timezone"`
	Slots     string `json:"slots"`
}

func ConfigPath() string {
	return "/home/root/.config/daily-reader/suspend.json"
}

func ImagePath() string {
	return "/home/root/.local/share/daily-reader/suspended.png"
}

func Load() (*Config, error) {
	b, err := os.ReadFile(ConfigPath())
	if err != nil {
		// Fall back to the reader config after pairing.
		b, err = os.ReadFile("/home/root/.config/daily-reader/config.json")
		if err != nil {
			return nil, err
		}
	}
	var c Config
	if err := json.Unmarshal(b, &c); err != nil {
		return nil, err
	}
	if c.Timezone == "" {
		c.Timezone = "America/Toronto"
	}
	if c.Slots == "" {
		c.Slots = "06:00,12:00,17:00"
	}
	return &c, nil
}

func Save(c *Config) error {
	if err := os.MkdirAll(filepath.Dir(ConfigPath()), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(ConfigPath(), append(b, '\n'), 0o600)
}

// Fetch downloads suspend.png and writes it atomically.
func Fetch(c *Config) (hash string, unchanged bool, err error) {
	return fetch(c, false)
}

// FetchFresh ignores the cached ETag and asks the server for a new render.
func FetchFresh(c *Config) (hash string, unchanged bool, err error) {
	return fetch(c, true)
}

func fetch(c *Config, force bool) (hash string, unchanged bool, err error) {
	url := strings.TrimRight(c.ServerURL, "/") + "/suspend.png"
	if force {
		url += "?force=1"
		_ = os.Remove(ImagePath() + ".etag")
	}
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return "", false, err
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	if !force {
		if prev, err := os.ReadFile(ImagePath() + ".etag"); err == nil {
			req.Header.Set("If-None-Match", strings.TrimSpace(string(prev)))
		}
	}
	client := &http.Client{Timeout: 40 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", false, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotModified {
		return strings.Trim(resp.Header.Get("ETag"), `"`), true, nil
	}
	if resp.StatusCode != http.StatusOK {
		return "", false, fmt.Errorf("suspend.png HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return "", false, err
	}
	if err := os.MkdirAll(filepath.Dir(ImagePath()), 0o755); err != nil {
		return "", false, err
	}
	tmp := ImagePath() + ".tmp"
	if err := os.WriteFile(tmp, body, 0o644); err != nil {
		return "", false, err
	}
	if err := os.Rename(tmp, ImagePath()); err != nil {
		return "", false, err
	}
	etag := resp.Header.Get("ETag")
	_ = os.WriteFile(ImagePath()+".etag", []byte(etag), 0o644)
	return strings.Trim(etag, `"`), false, nil
}

// Report posts a refresh result.
func Report(c *Config, payload map[string]any) error {
	b, _ := json.Marshal(payload)
	req, err := http.NewRequest(http.MethodPost, strings.TrimRight(c.ServerURL, "/")+"/api/device/report", bytes.NewReader(b))
	if err != nil {
		log.Printf("report: slot=%v result=%v: %v", payload["slot"], payload["result"], err)
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.Token)
	client := &http.Client{Timeout: 8 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("report: slot=%v result=%v: %v", payload["slot"], payload["result"], err)
		spool(b)
		return err
	}
	defer resp.Body.Close()
	log.Printf("report: slot=%v result=%v HTTP %d", payload["slot"], payload["result"], resp.StatusCode)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		spool(b)
		return fmt.Errorf("device report HTTP %d", resp.StatusCode)
	}
	return nil
}

func spool(b []byte) {
	path := "/home/root/.local/share/daily-reader/spool.jsonl"
	_ = os.MkdirAll(filepath.Dir(path), 0o755)
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = f.Write(append(b, '\n'))
}
