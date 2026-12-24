package ui

import (
	"errors"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"news-reader/dailyrm/config"
	"news-reader/dailyrm/fb"
	"news-reader/model"
)

type memFB struct {
	w, h int
	img  image.Image
}

func (d *memFB) Size() (int, int) { return d.w, d.h }
func (d *memFB) DrawRGB565([]byte, uint32, bool) error {
	return nil
}
func (d *memFB) DrawRegionRGB565(image.Rectangle, []byte, uint32) error {
	return nil
}
func (d *memFB) DrawImage(img image.Image, _ uint32, _ bool) error {
	d.img = img
	return nil
}
func (d *memFB) Clear() error { return nil }
func (d *memFB) Close() error { return nil }

func TestOfflineScreenHasRecoveryActions(t *testing.T) {
	dev := &memFB{w: model.EinkWidth, h: model.EinkHeight}
	app := New(&config.Config{ServerURL: "http://10.0.0.85:8099", Token: "tok"}, "", nil, nil, dev, nil)
	app.showOffline(errors.New("dial tcp 10.0.0.85:8099: connect: connection refused"))
	if app.view != viewOffline {
		t.Fatalf("view %v", app.view)
	}
	for _, id := range []string{"server", "change", "reload", "settings", "exit"} {
		if !hasOfflineHit(app.offlineHits, id) {
			t.Fatalf("missing hit %s: %+v", id, app.offlineHits)
		}
	}
	if app.offlineMsg != app.tr("conn_server_down") {
		t.Fatalf("message %q", app.offlineMsg)
	}
	if dev.img == nil || dev.img.Bounds().Dx() != model.EinkWidth {
		t.Fatal("offline screen was not drawn")
	}
	if path := os.Getenv("DAILY_RM_PREVIEW"); path != "" {
		f, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, dev.img); err != nil {
			t.Fatal(err)
		}
	}
}

func TestConnectingScreenCanExit(t *testing.T) {
	dev := &memFB{w: model.EinkWidth, h: model.EinkHeight}
	app := New(&config.Config{ServerURL: "http://10.0.0.85:8099"}, "", nil, nil, dev, nil)
	app.drawConnecting()
	if !hasOfflineHit(app.offlineHits, "exit") {
		t.Fatal("connecting screen should offer exit")
	}
}

func TestSettingsPowerOffActionVisible(t *testing.T) {
	dev := &memFB{w: model.EinkWidth, h: model.EinkHeight}
	app := New(&config.Config{}, "", nil, nil, dev, nil)
	app.openSettings("")
	for _, hit := range app.settingsHits {
		if hit.ID == "poweroff" {
			if hit.Y+hit.H > model.EinkHeight {
				t.Fatal("power-off action is outside the screen")
			}
			for _, row := range app.settingRows() {
				if row == hit.ID {
					return
				}
			}
			t.Fatal("power-off action cannot be selected with the hardware buttons")
		}
	}
	t.Fatal("power-off action has no touch target")
}

func hasOfflineHit(hits []model.HitBox, id string) bool {
	for _, h := range hits {
		if h.ID == id {
			return true
		}
	}
	return false
}

func TestSleepHookScriptSkipsFailure(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "packaging", "daily-reader-sleep"))
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	if !strings.Contains(s, "|| true") || !strings.Contains(s, "exit 0") {
		t.Fatalf("sleep script should ignore server failures:\n%s", s)
	}
}

var _ fb.Device = (*memFB)(nil)
