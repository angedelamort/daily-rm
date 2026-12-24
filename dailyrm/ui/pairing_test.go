package ui

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"news-reader/dailyrm/api"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"news-reader/dailyrm/config"
	"news-reader/model"
)

func TestServerChangeClearsPairing(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	cfg := &config.Config{
		ServerURL: "http://10.0.0.85:8099",
		DeviceID:  "old-device",
		Token:     "old-token",
		FontSize:  "medium",
	}
	if err := config.Save(path, cfg); err != nil {
		t.Fatal(err)
	}
	dev := &memFB{w: model.EinkWidth, h: model.EinkHeight}
	app := New(cfg, path, nil, nil, dev, nil)
	app.editField = 0
	app.editBuf = "http://10.0.0.81:9474"
	if err := app.commitEdit(); err != nil {
		t.Fatal(err)
	}
	if app.cfg.Token != "" || app.cfg.DeviceID != "" {
		t.Fatalf("pairing kept after server change: %+v", app.cfg)
	}
	if app.cfg.ServerURL != "http://10.0.0.81:9474" {
		t.Fatalf("url %q", app.cfg.ServerURL)
	}
	saved, _, err := config.LoadOrCreate(path)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Token != "" || saved.DeviceID != "" {
		t.Fatalf("saved pairing remained: %+v", saved)
	}
	if app.view != viewSettings {
		t.Fatalf("view %v", app.view)
	}
}

func TestUnauthorizedClearsPairing(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	cfg := &config.Config{ServerURL: "http://10.0.0.81:9474", DeviceID: "dev", Token: "tok", FontSize: "medium"}
	if err := config.Save(path, cfg); err != nil {
		t.Fatal(err)
	}
	dev := &memFB{w: model.EinkWidth, h: model.EinkHeight}
	app := New(cfg, path, nil, nil, dev, nil)
	app.handleConnectError(errors.New("home HTTP 401"))
	if app.cfg.Token != "" {
		t.Fatal("401 should drop the stale token")
	}
	if app.view != viewSettings {
		t.Fatalf("view %v", app.view)
	}
}

func TestSettingsBackRestoresHome(t *testing.T) {
	dev := &memFB{w: model.EinkWidth, h: model.EinkHeight}
	app := New(&config.Config{ServerURL: "http://10.0.0.81:9474", Token: "tok"}, "", nil, nil, dev, nil)
	img := image.NewGray(image.Rect(0, 0, model.EinkWidth, model.EinkHeight))
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	app.homePNG = buf.Bytes()
	app.view = viewSettings
	app.leaveSettings(context.Background())
	if app.view != viewHome {
		t.Fatalf("view %v", app.view)
	}
	if app.view == viewConnecting {
		t.Fatal("settings back should not open the connecting screen")
	}
	if dev.img == nil {
		t.Fatal("home screen was not redrawn")
	}
}

func TestSameServerKeepsPairing(t *testing.T) {
	if !sameServerURL("http://10.0.0.81:9474/", "http://10.0.0.81:9474") {
		t.Fatal("trailing slash should not count as a new server")
	}
	if sameServerURL("http://10.0.0.85:8099", "http://10.0.0.81:9474") {
		t.Fatal("different hosts must be treated as a server change")
	}
}

func TestCachedEditionPrefetch(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		q := r.URL.Query()
		if q.Get("screen") != "1" {
			t.Error("expected a single request for hits and pixels")
		}
		page := 0
		if q.Get("page") == "1" {
			page = 1
			if q.Get("story") != "21" {
				t.Error("next page changed edition")
			}
		}
		json.NewEncoder(w).Encode(model.HomePage{Page: page, Pages: 2, Edition: []int64{21, 22}, Screen: []byte{byte(page + 1)}, Hits: []model.HitBox{{ID: "exit", X: page + 1}}})
	}))
	defer server.Close()
	a := &App{client: api.New(server.URL, "token"), category: "top"}
	front := pageKey{"top", 0}
	initial := a.requestPage(front, "fr").wait()
	if initial.err != nil {
		t.Fatal(initial.err)
	}
	a.applyHome(initial)
	next := a.edition.pages[pageKey{"top", 1}]
	if next == nil {
		t.Fatal("page not prefetched")
	}
	second := next.wait()
	if second.err != nil || second.png[0] != 2 || second.home.Hits[0].X != 2 {
		t.Fatalf("page mismatch %v", second.err)
	}
	again := a.requestPage(front, "fr").wait()
	if again.png[0] != 1 || again.home.Hits[0].X != 1 || requests.Load() != 2 {
		t.Fatal("back navigation missed cache")
	}
	a.edition.started = time.Now().Add(-30 * time.Minute)
	if res := a.requestPage(front, "fr").wait(); res.err != nil || requests.Load() != 3 {
		t.Fatal("expired page reused")
	}
}
