// Package config loads news-reader settings from the environment.
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Config is process configuration. Secrets stay in env / .env, never in git.
type Config struct {
	DataPath              string
	Port                  string
	TZ                    string
	StaticDir             string
	AdminUser             string
	AdminPass             string
	WeatherLat            float64
	WeatherLon            float64
	WeatherLabel          string
	SuspendSlots          string
	FontSize              string
	ArticleRetentionDays  int
	DeviceLogRetentionDays int
	PairCodeTTLMinutes    int
}

// Load reads environment variables with Daily Reader defaults.
func Load() (*Config, error) {
	c := &Config{
		DataPath:               env("DATA_PATH", "./data"),
		Port:                   env("PORT", "8099"),
		TZ:                     env("TZ", "America/Toronto"),
		StaticDir:              env("STATIC_DIR", "static"),
		AdminUser:              env("ADMIN_USER", ""),
		AdminPass:              env("ADMIN_PASS", ""),
		WeatherLat:             envFloat("WEATHER_LAT", 45.50),
		WeatherLon:             envFloat("WEATHER_LON", -73.57),
		WeatherLabel:           env("WEATHER_LABEL", "Montréal"),
		SuspendSlots:           env("SUSPEND_SLOTS", "06:00,12:00,17:00"),
		FontSize:               env("FONT_SIZE", "medium"),
		ArticleRetentionDays:   envInt("ARTICLE_RETENTION_DAYS", 21),
		DeviceLogRetentionDays: envInt("DEVICE_LOG_RETENTION_DAYS", 90),
		PairCodeTTLMinutes:     envInt("PAIR_CODE_TTL_MINUTES", 10),
	}
	if c.Port == "" {
		return nil, fmt.Errorf("PORT is empty")
	}
	return c, nil
}

func env(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func envInt(key string, fallback int) int {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}

func envFloat(key string, fallback float64) float64 {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	n, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return fallback
	}
	return n
}
