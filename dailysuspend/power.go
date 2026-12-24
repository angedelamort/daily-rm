package dailysuspend

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const powerOffDelayKey = "SuspendPowerOffDelay"

// AutomaticPowerOffEnabled reads the stock firmware's power-off preference.
// An absent setting uses xochitl's default automatic power-off behavior.
func AutomaticPowerOffEnabled() (bool, error) {
	b, err := os.ReadFile(xochitlConf)
	if err != nil {
		return false, err
	}
	return automaticPowerOffEnabled(string(b))
}

func automaticPowerOffEnabled(text string) (bool, error) {
	general := false
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") {
			general = line == "[General]"
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !general || !ok || strings.TrimSpace(key) != powerOffDelayKey {
			continue
		}
		delay, err := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
		if err != nil || delay < 0 {
			return false, fmt.Errorf("invalid %s setting", powerOffDelayKey)
		}
		return delay > 0, nil
	}
	return true, nil
}

// SetAutomaticPowerOff changes xochitl's setting while Daily Reader owns the
// display and xochitl is stopped. Enabling restores its default power-off delay;
// disabling keeps the device available for scheduled RTC wakes from deep sleep.
func SetAutomaticPowerOff(enabled bool) error {
	return setAutomaticPowerOff(xochitlConf, enabled)
}

func setAutomaticPowerOff(path string, enabled bool) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	current, err := automaticPowerOffEnabled(string(b))
	if err != nil || current == enabled {
		return err
	}
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	// Replace the settings file atomically to preserve the other firmware
	// preferences even if the device loses power while saving.
	tmp, err := os.CreateTemp(filepath.Dir(path), ".daily-power-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	if err := tmp.Chmod(info.Mode().Perm()); err != nil {
		return err
	}
	if _, err := tmp.WriteString(rewritePowerOffDelay(string(b), enabled)); err != nil {
		return err
	}
	if err := tmp.Sync(); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

func rewritePowerOffDelay(text string, enabled bool) string {
	lineEnd := "\n"
	if strings.Contains(text, "\r\n") {
		lineEnd = "\r\n"
	}
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	var out []string
	general, foundGeneral := false, false
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "[") {
			general = trimmed == "[General]"
			if general {
				foundGeneral = true
				out = append(out, line)
				if !enabled {
					out = append(out, powerOffDelayKey+"=0")
				}
				continue
			}
		}
		key, _, ok := strings.Cut(trimmed, "=")
		if general && ok && strings.TrimSpace(key) == powerOffDelayKey {
			continue
		}
		out = append(out, line)
	}
	if !enabled && !foundGeneral {
		out = append([]string{"[General]", powerOffDelayKey + "=0"}, out...)
	}
	return strings.Join(out, lineEnd)
}
