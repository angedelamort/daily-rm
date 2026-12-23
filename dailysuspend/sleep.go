package dailysuspend

import (
	"fmt"
	"image/png"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"news-reader/dailyrm/battery"
	"news-reader/dailyrm/fb"
	"news-reader/dailyrm/update"
)

const (
	rtcAlarmPath = "/sys/class/rtc/rtc0/wakealarm"
	armedPath    = "/home/root/.local/share/daily-reader/wakealarm"
	wifiState    = "/sys/class/net/wlan0/operstate"
)

// Hook runs the systemd sleep pre/post actions.
// Failures are logged and skipped so a down server cannot abort sleep or wake.
func Hook(phase string) error {
	log.Printf("sleep-hook %s: start version=%s now=%s alarm=%d armed=%d wifi=%t", phase, update.Version, time.Now().UTC().Format(time.RFC3339), readAlarm(), readArmed(), wifiUp())
	defer log.Printf("sleep-hook %s: complete", phase)
	if phase == "pre" {
		if err := beforeSleep(); err != nil {
			log.Printf("sleep-hook pre: %v", err)
		}
		return nil
	}
	if err := afterWake(); err != nil {
		log.Printf("sleep-hook post: %v", err)
	}
	return nil
}

func beforeSleep() error {
	cfg, err := Load()
	if err != nil {
		log.Printf("sleep-hook pre: load config: %v", err)
		return armNextAlarm(nil)
	}
	stale := imageStale(6 * time.Hour)
	log.Printf("sleep-hook pre: timezone=%s slots=%s stale=%t wifi=%t", cfg.Timezone, cfg.Slots, stale, wifiUp())
	if stale && wifiUp() {
		slot := "stale-on-sleep"
		if slotDue(time.Now(), cfg.Timezone, cfg.Slots, 12*time.Minute) {
			slot = currentSlotLabel(cfg, time.Now())
		}
		if err := refresh(cfg, slot, 18*time.Second); err != nil {
			log.Printf("sleep-hook pre: refresh: %v", err)
		}
	}
	return armNextAlarm(cfg)
}

func afterWake() error {
	cfg, err := Load()
	if err != nil {
		log.Printf("sleep-hook post: load config: %v", err)
		return nil
	}
	now := time.Now()
	armed := readArmed()
	scheduled := scheduledWake(now, armed) || slotDue(now, cfg.Timezone, cfg.Slots, 12*time.Minute)
	log.Printf("sleep-hook post: now=%s timezone=%s slots=%s armed=%d scheduled=%t", now.UTC().Format(time.RFC3339), cfg.Timezone, cfg.Slots, armed, scheduled)
	if !scheduled {
		return nil
	}
	release, err := holdSleep()
	if err != nil {
		log.Printf("sleep-hook post: sleep inhibitor: %v", err)
		release = func() {}
	}
	defer release()
	if err := refresh(cfg, currentSlotLabel(cfg, now), 40*time.Second); err != nil {
		log.Printf("suspend refresh skipped: %v", err)
	}
	return nil
}

func refresh(cfg *Config, slot string, wait time.Duration) error {
	start := time.Now()
	stage := "wifi"
	log.Printf("refresh: slot=%s waiting for network (%s)", slot, wait)
	if err := waitNetwork(cfg.ServerURL, wait); err != nil {
		log.Printf("refresh: slot=%s network failed: %v", slot, err)
		_ = Report(cfg, reportPayload(slot, "failed", stage, err.Error(), "", start))
		return err
	}
	log.Printf("refresh: slot=%s network ready after %s", slot, time.Since(start).Round(time.Millisecond))
	stage = "download"
	hash, unchanged, err := FetchFresh(cfg)
	result := "success"
	msg := ""
	if err != nil {
		result = "failed"
		msg = err.Error()
	} else if unchanged {
		result = "unchanged"
	}
	log.Printf("refresh: slot=%s download result=%s hash=%s error=%q", slot, result, hash, msg)
	if err == nil && !unchanged {
		if drawErr := redrawDashboard(); drawErr != nil {
			stage, result, msg, err = "display", "failed", drawErr.Error(), drawErr
			log.Printf("refresh: slot=%s display failed: %v", slot, drawErr)
		} else {
			log.Printf("refresh: slot=%s display refreshed", slot)
		}
	}
	_ = Report(cfg, reportPayload(slot, result, stage, msg, hash, start))
	return err
}

// xochitl draws the sleep screen before the pre hook, and may keep it on the
// panel during an RTC upkeep wake. Update the panel as well as the PNG on disk.
func redrawDashboard() error {
	f, err := os.Open(ImagePath())
	if err != nil {
		return err
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		return err
	}
	display, err := fb.Open("")
	if err != nil {
		return err
	}
	if err := display.DrawImage(img, fb.WaveformGC16, true); err != nil {
		_ = display.Close()
		return err
	}
	return display.Close()
}

func reportPayload(slot, result, stage, msg, hash string, start time.Time) map[string]any {
	wifi := "down"
	if wifiUp() {
		wifi = "up"
	}
	return map[string]any{
		"at":            time.Now().UTC(),
		"slot":          slot,
		"result":        result,
		"stage":         stage,
		"error":         msg,
		"imageHash":     hash,
		"durationMs":    time.Since(start).Milliseconds(),
		"agent_version": update.Version,
		"battery":       battery.Percent(),
		"wifi":          wifi,
	}
}

func armNextAlarm(cfg *Config) error {
	timezone, slots := "America/Toronto", "06:00,12:00,17:00"
	if cfg != nil {
		if cfg.Timezone != "" {
			timezone = cfg.Timezone
		}
		if cfg.Slots != "" {
			slots = cfg.Slots
		}
	}
	now := time.Now()
	next, err := NextSlot(now, timezone, slots)
	if err != nil {
		return err
	}
	want := next.Unix()
	current := readAlarm()
	log.Printf("arm: now=%s next=%s epoch=%d existing=%d", now.UTC().Format(time.RFC3339), next.Format(time.RFC3339), want, current)
	if current > now.Unix() && current < want {
		log.Printf("arm: preserving earlier firmware alarm=%d", current)
		return writeArmed(0)
	}
	if err := writeAlarm(want); err != nil {
		return err
	}
	if actual := readAlarm(); actual != want {
		return fmt.Errorf("RTC alarm readback=%d, expected=%d", actual, want)
	}
	log.Printf("arm: verified RTC alarm=%d", want)
	return writeArmed(want)
}

func scheduledWake(now time.Time, armed int64) bool {
	if armed <= 0 {
		return false
	}
	delta := now.Unix() - armed
	return delta >= -30 && delta <= 180
}

func currentSlotLabel(cfg *Config, now time.Time) string {
	loc, err := time.LoadLocation(cfg.Timezone)
	if err != nil {
		loc = time.UTC
	}
	local := now.In(loc)
	best := "timer"
	for _, slot := range parseSlots(cfg.Slots) {
		at := time.Date(local.Year(), local.Month(), local.Day(), slot.hour, slot.min, 0, 0, loc)
		delta := local.Sub(at)
		if delta >= -2*time.Minute && delta <= 12*time.Minute {
			best = fmt.Sprintf("%02d:%02d", slot.hour, slot.min)
		}
	}
	return best
}

func holdSleep() (func(), error) {
	cmd := exec.Command("systemd-inhibit", "--what=sleep:idle", "--who=daily-reader", "--why=Refreshing suspend screen", "--mode=block", "sleep", "90")
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	return func() {
		_ = cmd.Process.Kill()
		_, _ = cmd.Process.Wait()
	}, nil
}

func waitNetwork(server string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	var last error
	for time.Now().Before(deadline) {
		if wifiUp() {
			if err := pingServer(server); err == nil {
				return nil
			} else {
				last = err
			}
		} else {
			last = fmt.Errorf("wifi down")
		}
		time.Sleep(2 * time.Second)
	}
	if last == nil {
		last = fmt.Errorf("network timeout")
	}
	return last
}

func pingServer(server string) error {
	client := &http.Client{Timeout: 4 * time.Second}
	url := strings.TrimRight(server, "/") + "/healthz"
	resp, err := client.Get(url)
	if err != nil {
		return err
	}
	io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	if resp.StatusCode >= 500 {
		return fmt.Errorf("healthz HTTP %d", resp.StatusCode)
	}
	return nil
}

func wifiUp() bool {
	b, err := os.ReadFile(wifiState)
	if err != nil {
		return false
	}
	return strings.TrimSpace(string(b)) == "up"
}

func imageStale(maxAge time.Duration) bool {
	info, err := os.Stat(ImagePath())
	if err != nil {
		return true
	}
	return time.Since(info.ModTime()) > maxAge
}

func readAlarm() int64 {
	b, err := os.ReadFile(rtcAlarmPath)
	if err != nil {
		return 0
	}
	n, _ := strconv.ParseInt(strings.TrimSpace(string(b)), 10, 64)
	return n
}

func writeAlarm(epoch int64) error {
	if err := os.WriteFile(rtcAlarmPath, []byte("0\n"), 0o644); err != nil {
		return err
	}
	if epoch <= 0 {
		return nil
	}
	return os.WriteFile(rtcAlarmPath, []byte(strconv.FormatInt(epoch, 10)+"\n"), 0o644)
}

func readArmed() int64 {
	b, err := os.ReadFile(armedPath)
	if err != nil {
		return 0
	}
	n, _ := strconv.ParseInt(strings.TrimSpace(string(b)), 10, 64)
	return n
}

func writeArmed(epoch int64) error {
	if err := os.MkdirAll("/home/root/.local/share/daily-reader", 0o755); err != nil {
		return err
	}
	return os.WriteFile(armedPath, []byte(strconv.FormatInt(epoch, 10)+"\n"), 0o644)
}

// ClearAlarm drops a leftover RTC wake so uninstall does not keep waking the tablet.
func ClearAlarm() error {
	_ = os.Remove(armedPath)
	current := readAlarm()
	if current == 0 {
		return nil
	}
	return writeAlarm(0)
}
