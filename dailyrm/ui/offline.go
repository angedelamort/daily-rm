package ui

import (
	"context"
	"image"
	"image/color"
	"image/draw"
	"log"
	"strings"

	"news-reader/dailyrm/config"
	"news-reader/dailyrm/fb"
	"news-reader/dailyrm/input"
	"news-reader/model"
)

const (
	offlineBtnX = 48
	offlineBtnW = 1308
	offlineBtnH = 92
	offlineBtnG = 22
)

func (a *App) showOffline(err error) {
	if err != nil {
		log.Printf("ui: %v", err)
	}
	a.loading = false
	a.offlineMsg = a.friendlyConnError(err)
	a.view = viewOffline
	a.drawOffline()
}

func (a *App) friendlyConnError(err error) string {
	if err == nil {
		return a.tr("conn_body")
	}
	s := strings.ToLower(err.Error())
	switch {
	case strings.Contains(s, "http 401"), strings.Contains(s, "http 403"):
		return a.tr("conn_need_pair")
	case strings.Contains(s, "connection refused"), strings.Contains(s, "actively refused"):
		return a.tr("conn_server_down")
	default:
		return a.tr("conn_body")
	}
}

func (a *App) drawConnecting() {
	img := a.blankScreen()
	drawUIText(img, 48, 120, a.tr("app_name"), 28, true)
	msg := a.connectingText
	if msg == "" {
		msg = a.tr("conn_connecting")
	}
	drawUIText(img, 48, 220, msg, 42, true)
	if a.cfg.ServerURL != "" {
		drawUIText(img, 48, 290, clip(a.cfg.ServerURL, 52), 24, false)
	}
	exit := image.Rect(offlineBtnX, 1680, offlineBtnX+offlineBtnW, 1680+offlineBtnH)
	outline(img, exit)
	drawUICentered(img, exit, a.tr("set_exit"), 28, true, color.Gray{Y: 0})
	a.offlineHits = []model.HitBox{{ID: "exit", X: exit.Min.X, Y: exit.Min.Y, W: exit.Dx(), H: exit.Dy()}}
	drawUIText(img, 48, a.h-40, a.tr("set_hold_hint"), 20, false)
	_ = a.fb.DrawImage(img, fb.WaveformGC16, true)
}

func (a *App) drawOffline() {
	img := a.blankScreen()
	drawUIText(img, 48, 100, a.tr("app_name"), 26, true)
	drawUIText(img, 48, 180, a.tr("conn_title"), 40, true)

	y := 240
	for _, line := range wrapUI(a.offlineMsg, 24, false, 1300) {
		drawUIText(img, 48, y, line, 24, false)
		y += 38
	}

	box := image.Rect(48, 360, 1356, 500)
	outline(img, box)
	drawUIText(img, 72, 408, a.tr("set_server"), 22, true)
	url := a.cfg.ServerURL
	if url == "" {
		url = a.tr("conn_no_server")
	}
	drawUIText(img, 72, 464, clip(url, 52), 26, false)

	hits := []model.HitBox{{ID: "server", X: box.Min.X, Y: box.Min.Y, W: box.Dx(), H: box.Dy()}}
	buttons := []struct {
		id, label string
		fill      bool
	}{
		{"change", a.tr("conn_change"), false},
		{"reload", a.tr("set_save"), true},
		{"settings", a.tr("settings"), false},
		{"exit", a.tr("set_exit"), false},
	}
	top := 548
	for i, b := range buttons {
		r := image.Rect(offlineBtnX, top+i*(offlineBtnH+offlineBtnG), offlineBtnX+offlineBtnW, top+i*(offlineBtnH+offlineBtnG)+offlineBtnH)
		if b.fill {
			fill(img, r, color.Gray{Y: 20})
			drawUICentered(img, r, b.label, 30, true, color.Gray{Y: 255})
		} else {
			outline(img, r)
			drawUICentered(img, r, b.label, 30, true, color.Gray{Y: 0})
		}
		hits = append(hits, model.HitBox{ID: b.id, X: r.Min.X, Y: r.Min.Y, W: r.Dx(), H: r.Dy()})
	}
	a.offlineHits = hits
	drawUIText(img, 48, a.h-40, a.tr("set_hold_hint"), 20, false)
	_ = a.fb.DrawImage(img, fb.WaveformGC16, true)
}

func (a *App) handleConnecting(e input.Event) error {
	if e.Kind == input.Tap {
		for _, h := range a.offlineHits {
			if e.X >= h.X && e.Y >= h.Y && e.X < h.X+h.W && e.Y < h.Y+h.H && h.ID == "exit" {
				return context.Canceled
			}
		}
	}
	return nil
}

func (a *App) handleOffline(ctx context.Context, e input.Event) error {
	switch e.Kind {
	case input.KeyHome:
		a.reloadHome(ctx)
		return nil
	case input.Tap:
		for _, h := range a.offlineHits {
			if e.X < h.X || e.Y < h.Y || e.X >= h.X+h.W || e.Y >= h.Y+h.H {
				continue
			}
			switch h.ID {
			case "server", "change":
				a.editReturn = viewOffline
				a.beginEdit(0, a.cfg.ServerURL)
			case "reload":
				_ = config.Save(a.cfgPath, a.cfg)
				a.client.Set(a.cfg.ServerURL, a.cfg.Token)
				a.reloadHome(ctx)
			case "settings":
				a.openSettings(a.offlineMsg)
			case "exit":
				return context.Canceled
			}
			return nil
		}
	}
	return nil
}

func (a *App) blankScreen() *image.Gray {
	img := image.NewGray(image.Rect(0, 0, a.w, a.h))
	draw.Draw(img, img.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	return img
}

func wrapUI(s string, size int, bold bool, maxW int) []string {
	words := strings.Fields(s)
	if len(words) == 0 {
		return nil
	}
	var lines []string
	cur := words[0]
	for _, w := range words[1:] {
		try := cur + " " + w
		if uiTextWidth(try, size, bold) <= maxW {
			cur = try
			continue
		}
		lines = append(lines, cur)
		cur = w
	}
	return append(lines, cur)
}
