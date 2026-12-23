package update

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const (
	repoURL   = "https://github.com/angedelamort/daily-rm"
	latestURL = "https://api.github.com/repos/angedelamort/daily-rm/releases/latest"
)

// Version is set by the release workflow.
var Version = "dev"

type Release struct {
	Tag            string
	ReaderURL      string
	SuspendURL     string
	LauncherURL    string
	ReaderDigest   []byte
	SuspendDigest  []byte
	LauncherDigest []byte
	ReaderSize     int64
	SuspendSize    int64
	LauncherSize   int64
}

func Check(ctx context.Context) (*Release, error) {
	rel, err := Latest(ctx)
	if err != nil {
		return nil, err
	}
	if installed := parseVersion(strings.TrimSuffix(Version, "-dev")); installed != nil && compare(parseVersion(rel.Tag), installed) <= 0 {
		return nil, nil
	}
	return rel, nil
}

// Latest returns the newest stable GitHub release, even when it is already installed.
func Latest(ctx context.Context) (*Release, error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, latestURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub HTTP %d", resp.StatusCode)
	}
	var raw struct {
		Tag        string `json:"tag_name"`
		Draft      bool   `json:"draft"`
		Prerelease bool   `json:"prerelease"`
		Assets     []struct {
			Name   string `json:"name"`
			Size   int64  `json:"size"`
			Digest string `json:"digest"`
		} `json:"assets"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&raw); err != nil {
		return nil, err
	}
	if raw.Draft || raw.Prerelease || parseVersion(raw.Tag) == nil {
		return nil, fmt.Errorf("unsupported release %q", raw.Tag)
	}
	rel := &Release{Tag: raw.Tag}
	for _, a := range raw.Assets {
		digest, err := hex.DecodeString(strings.TrimPrefix(a.Digest, "sha256:"))
		if err != nil || len(digest) != sha256.Size {
			continue
		}
		url := repoURL + "/releases/download/" + raw.Tag + "/" + a.Name
		switch a.Name {
		case "daily-rm-linux-armv7":
			rel.ReaderURL, rel.ReaderDigest, rel.ReaderSize = url, digest, a.Size
		case "daily-suspend-linux-armv7":
			rel.SuspendURL, rel.SuspendDigest, rel.SuspendSize = url, digest, a.Size
		case "daily-rm-launcher-linux-armv7":
			rel.LauncherURL, rel.LauncherDigest, rel.LauncherSize = url, digest, a.Size
		}
	}
	if rel.ReaderURL == "" {
		return nil, errors.New("latest release has no daily-rm binary")
	}
	return rel, nil
}

// EnsureSuspend downloads daily-suspend from the latest GitHub release when missing.
func EnsureSuspend(ctx context.Context) error {
	if _, err := os.Stat("/home/root/apps/daily-suspend"); err == nil {
		return nil
	}
	if !Supported() {
		return errors.New("installation is available on the reMarkable tablet")
	}
	rel, err := Latest(ctx)
	if err != nil {
		return err
	}
	if rel.SuspendURL == "" {
		return errors.New("latest release has no daily-suspend binary")
	}
	return downloadReplace(ctx, "/home/root/apps/daily-suspend", rel.SuspendURL, rel.SuspendDigest, rel.SuspendSize)
}

// EnsureLauncher downloads daily-rm-launcher from the latest GitHub release when missing.
func EnsureLauncher(ctx context.Context) error {
	if _, err := os.Stat("/home/root/apps/daily-rm-launcher"); err == nil {
		return nil
	}
	if !Supported() {
		return errors.New("installation is available on the reMarkable tablet")
	}
	rel, err := Latest(ctx)
	if err != nil {
		return err
	}
	if rel.LauncherURL == "" {
		return errors.New("latest release has no daily-rm-launcher binary")
	}
	return downloadReplace(ctx, "/home/root/apps/daily-rm-launcher", rel.LauncherURL, rel.LauncherDigest, rel.LauncherSize)
}

func parseVersion(tag string) []uint64 {
	if !strings.HasPrefix(tag, "v") {
		return nil
	}
	parts := strings.Split(tag[1:], ".")
	if len(parts) != 3 {
		return nil
	}
	out := make([]uint64, 3)
	for i, p := range parts {
		n, err := strconv.ParseUint(p, 10, 64)
		if err != nil {
			return nil
		}
		out[i] = n
	}
	return out
}

func compare(a, b []uint64) int {
	for i := 0; i < 3; i++ {
		if a[i] < b[i] {
			return -1
		}
		if a[i] > b[i] {
			return 1
		}
	}
	return 0
}

func Supported() bool { return runtime.GOOS == "linux" && runtime.GOARCH == "arm" }

func Install(ctx context.Context, rel *Release) (string, error) {
	if !Supported() {
		return "", errors.New("installation is available on the reMarkable tablet")
	}
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if err := downloadReplace(ctx, exe, rel.ReaderURL, rel.ReaderDigest, rel.ReaderSize); err != nil {
		return "", err
	}
	if rel.SuspendURL != "" {
		_ = downloadReplace(ctx, "/home/root/apps/daily-suspend", rel.SuspendURL, rel.SuspendDigest, rel.SuspendSize)
	}
	if rel.LauncherURL != "" {
		_ = downloadReplace(ctx, "/home/root/apps/daily-rm-launcher", rel.LauncherURL, rel.LauncherDigest, rel.LauncherSize)
		_ = exec.Command("systemctl", "try-restart", "daily-rm-launcher.service").Run()
	}
	if _, err := os.Stat("/lib/systemd/system-sleep/daily-reader"); err == nil {
		_ = execInstallHook()
	}
	return exe, nil
}

func execInstallHook() error {
	return os.WriteFile("/lib/systemd/system-sleep/daily-reader", []byte("#!/bin/sh\ncase \"$1\" in\n  pre|post)\n    if [ -x /home/root/apps/daily-suspend ]; then\n      /home/root/apps/daily-suspend sleep-hook \"$1\" || true\n    fi\n    ;;\nesac\nexit 0\n"), 0o755)
}

func downloadReplace(ctx context.Context, dest, url string, digest []byte, size int64) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download HTTP %d", resp.StatusCode)
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(dest), ".daily-update-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	hash := sha256.New()
	n, err := io.Copy(io.MultiWriter(tmp, hash), io.LimitReader(resp.Body, size+1))
	tmp.Close()
	if err != nil {
		return err
	}
	if n != size || hex.EncodeToString(hash.Sum(nil)) != hex.EncodeToString(digest) {
		return errors.New("download digest mismatch")
	}
	if err := os.Chmod(tmp.Name(), 0o755); err != nil {
		return err
	}
	_ = os.Remove(dest + ".previous")
	if _, err := os.Stat(dest); err == nil {
		_ = os.Rename(dest, dest+".previous")
	}
	return os.Rename(tmp.Name(), dest)
}

type RestartRequired struct{ Path string }

func (r *RestartRequired) Error() string { return "restart requested after update" }
