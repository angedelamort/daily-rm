package launcher

import (
	_ "embed"
	"fmt"
	"os"
	"os/exec"
)

const (
	readerService   = "/etc/systemd/system/daily-rm.service"
	launcherService = "/etc/systemd/system/daily-rm-launcher.service"
	launcherBin     = "/home/root/apps/daily-rm-launcher"
	readerBin       = "/home/root/apps/daily-rm"
)

//go:embed daily-rm.service
var readerUnit string

//go:embed daily-rm-launcher.service
var launcherUnit string

// Install writes the fake book, systemd units, and starts the library launcher.
func Install() error {
	if _, err := os.Stat(readerBin); err != nil {
		return fmt.Errorf("daily-rm is missing")
	}
	if _, err := os.Stat(launcherBin); err != nil {
		return fmt.Errorf("daily-rm-launcher is missing; install the GitHub release first")
	}
	if err := EnsureBook(); err != nil {
		return err
	}
	if err := os.WriteFile(readerService, []byte(readerUnit), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(launcherService, []byte(launcherUnit), 0o644); err != nil {
		return err
	}
	if err := exec.Command("systemctl", "daemon-reload").Run(); err != nil {
		return err
	}
	if err := exec.Command("systemctl", "enable", "--now", "daily-rm-launcher.service").Run(); err != nil {
		return err
	}
	return nil
}
