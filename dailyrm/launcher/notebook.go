package launcher

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const (
	notebookConfig = "/home/root/.config/daily-reader/launcher-notebook"
	xochitlConfig  = "/home/root/.config/remarkable/xochitl.conf"
	documentDir    = "/home/root/.local/share/remarkable/xochitl"
)

// Notebook watches the stock reader for the Daily Reader shortcut document.
type Notebook struct {
	id    string
	armed bool
}

// LoadNotebook returns nil when the shortcut is not configured.
func LoadNotebook() (*Notebook, error) {
	data, err := os.ReadFile(notebookConfig)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	path := filepath.Clean(strings.TrimSpace(string(data)))
	if filepath.Dir(path) != documentDir || filepath.Ext(path) != ".metadata" {
		return nil, fmt.Errorf("invalid launcher document path")
	}
	if _, err := os.Stat(path); err != nil {
		return nil, err
	}
	return &Notebook{id: strings.TrimSuffix(filepath.Base(path), ".metadata")}, nil
}

// BookInstalled reports whether My Files has a Daily Reader shortcut.
func BookInstalled() bool {
	n, err := LoadNotebook()
	return err == nil && n != nil
}

// Opened reports a fresh opening of the shortcut document.
func (n *Notebook) Opened(ctx context.Context) bool {
	data, err := os.ReadFile(xochitlConfig)
	if err != nil || len(data) == 0 {
		return false
	}
	if !n.armed && !documentIsOpen(string(data), n.id) {
		ctx, cancel := context.WithTimeout(ctx, time.Second)
		defer cancel()
		if state, err := ActiveState(ctx, "xochitl.service"); err != nil || state != "active" {
			return false
		}
	}
	return n.observe(string(data))
}

func (n *Notebook) observe(settings string) bool {
	if documentIsOpen(settings, n.id) {
		wasArmed := n.armed
		n.armed = false
		return wasArmed
	}
	n.armed = true
	return false
}

func documentIsOpen(settings, id string) bool {
	for _, line := range strings.Split(settings, "\n") {
		if value, ok := strings.CutPrefix(line, "LastOpen="); ok {
			return strings.Contains(value, id)
		}
	}
	return false
}

// ClearLauncherDocument closes only the Daily Reader shortcut before xochitl restarts.
func ClearLauncherDocument() error {
	notebook, err := LoadNotebook()
	if err != nil || notebook == nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	state, err := ActiveState(ctx, "xochitl.service")
	if err != nil {
		return err
	}
	if state != "inactive" && state != "failed" {
		return nil
	}
	info, err := os.Lstat(xochitlConfig)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("xochitl settings are not a regular file")
	}
	data, err := os.ReadFile(xochitlConfig)
	if err != nil {
		return err
	}
	updated, changed := closeDocument(string(data), notebook.id)
	if !changed {
		return nil
	}
	tmp, err := os.CreateTemp(filepath.Dir(xochitlConfig), ".daily-return-home-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if err := tmp.Chmod(info.Mode().Perm()); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.WriteString(updated); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), xochitlConfig)
}

func closeDocument(settings, id string) (string, bool) {
	if !documentIsOpen(settings, id) {
		return settings, false
	}
	lines := strings.Split(settings, "\n")
	for i, line := range lines {
		if strings.HasPrefix(line, "LastOpen=") {
			lines[i] = "LastOpen="
			if strings.HasSuffix(line, "\r") {
				lines[i] += "\r"
			}
			break
		}
	}
	return strings.Join(lines, "\n"), true
}

// ActiveState reads a systemd unit state.
func ActiveState(ctx context.Context, unit string) (string, error) {
	output, err := exec.CommandContext(ctx, "systemctl", "show", "-p", "ActiveState", unit).Output()
	if err != nil {
		return "", err
	}
	state, ok := strings.CutPrefix(strings.TrimSpace(string(output)), "ActiveState=")
	if !ok {
		return "", fmt.Errorf("unexpected systemctl state: %q", output)
	}
	return state, nil
}
