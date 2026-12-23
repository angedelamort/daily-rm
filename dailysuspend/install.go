package dailysuspend

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"news-reader/dailyrm/launcher"
)

const (
	HookPath    = "/lib/systemd/system-sleep/daily-reader"
	altHookPath = "/usr/lib/systemd/system-sleep/daily-reader"
	xochitlConf = "/home/root/.config/remarkable/xochitl.conf"
	sleepKey    = "SleepScreenPath="
	suspendBin  = "/home/root/apps/daily-suspend"
	stockSleep  = "/usr/share/remarkable/suspended.png"
	backupSleep = "/home/root/splash-backup/suspended.png"
)

const hookScript = `#!/bin/sh
# Daily Reader: wake the tablet, refresh the suspend screen, then sleep again.
# A missing binary or unreachable server must not fail suspend/resume.
case "$1" in
  pre|post)
    if [ -x /home/root/apps/daily-suspend ]; then
      /home/root/apps/daily-suspend sleep-hook "$1" || true
    fi
    ;;
esac
exit 0
`

// Installed reports whether the sleep/update hook is present.
func Installed() bool {
	for _, path := range []string{HookPath, altHookPath} {
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			return true
		}
	}
	return false
}

// Install writes the sleep hook, points xochitl at the dashboard PNG, and fetches once.
func Install() error {
	if _, err := os.Stat(suspendBin); err != nil {
		return fmt.Errorf("daily-suspend is missing; install the GitHub release first")
	}
	if err := os.MkdirAll(filepath.Dir(HookPath), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(HookPath, []byte(hookScript), 0o755); err != nil {
		return err
	}
	if err := os.Chmod(HookPath, 0o755); err != nil {
		return err
	}
	if err := setSleepScreenPath(ImagePath()); err != nil {
		return err
	}
	if cfg, err := Load(); err == nil && cfg.Token != "" && cfg.ServerURL != "" {
		_, _, _ = Fetch(cfg)
	}
	if _, err := os.Stat("/home/root/apps/daily-rm-launcher"); err == nil {
		_ = launcher.Install()
	}
	restartXochitlIfRunning()
	return nil
}

// Uninstall restores the stock sleep screen and removes the wake hook.
func Uninstall() error {
	_ = os.Remove(HookPath)
	_ = os.Remove(altHookPath)
	_ = ClearAlarm()
	if err := setSleepScreenPath(""); err != nil {
		return err
	}
	if _, err := os.Stat(backupSleep); err == nil {
		if current, err := os.ReadFile(stockSleep); err == nil {
			if dash, err := os.ReadFile(ImagePath()); err == nil && string(current) == string(dash) {
				_ = copyFile(backupSleep, stockSleep)
			}
		}
	}
	restartXochitlIfRunning()
	return nil
}

func setSleepScreenPath(path string) error {
	if err := os.MkdirAll(filepath.Dir(xochitlConf), 0o755); err != nil {
		return err
	}
	text := ""
	if b, err := os.ReadFile(xochitlConf); err == nil {
		text = string(b)
	}
	return os.WriteFile(xochitlConf, []byte(rewriteSleepPath(text, path)), 0o644)
}

func rewriteSleepPath(text, path string) string {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	var kept []string
	for _, ln := range lines {
		if strings.HasPrefix(strings.TrimSpace(ln), sleepKey) {
			continue
		}
		kept = append(kept, ln)
	}
	if path != "" {
		inserted := false
		var out []string
		for _, ln := range kept {
			out = append(out, ln)
			if !inserted && strings.TrimSpace(ln) == "[General]" {
				out = append(out, sleepKey+path)
				inserted = true
			}
		}
		if !inserted {
			out = append([]string{"[General]", sleepKey + path}, out...)
		}
		kept = out
	}
	body := strings.Join(kept, "\n")
	if !strings.HasSuffix(body, "\n") {
		body += "\n"
	}
	return body
}

func restartXochitlIfRunning() {
	if err := exec.Command("systemctl", "is-active", "--quiet", "xochitl.service").Run(); err != nil {
		return
	}
	_ = exec.Command("systemctl", "restart", "xochitl.service").Run()
}

func copyFile(src, dest string) error {
	b, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dest, b, 0o644)
}
