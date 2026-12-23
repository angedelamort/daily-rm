package render

import (
	"image"
	"image/color"

	"news-reader/i18n"
	"news-reader/model"
)

const (
	moreRowTop  = 168
	moreRowH    = 108
	moreRowBoxH = 96
	morePinW    = 88
)

// MoreBackHit is the tappable Back control on the extra-categories page.
func MoreBackHit() model.HitBox {
	return model.HitBox{ID: "back", X: 36, Y: 16, W: 220, H: 64}
}

func moreRowRect(i int) image.Rectangle {
	y := moreRowTop + i*moreRowH
	return image.Rect(48, y, 1356, y+moreRowBoxH)
}

func morePinRect(row image.Rectangle) image.Rectangle {
	return image.Rect(row.Max.X-morePinW-12, row.Min.Y+14, row.Max.X-12, row.Max.Y-14)
}

// MoreHits returns tappable regions for every category and its home pin.
func MoreHits(items []model.MoreItem) []model.HitBox {
	hits := []model.HitBox{MoreBackHit()}
	for i, item := range items {
		row := moreRowRect(i)
		pin := morePinRect(row)
		hits = append(hits, model.HitBox{
			ID: "cat:" + item.Slug,
			X:  row.Min.X,
			Y:  row.Min.Y,
			W:  pin.Min.X - row.Min.X - 8,
			H:  row.Dy(),
		})
		if item.Pinned {
			hits = append(hits, model.HitBox{ID: "unpin:" + item.Slug, X: pin.Min.X, Y: pin.Min.Y, W: pin.Dx(), H: pin.Dy()})
			continue
		}
		if item.PinEnabled {
			hits = append(hits, model.HitBox{ID: "pin:" + item.Slug, X: pin.Min.X, Y: pin.Min.Y, W: pin.Dx(), H: pin.Dy()})
		}
	}
	return hits
}

// DrawMorePage lists every category, with a pin to place it on the homepage bar.
func DrawMorePage(lang string, items []model.MoreItem) *image.Gray {
	lang = i18n.Norm(lang)
	img := newCanvas()
	back := MoreBackHit()
	br := image.Rect(back.X, back.Y, back.X+back.W, back.Y+back.H)
	outline(img, br, 2)
	DrawUIIcon(img, "arrow_left", image.Rect(back.X+10, back.Y+12, back.X+50, back.Y+52))
	drawText(img, back.X+56, back.Y+42, i18n.T(lang, "back"), 22, 'b', ink)
	drawCentered(img, image.Rect(280, 16, 1124, 80), i18n.T(lang, "more_title"), 32, 'b', ink)
	hline(img, 36, 1368, 96, 2)
	drawText(img, 48, 140, i18n.T(lang, "more_pin_hint"), 20, 'r', muted)
	if len(items) == 0 {
		drawText(img, 48, 200, i18n.T(lang, "more_empty"), 24, 'r', muted)
		return img
	}
	for i, item := range items {
		row := moreRowRect(i)
		outline(img, row, 2)
		icon := item.Slug
		if uiAsset(icon) == nil {
			icon = "rss"
		}
		DrawUIIcon(img, icon, image.Rect(row.Min.X+20, row.Min.Y+16, row.Min.X+80, row.Min.Y+76))
		label := item.Label
		if label == "" {
			label = i18n.Category(lang, item.Slug)
			if label == item.Slug {
				label = item.Name
			}
		}
		drawText(img, row.Min.X+100, row.Min.Y+60, label, 28, 'b', ink)
		pin := morePinRect(row)
		if !item.Pinned && !item.PinEnabled {
			outlineColor(img, pin, 2, muted)
		} else if item.Pinned {
			outline(img, pin, 3)
		} else {
			outline(img, pin, 2)
		}
		iconName := "bookmark"
		if item.Pinned {
			iconName = "check"
		}
		DrawUIIcon(img, iconName, image.Rect(pin.Min.X+18, pin.Min.Y+10, pin.Max.X-18, pin.Max.Y-10))
	}
	return img
}

func outlineColor(img *image.Gray, r image.Rectangle, thick int, c color.Gray) {
	fill(img, image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+thick), c)
	fill(img, image.Rect(r.Min.X, r.Max.Y-thick, r.Max.X, r.Max.Y), c)
	fill(img, image.Rect(r.Min.X, r.Min.Y, r.Min.X+thick, r.Max.Y), c)
	fill(img, image.Rect(r.Max.X-thick, r.Min.Y, r.Max.X, r.Max.Y), c)
}

const (
	settingsFontChipY = 392
	settingsFontChipH = 84
	settingsFontChipW = 220
	settingsFontChipG = 24
	settingsVersionY  = 590
	settingsAfterFont = 680
	settingsRowH      = 90
)

func normFontSize(name string) string {
	switch name {
	case "small", "large":
		return name
	default:
		return "medium"
	}
}

func fontChipRect(i int) image.Rectangle {
	x := 50 + i*(settingsFontChipW+settingsFontChipG)
	return image.Rect(x, settingsFontChipY, x+settingsFontChipW, settingsFontChipY+settingsFontChipH)
}

func settingsActionRows(installReady bool) []string {
	_ = installReady
	rows := []string{"check", "install", "suspend-install", "book-install"}
	return append(rows, "cache", "save", "exit")
}

func settingsActionRect(index int) image.Rectangle {
	y := settingsAfterFont + index*settingsRowH
	return image.Rect(36, y-52, 1368, y+28)
}

// SettingsHits returns tappable regions on the tablet settings screen.
// Install stays visible so a found update can be applied immediately.
func SettingsHits(installReady bool) []model.HitBox {
	back := ArticleBackHit()
	hits := []model.HitBox{
		back,
		{ID: "server", X: 36, Y: 188, W: 1332, H: 80},
		{ID: "pair", X: 36, Y: 278, W: 1332, H: 80},
	}
	for i, size := range []string{"small", "medium", "large"} {
		r := fontChipRect(i)
		hits = append(hits, model.HitBox{ID: "font:" + size, X: r.Min.X, Y: r.Min.Y, W: r.Dx(), H: r.Dy()})
	}
	for i, id := range settingsActionRows(installReady) {
		r := settingsActionRect(i)
		hits = append(hits, model.HitBox{ID: id, X: r.Min.X, Y: r.Min.Y, W: r.Dx(), H: r.Dy()})
	}
	return hits
}

func drawFontChips(img *image.Gray, lang, selected string) {
	selected = normFontSize(selected)
	drawText(img, 50, 360, i18n.T(lang, "set_font"), 28, 'b', ink)
	for i, size := range []string{"small", "medium", "large"} {
		r := fontChipRect(i)
		label := i18n.T(lang, "font_"+size)
		px := FontPx(size)
		if size == selected {
			fill(img, r, ink)
			drawCentered(img, r, label, px, 'r', paper)
			continue
		}
		outline(img, r, 2)
		drawCentered(img, r, label, px, 'r', ink)
	}
	drawText(img, 50, 524, i18n.T(lang, "set_font_sample"), FontPx(selected), 'r', ink)
}

// DrawTabletSettings renders the on-device settings list for the web preview.
func DrawTabletSettings(lang, server, font, version string, installReady bool) *image.Gray {
	lang = i18n.Norm(lang)
	font = normFontSize(font)
	if version == "" {
		version = "v0.1.3"
	}
	img := newCanvas()
	back := ArticleBackHit()
	br := image.Rect(back.X, back.Y, back.X+back.W, back.Y+back.H)
	outline(img, br, 2)
	DrawUIIcon(img, "arrow_left", image.Rect(back.X+10, back.Y+12, back.X+50, back.Y+52))
	drawText(img, back.X+56, back.Y+42, i18n.T(lang, "back"), 22, 'b', ink)
	drawText(img, 48, 140, i18n.T(lang, "set_title"), 42, 'b', ink)

	drawText(img, 50, 220, i18n.T(lang, "set_server"), 28, 'b', ink)
	if server != "" {
		drawText(img, 620, 220, server, 22, 'r', muted)
	}
	hline(img, 48, 1356, 248, 1)

	drawText(img, 50, 310, i18n.T(lang, "set_pair"), 28, 'b', ink)
	hline(img, 48, 1356, 338, 1)

	drawFontChips(img, lang, font)

	drawText(img, 50, settingsVersionY, i18n.T(lang, "set_version"), 28, 'b', ink)
	drawText(img, 620, settingsVersionY, version, 22, 'r', muted)
	hline(img, 48, 1356, settingsVersionY+28, 1)

	labels := map[string]string{
		"check":           i18n.T(lang, "set_check"),
		"install":         i18n.T(lang, "set_install"),
		"suspend-install": i18n.T(lang, "set_suspend_install"),
		"suspend-remove":  i18n.T(lang, "set_suspend_remove"),
		"suspend-refresh": i18n.T(lang, "set_suspend_refresh"),
		"book-install":    i18n.T(lang, "set_book_install"),
		"cache":           i18n.T(lang, "set_cache"),
		"save":            i18n.T(lang, "set_save"),
		"exit":            i18n.T(lang, "set_exit"),
	}
	for i, id := range settingsActionRows(installReady) {
		y := settingsAfterFont + i*settingsRowH
		drawText(img, 50, y, labels[id], 28, 'b', ink)
		hline(img, 48, 1356, y+28, 1)
	}
	drawText(img, 48, 1820, i18n.T(lang, "set_hold_hint"), 20, 'r', muted)
	return img
}
