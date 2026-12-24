package render

import (
	"fmt"
	"image"
	"math"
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
	drawText(img, 48, 142, i18n.T(lang, "today"), 26, 'b', ink)
	DrawWeatherIcon(img, 42, 160, 148, wx.Current.Icon)
	drawText(img, 202, 240, degC(wx.Current.TempC), 80, 'b', ink)
	drawText(img, 204, 282, i18n.T(lang, "feels_like")+" "+degC(wx.Current.FeelsC), 23, 'r', muted)
	if len(wx.Daily) > 0 {
		drawText(img, 204, 330, hiLo(wx.Daily[0]), 30, 'b', ink)
	}
	vline(img, 488, 120, 338, 2)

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

	days := wx.Daily
	if len(days) > 14 {
		days = days[:14]
	}
	if len(days) > 1 {
		end := min(7, len(days))
		forecastRow(img, days[1:end], lang, 810, 6, false)
		if len(days) > 7 {
			forecastRow(img, days[7:], lang, 1150, 7, true)
		}
		temperatureTrend(img, days, lang)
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

func forecastRow(img *image.Gray, days []model.DailyWX, lang string, y, cols int, compact bool) {
	key, icon, size, step := "next_six", 86, 30, 54
	if compact {
		key, icon, size, step = "second_week", 54, 22, 36
	}
	drawText(img, 48, y, i18n.T(lang, key), 26, 'b', ink)
	width := 1316 / cols
	for i, d := range days {
		cx := 48 + i*width + width/2
		center := func(top, height int, label string, px int, kind byte) {
			drawCentered(img, image.Rect(cx-width/2, top, cx+width/2, top+height), label, px, kind, ink)
		}
		label := weekdayLabel(d, lang)
		if date, err := time.Parse(time.DateOnly, d.Date); err == nil {
			label += date.Format(" 02/01")
		}
		center(y+20, 40, label, size-4, 'b')
		DrawWeatherIcon(img, cx-icon/2, y+66, icon, d.Icon)
		base := y + 74 + icon
		center(base, step, hiLo(d), size, 'b')
		center(base+step, 32, fmt.Sprintf("%d%%   %.0f km/h", d.PrecipChance, d.WindKmh), max(size-10, 17), 'r')
		if !compact {
			center(base+step+36, 30, fmt.Sprintf("%.1f mm", d.PrecipMm), 19, 'r')
		}
	}
	bottom := y + 290
	if compact {
		bottom = y + 218
	}
	hline(img, 36, 1368, bottom, 2)
}

func temperatureTrend(img *image.Gray, days []model.DailyWX, lang string) {
	drawText(img, 48, 1420, i18n.T(lang, "high_trend"), 26, 'b', ink)
	hi, lo := days[0].HighC, days[0].HighC
	history := false
	for _, d := range days {
		hi = math.Max(hi, d.HighC)
		lo = math.Min(lo, d.HighC)
		if d.HistoricalHigh != nil {
			history = true
			hi = math.Max(hi, *d.HistoricalHigh)
			lo = math.Min(lo, *d.HistoricalHigh)
		}
	}
	if history {
		for x := 878; x < 978; x += 18 {
			fill(img, image.Rect(x, 1412, x+11, 1416), muted)
		}
		drawText(img, 996, 1420, i18n.T(lang, "past_high"), 22, 'r', ink)
	}
	hi = math.Ceil(hi) + 1
	lo = math.Floor(lo) - 1
	y := func(t float64) int { return 1480 + int(266*(hi-t)/(hi-lo)) }
	for j := 0; j <= 2; j++ {
		t := lo + float64(j)*(hi-lo)/2
		drawRight(img, 102, y(t)+8, fmt.Sprintf("%g", t), 20, 'r', ink)
		fill(img, image.Rect(118, y(t), 1358, y(t)+1), muted)
	}
	for i, d := range days {
		x := 144 + i*91
		if date, err := time.Parse(time.DateOnly, d.Date); err == nil {
			drawCentered(img, image.Rect(x-44, 1770, x+44, 1812), date.Format("02/01"), 18, 'r', ink)
		}
		if i > 0 {
			prev := days[i-1]
			for k := -2; k <= 2; k++ {
				lineBres(img, x-91, y(prev.HighC)+k, x, y(d.HighC)+k, ink)
			}
			if d.HistoricalHigh != nil && prev.HistoricalHigh != nil {
				start, end := y(*prev.HistoricalHigh), y(*d.HistoricalHigh)
				for j := 0; j < 91; j += 18 {
					for k := -1; k <= 1; k++ {
						lineBres(img, x-91+j, start+(end-start)*j/91+k, x-91+j+10, start+(end-start)*(j+10)/91+k, muted)
					}
				}
			}
		}
		circle(img, x, y(d.HighC), 8, ink, true)
		drawCentered(img, image.Rect(x-44, y(d.HighC)-40, x+44, y(d.HighC)-12), fmt.Sprintf("%.0f", d.HighC), 20, 'b', ink)
	}
}
