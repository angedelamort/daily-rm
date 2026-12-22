package render

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"time"

	"news-reader/i18n"
	"news-reader/model"
)

// SuspendPNG draws the 1404×1872 sleep dashboard.
func SuspendPNG(path string, v model.SuspendView) error {
	img := DrawSuspend(v)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if err := png.Encode(f, img); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// DrawSuspend renders the sleep dashboard into a grayscale image.
func DrawSuspend(v model.SuspendView) *image.Gray {
	img := newCanvas()
	loc, err := time.LoadLocation(v.Timezone)
	if err != nil {
		loc = time.Local
	}
	now := v.Now
	if now.IsZero() {
		now = time.Now()
	}
	now = now.In(loc)
	lang := i18n.Norm(v.Language)

	drawText(img, 56, 110, i18n.WeekdayLong(now, lang), 72, 'b', ink)
	drawText(img, 56, 168, i18n.FormatLongDate(now, lang), 36, 'r', muted)
	drawMountains(img, image.Rect(620, 28, 1360, 190))
	hline(img, 48, 1356, 210, 2)

	// Now
	DrawWeatherIcon(img, 56, 240, 120, v.Weather.Current.Icon)
	drawText(img, 200, 320, degC(v.Weather.Current.TempC), 72, 'b', ink)
	drawText(img, 200, 368, i18n.T(lang, "feels_like")+" "+degC(v.Weather.Current.FeelsC), 26, 'r', muted)
	drawText(img, 70, 430, fmt.Sprintf("%.0f km/h %s", v.Weather.Current.WindKmh, i18n.Compass(lang, v.Weather.Current.WindDir)), 24, 'r', ink)
	drawText(img, 70, 468, fmt.Sprintf("%d%%", v.Weather.Current.Humidity), 24, 'r', ink)
	drawText(img, 70, 506, v.Weather.Sunrise+"   "+v.Weather.Sunset, 24, 'r', ink)

	vline(img, 520, 240, 530, 2)
	parts := []struct {
		label string
		p     model.DayPart
		x     int
	}{
		{i18n.T(lang, "morning"), v.Weather.Morning, 560},
		{i18n.T(lang, "afternoon"), v.Weather.Afternoon, 840},
		{i18n.T(lang, "evening"), v.Weather.Evening, 1120},
	}
	for _, p := range parts {
		drawCentered(img, image.Rect(p.x, 240, p.x+240, 280), p.label, 26, 'b', ink)
		DrawWeatherIcon(img, p.x+70, 290, 90, p.p.Icon)
		drawCentered(img, image.Rect(p.x, 390, p.x+240, 430), degC(p.p.TempC), 32, 'b', ink)
		drawCentered(img, image.Rect(p.x, 440, p.x+240, 480), fmt.Sprintf("%d%%", p.p.PrecipChance), 24, 'r', muted)
	}
	hline(img, 48, 1356, 550, 2)

	// 5-day, skipping today when the outlook already starts there.
	colW := 260
	days := v.Weather.Daily
	if len(days) > 1 {
		today := now.Format("2006-01-02")
		if days[0].Date == today {
			days = days[1:]
		}
	}
	if len(days) > 5 {
		days = days[:5]
	}
	for i, d := range days {
		x := 50 + i*colW
		if i > 0 {
			vline(img, x-10, 570, 780, 1)
		}
		label := d.Weekday
		if d.Date != "" {
			if day, err := time.Parse("2006-01-02", d.Date); err == nil {
				label = i18n.WeekdayShort(day, lang)
			}
		}
		drawCentered(img, image.Rect(x, 565, x+colW-20, 605), label, 26, 'b', ink)
		DrawWeatherIcon(img, x+80, 610, 80, d.Icon)
		drawCentered(img, image.Rect(x, 700, x+colW-20, 740), strings.TrimSuffix(degC(d.HighC), "C")+" / "+strings.TrimSuffix(degC(d.LowC), "C"), 26, 'b', ink)
		drawCentered(img, image.Rect(x, 742, x+colW-20, 776), fmt.Sprintf("%d%%", d.PrecipChance), 22, 'r', muted)
	}
	hline(img, 48, 1356, 800, 2)

	// Agenda
	drawAgendaCol(img, 56, 830, 640, i18n.T(lang, "today"), v.Agenda.Today, loc, lang)
	vline(img, 702, 830, 1280, 2)
	drawAgendaCol(img, 740, 830, 640, i18n.T(lang, "tomorrow"), v.Agenda.Tomorrow, loc, lang)
	hline(img, 48, 1356, 1300, 2)

	if v.ShowQuote || v.Quote != "" {
		quote := v.Quote
		if quote == "" {
			quote = i18n.T(lang, "default_quote")
		}
		hline(img, 80, 280, 1400, 2)
		hline(img, 1124, 1324, 1400, 2)
		q := "“ " + quote + " ”"
		lines := wrap(q, 28, 'i', 1100, 3)
		for i, ln := range lines {
			f := face(28, 'i')
			x := (model.EinkWidth - textWidth(f, ln)) / 2
			drawText(img, x, 1420+i*40, ln, 28, 'i', ink)
		}
	}
	hline(img, 48, 1356, 1560, 2)

	battLabel := "—%"
	batt := 0
	if v.Battery != nil {
		batt = *v.Battery
		battLabel = fmt.Sprintf("%d%%", batt)
	}
	drawBattery(img, 70, 1620, batt)
	drawText(img, 130, 1638, battLabel, 26, 'b', ink)
	vline(img, 360, 1600, 1680, 2)
	updated := v.UpdatedAt
	if updated.IsZero() {
		updated = time.Now()
	}
	stamp := i18n.T(lang, "last_updated_colon") + " " + updated.In(loc).Format("15:04")
	if v.Stale || v.Weather.Stale {
		stamp += "  · " + i18n.T(lang, "stale")
	}
	f := face(24, 'r')
	drawText(img, (model.EinkWidth-textWidth(f, stamp))/2, 1638, stamp, 24, 'r', ink)
	vline(img, 1040, 1600, 1680, 2)
	drawWifi(img, 1240, 1608, v.Wifi != "down")
	_ = color.Gray{}
	return img
}

func drawAgendaCol(img *image.Gray, x, y, w int, title string, events []model.Event, loc *time.Location, lang string) {
	DrawUIIcon(img, "calendar", image.Rect(x, y+4, x+36, y+40))
	drawText(img, x+44, y+36, title, 32, 'b', ink)
	if len(events) == 0 {
		drawText(img, x, y+100, i18n.T(lang, "no_events"), 24, 'r', muted)
		return
	}
	limit := 3
	extra := 0
	if len(events) > limit {
		extra = len(events) - limit
		events = events[:limit]
	}
	for i, e := range events {
		yy := y + 90 + i*70
		stamp := e.Start.In(loc).Format("15:04")
		if e.AllDay {
			stamp = i18n.T(lang, "all_day")
		}
		drawText(img, x, yy, stamp, 24, 'b', ink)
		fill(img, image.Rect(x+110, yy-22, x+116, yy+8), ink)
		drawText(img, x+132, yy, clipRunes(e.Title, 28), 24, 'r', ink)
		hline(img, x, x+w-40, yy+22, 1)
	}
	if extra > 0 {
		drawText(img, x, y+90+limit*70, fmt.Sprintf(i18n.T(lang, "more_events"), extra), 22, 'r', muted)
	}
}

func clipRunes(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}
