package render

import (
	"fmt"
	"image"
	"strings"
	"time"

	"news-reader/i18n"
	"news-reader/model"
)

// WeatherBackHit is the tappable Back control on the weather page.
func WeatherBackHit() model.HitBox {
	return model.HitBox{ID: "back", X: 36, Y: 16, W: 220, H: 64}
}

// WeatherHits returns tappable regions for the weather page.
func WeatherHits() []model.HitBox {
	return []model.HitBox{WeatherBackHit()}
}

// DrawWeatherPage renders a weather-only e-ink screen.
func DrawWeatherPage(v model.SuspendView) *image.Gray {
	lang := i18n.Norm(v.Language)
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

	back := WeatherBackHit()
	br := image.Rect(back.X, back.Y, back.X+back.W, back.Y+back.H)
	outline(img, br, 2)
	DrawUIIcon(img, "arrow_left", image.Rect(back.X+10, back.Y+12, back.X+50, back.Y+52))
	drawText(img, back.X+56, back.Y+42, i18n.T(lang, "back"), 22, 'b', ink)
	drawCentered(img, image.Rect(280, 16, 1124, 80), i18n.T(lang, "weather_title"), 32, 'b', ink)
	drawText(img, 1140, 42, v.Weather.Label, 20, 'r', muted)
	drawText(img, 1140, 70, i18n.FormatHomeDate(now, lang), 18, 'r', muted)
	hline(img, 36, 1368, 96, 2)

	wx := v.Weather
	DrawWeatherIcon(img, 48, 118, 120, wx.Current.Icon)
	drawText(img, 188, 188, degC(wx.Current.TempC), 64, 'b', ink)
	drawText(img, 188, 228, i18n.T(lang, "feels_like")+" "+degC(wx.Current.FeelsC), 22, 'r', muted)

	metrics := []struct {
		icon, label, value string
	}{
		{"humidity", i18n.T(lang, "humidity"), fmt.Sprintf("%d%%", wx.Current.Humidity)},
		{"wind", i18n.T(lang, "wind"), fmt.Sprintf("%.0f km/h %s", wx.Current.WindKmh, i18n.Compass(lang, wx.Current.WindDir))},
		{"wind_gusts", i18n.T(lang, "gusts"), fmt.Sprintf("%.0f km/h", wx.Current.GustKmh)},
		{"precipitation_chance", i18n.T(lang, "precip"), fmt.Sprintf("%d%%", wx.Current.PrecipChance)},
		{"pressure", i18n.T(lang, "pressure"), fmt.Sprintf("%.0f hPa", wx.Current.PressureHPa)},
		{"uv_index", i18n.T(lang, "uv"), fmt.Sprintf("%.0f", wx.Current.UVIndex)},
		{"sunrise", i18n.T(lang, "sunrise"), wx.Sunrise},
		{"sunset", i18n.T(lang, "sunset"), wx.Sunset},
	}
	if wx.Air.AQI > 0 {
		label := i18n.T(lang, "aqi_"+wx.Air.Label)
		if label == "aqi_"+wx.Air.Label {
			label = fmt.Sprintf("%d", wx.Air.AQI)
		}
		metrics = append(metrics, struct{ icon, label, value string }{"air_quality", i18n.T(lang, "air_quality"), label})
	}
	for i, m := range metrics {
		col := i % 3
		row := i / 3
		x := 520 + col*290
		y := 118 + row*78
		DrawWeatherIcon(img, x, y, 44, m.icon)
		drawText(img, x+52, y+20, m.label, 16, 'r', muted)
		drawText(img, x+52, y+46, m.value, 22, 'b', ink)
	}
	hline(img, 36, 1368, 360, 2)

	parts := []struct {
		label string
		p     model.DayPart
		x     int
	}{
		{i18n.T(lang, "morning"), wx.Morning, 80},
		{i18n.T(lang, "afternoon"), wx.Afternoon, 520},
		{i18n.T(lang, "evening"), wx.Evening, 960},
	}
	for _, p := range parts {
		drawCentered(img, image.Rect(p.x, 372, p.x+360, 404), p.label, 22, 'b', ink)
		DrawWeatherIcon(img, p.x+140, 408, 64, p.p.Icon)
		drawCentered(img, image.Rect(p.x, 478, p.x+360, 512), degC(p.p.TempC), 28, 'b', ink)
		drawCentered(img, image.Rect(p.x, 512, p.x+360, 540), fmt.Sprintf("%d%%", p.p.PrecipChance), 18, 'r', muted)
	}
	hline(img, 36, 1368, 556, 2)

	drawText(img, 48, 592, i18n.T(lang, "hourly"), 22, 'b', ink)
	hours := wx.Hourly
	if len(hours) > 12 {
		hours = hours[:12]
	}
	if len(hours) == 0 {
		drawText(img, 48, 640, "—", 20, 'r', muted)
	}
	slot := 110
	for i, h := range hours {
		x := 48 + i*slot
		drawCentered(img, image.Rect(x, 608, x+slot-8, 636), h.Time, 16, 'r', muted)
		DrawWeatherIcon(img, x+24, 640, 48, h.Icon)
		drawCentered(img, image.Rect(x, 692, x+slot-8, 720), degC(h.TempC), 20, 'b', ink)
		drawCentered(img, image.Rect(x, 720, x+slot-8, 744), fmt.Sprintf("%d%%", h.PrecipChance), 14, 'r', muted)
	}
	hline(img, 36, 1368, 760, 2)

	drawText(img, 48, 796, i18n.T(lang, "week"), 22, 'b', ink)
	week := wx.Daily
	if len(week) > 7 {
		week = week[:7]
	}
	colW := 186
	for i, d := range week {
		x := 48 + i*colW
		label := weekdayLabel(d, lang)
		drawCentered(img, image.Rect(x, 808, x+colW-10, 838), label, 18, 'b', ink)
		DrawWeatherIcon(img, x+58, 842, 56, d.Icon)
		drawCentered(img, image.Rect(x, 904, x+colW-10, 934), hiLo(d), 20, 'b', ink)
		drawCentered(img, image.Rect(x, 934, x+colW-10, 960), fmt.Sprintf("%d%%", d.PrecipChance), 16, 'r', muted)
	}
	hline(img, 36, 1368, 976, 2)

	drawText(img, 48, 1012, i18n.T(lang, "fortnight"), 22, 'b', ink)
	days := wx.Daily
	if len(days) > 14 {
		days = days[:14]
	}
	for i, d := range days {
		col := i / 7
		row := i % 7
		x := 48 + col*670
		y := 1036 + row*100
		DrawWeatherIcon(img, x, y, 52, d.Icon)
		drawText(img, x+64, y+24, weekdayLabel(d, lang), 20, 'b', ink)
		drawText(img, x+64, y+52, d.Date, 16, 'r', muted)
		drawText(img, x+280, y+36, hiLo(d), 22, 'b', ink)
		extra := fmt.Sprintf("%d%%", d.PrecipChance)
		if d.PrecipMm > 0 {
			extra += fmt.Sprintf("  %.1f mm", d.PrecipMm)
		}
		if d.WindKmh > 0 {
			extra += fmt.Sprintf("  %.0f km/h", d.WindKmh)
		}
		drawText(img, x+430, y+36, extra, 18, 'r', muted)
	}

	if wx.Stale || v.Stale {
		drawText(img, 48, 1848, i18n.T(lang, "stale"), 16, 'r', muted)
	}
	return img
}

func weekdayLabel(d model.DailyWX, lang string) string {
	if d.Date != "" {
		if day, err := time.Parse("2006-01-02", d.Date); err == nil {
			return i18n.WeekdayShort(day, lang)
		}
	}
	return d.Weekday
}

func hiLo(d model.DailyWX) string {
	return strings.TrimSuffix(degC(d.HighC), "C") + " / " + strings.TrimSuffix(degC(d.LowC), "C")
}
