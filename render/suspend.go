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

const (
	suspendLeft  = 56
	suspendRight = 1348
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

	drawText(img, suspendLeft, 76, strings.ToUpper(i18n.T(lang, "app_name")), 23, 'b', muted)
	drawText(img, suspendLeft, 155, strings.ToUpper(i18n.WeekdayLong(now, lang)), 69, 'b', ink)
	drawText(img, suspendLeft, 204, i18n.FormatLongDate(now, lang), 36, 'r', ink)
	drawMountains(img, image.Rect(640, 44, suspendRight, 222))
	hline(img, suspendLeft, suspendRight, 230, 4)

	drawSuspendWeather(img, v.Weather, now, lang)

	// Reserve the footer panels before laying out the variable reading section.
	bottom := 1776
	if v.ShowQuote || v.Quote != "" {
		bottom -= 146
		quote := v.Quote
		if quote == "" {
			quote = i18n.T(lang, "default_quote")
		}
		drawSuspendQuote(img, bottom, quote)
		bottom -= 20
	}
	if v.Sports.Visible {
		bottom -= 128
		drawSuspendSports(img, bottom, v.Sports, lang)
		bottom -= 24
	}

	y := 802
	if v.ShowAgenda {
		drawSuspendAgenda(img, y, v.Agenda, loc, lang)
		y += 224
	}
	lastReadHeight := 236
	headlineLimit := 4
	if v.ShowAgenda {
		lastReadHeight = 194
		headlineLimit = 2
	}
	drawSuspendLastRead(img, image.Rect(suspendLeft, y, suspendRight, y+lastReadHeight), v.LastRead, lang)
	y += lastReadHeight + 26
	drawSuspendHeadlines(img, y, bottom, v.Headlines, headlineLimit, lang)

	hline(img, suspendLeft, suspendRight, 1800, 2)
	updated := v.UpdatedAt
	if updated.IsZero() {
		updated = time.Now()
	}
	stamp := i18n.T(lang, "last_updated_colon") + " " + updated.In(loc).Format("15:04")
	if v.Stale || v.Weather.Stale {
		stamp += "  ·  " + i18n.T(lang, "stale")
	}
	drawCentered(img, image.Rect(suspendLeft, 1810, suspendRight, 1860), stamp, 23, 'r', muted)
	return img
}

func drawSuspendWeather(img *image.Gray, wx model.Weather, now time.Time, lang string) {
	// Current conditions get the strongest visual emphasis.
	current := image.Rect(suspendLeft, 252, 552, 548)
	fill(img, current, wash)
	label := wx.Label
	if label == "" {
		label = i18n.T(lang, "weather_title")
	}
	drawWrapped(img, 80, 286, 444, 1, 23, 28, 'b', ink, strings.ToUpper(label))
	DrawWeatherIcon(img, 72, 296, 158, wx.Current.Icon)
	drawText(img, 232, 399, degC(wx.Current.TempC), 88, 'b', ink)
	drawWrapped(img, 232, 435, 304, 1, 24, 28, 'r', muted, i18n.T(lang, "feels_like")+" "+degC(wx.Current.FeelsC))

	metrics := []struct{ icon, value string }{
		{"wind", fmt.Sprintf("%.0f km/h %s", wx.Current.WindKmh, i18n.Compass(lang, wx.Current.WindDir))},
		{"humidity", fmt.Sprintf("%d%%", wx.Current.Humidity)},
		{"sunrise", wx.Sunrise},
		{"sunset", wx.Sunset},
	}
	for i, m := range metrics {
		x := 80 + (i%2)*242
		y := 451 + (i/2)*44
		DrawWeatherIcon(img, x, y, 36, m.icon)
		drawWrapped(img, x+43, y+28, 194, 1, 24, 28, 'r', ink, m.value)
	}

	forecastX := 582
	drawText(img, forecastX, 286, strings.ToUpper(i18n.T(lang, "today")), 23, 'b', muted)
	parts := []struct {
		label string
		part  model.DayPart
	}{
		{i18n.T(lang, "morning"), wx.Morning},
		{i18n.T(lang, "afternoon"), wx.Afternoon},
		{i18n.T(lang, "evening"), wx.Evening},
	}
	for i, p := range parts {
		x := forecastX + i*(suspendRight-forecastX)/len(parts)
		right := forecastX + (i+1)*(suspendRight-forecastX)/len(parts)
		cx := (x + right) / 2
		if i > 0 {
			fill(img, image.Rect(x, 312, x+1, 532), color.Gray{Y: 182})
		}
		drawCentered(img, image.Rect(x, 310, right, 345), p.label, 27, 'b', ink)
		DrawWeatherIcon(img, cx-63, 345, 126, p.part.Icon)
		drawCentered(img, image.Rect(x, 470, right, 513), degC(p.part.TempC), 40, 'b', ink)
		drawSuspendPrecip(img, cx, 519, p.part.PrecipChance, 22)
	}

	// Skip today if the daily forecast includes it.
	days := wx.Daily
	if len(days) > 1 && days[0].Date == now.Format("2006-01-02") {
		days = days[1:]
	}
	if len(days) > 5 {
		days = days[:5]
	}
	fill(img, image.Rect(suspendLeft, 571, suspendRight, 573), ink)
	drawText(img, suspendLeft, 606, strings.ToUpper(i18n.T(lang, "week")), 23, 'b', muted)
	for i, d := range days {
		x := suspendLeft + i*(suspendRight-suspendLeft)/len(days)
		right := suspendLeft + (i+1)*(suspendRight-suspendLeft)/len(days)
		cx := (x + right) / 2
		if i > 0 {
			fill(img, image.Rect(x, 618, x+1, 760), color.Gray{Y: 182})
		}
		drawCentered(img, image.Rect(x, 614, right, 646), weekdayLabel(d, lang), 26, 'b', ink)
		DrawWeatherIcon(img, cx-43, 646, 86, d.Icon)
		high := strings.TrimSuffix(degC(d.HighC), "C")
		low := "  /  " + strings.TrimSuffix(degC(d.LowC), "C")
		start := cx - (textWidth(face(28, 'b'), high)+textWidth(face(26, 'r'), low))/2
		drawText(img, start, 750, high, 28, 'b', ink)
		drawText(img, start+textWidth(face(28, 'b'), high), 750, low, 26, 'r', muted)
		drawSuspendPrecip(img, cx, 756, d.PrecipChance, 21)
	}
	if len(days) == 0 {
		drawCentered(img, image.Rect(suspendLeft, 630, suspendRight, 750), "—", 32, 'r', muted)
	}
	hline(img, suspendLeft, suspendRight, 788, 2)
}

func drawSuspendPrecip(img *image.Gray, cx, y, chance, size int) {
	label := fmt.Sprintf("%d%%", chance)
	x := cx - (size+6+textWidth(face(size, 'r'), label))/2
	DrawWeatherIcon(img, x, y, size+2, "raindrop")
	drawText(img, x+size+6, y+size, label, size, 'r', muted)
}

func drawSuspendLastRead(img *image.Gray, r image.Rectangle, story *model.SuspendStory, lang string) {
	fill(img, r, wash)
	fill(img, image.Rect(r.Min.X, r.Min.Y, r.Min.X+6, r.Max.Y), ink)
	x, y := r.Min.X+26, r.Min.Y+20
	DrawUIIcon(img, "book_open", image.Rect(x, y, x+38, y+38))
	drawText(img, x+48, y+31, i18n.T(lang, "last_read"), 29, 'b', ink)
	if story == nil || story.Title == "" {
		drawText(img, x, y+102, i18n.T(lang, "no_last_read"), 28, 'r', muted)
		return
	}
	textRight := r.Max.X - 26
	if photo := loadImage(story.ImagePath); photo != nil {
		photoRect := image.Rect(r.Max.X-376, r.Min.Y+18, r.Max.X-18, r.Max.Y-18)
		drawCover(img, photo, photoRect)
		textRight = photoRect.Min.X - 24
	}
	if story.Category != "" {
		drawWrapped(img, x, y+78, textRight-x, 1, 21, 25, 'b', muted, strings.ToUpper(story.Category))
	}
	size, leading := 36, 42
	if r.Dy() < 220 {
		size, leading = 32, 36
	}
	baseline := y + 113
	maxLines := 1 + (r.Max.Y-14-baseline)/leading
	drawWrapped(img, x, baseline, textRight-x, maxLines, size, leading, 'b', ink, story.Title)
}

func drawSuspendHeadlines(img *image.Gray, y, bottom int, stories []model.SuspendStory, limit int, lang string) {
	DrawUIIcon(img, "bookmark", image.Rect(suspendLeft, y+1, suspendLeft+38, y+39))
	drawText(img, suspendLeft+48, y+33, i18n.T(lang, "to_read"), 34, 'b', ink)
	hline(img, suspendLeft, suspendRight, y+50, 2)
	y += 58
	if len(stories) == 0 {
		drawText(img, suspendLeft, y+52, i18n.T(lang, "no_headlines"), 27, 'r', muted)
		return
	}
	if len(stories) > limit {
		stories = stories[:limit]
	}
	rows := (len(stories) + 1) / 2
	rowH := (bottom - y) / rows
	if rowH > 188 {
		rowH = 188
	}
	index := 0
	for row := 0; row < rows; row++ {
		cols := 2
		if row == 0 && len(stories)%2 == 1 {
			cols = 1
		}
		for col := 0; col < cols; col++ {
			x, right := suspendLeft, suspendRight
			if cols == 2 {
				if col == 0 {
					right = 680
				} else {
					x = 724
					fill(img, image.Rect(701, y+12, 702, y+rowH-12), color.Gray{Y: 182})
				}
			}
			drawSuspendHeadline(img, image.Rect(x, y, right, y+rowH), stories[index], cols == 1)
			index++
		}
		y += rowH
		if row < rows-1 {
			fill(img, image.Rect(suspendLeft, y, suspendRight, y+1), color.Gray{Y: 182})
		}
	}
}

func drawSuspendHeadline(img *image.Gray, r image.Rectangle, story model.SuspendStory, wide bool) {
	x, y, right := r.Min.X, r.Min.Y, r.Max.X
	size, leading, kind := 30, 34, byte('r')
	if wide {
		size, leading, kind = 34, 39, 'b'
		if photo := loadImage(story.ImagePath); photo != nil {
			photoRect := image.Rect(right-304, y+12, right, r.Max.Y-12)
			drawCover(img, photo, photoRect)
			right = photoRect.Min.X - 24
		}
	}
	baseline := y + 40
	if story.Category != "" {
		drawWrapped(img, x, y+29, right-x, 1, 21, 25, 'b', muted, strings.ToUpper(story.Category))
		baseline = y + 64
	}
	maxLines := 1 + (r.Max.Y-14-baseline)/leading
	drawWrapped(img, x, baseline, right-x, maxLines, size, leading, kind, ink, story.Title)
}

func drawSuspendSports(img *image.Gray, y int, chip model.SportsChip, lang string) {
	fill(img, image.Rect(suspendLeft, y, suspendRight, y+128), wash)
	DrawUIIcon(img, "sports", image.Rect(78, y+36, 134, y+92))
	drawText(img, 146, y+57, i18n.T(lang, "cat_sports"), 29, 'b', ink)
	if chip.League != "" {
		drawText(img, 146, y+90, strings.ToUpper(chip.League), 22, 'r', muted)
	}
	fill(img, image.Rect(312, y+20, 313, y+108), color.Gray{Y: 182})
	fill(img, image.Rect(990, y+20, 991, y+108), color.Gray{Y: 182})

	if chip.AwayAbbr != "" || chip.Away != "" {
		drawSuspendTeam(img, image.Rect(330, y+12, 535, y+116), chip.HomeAbbr, chip.Home)
		versus := chip.Score
		if versus == "" {
			versus = "vs"
		}
		drawCentered(img, image.Rect(535, y+12, 765, y+116), versus, 36, 'b', ink)
		drawSuspendTeam(img, image.Rect(765, y+12, 976, y+116), chip.AwayAbbr, chip.Away)
	} else {
		drawSuspendTeam(img, image.Rect(330, y+12, 976, y+116), chip.HomeAbbr, chip.Home)
	}
	lines := wrap(chip.When, 28, 'b', 318, 2)
	for i, ln := range lines {
		drawCentered(img, image.Rect(1006, y+46-17*(len(lines)-1)+34*i, 1332, y+80-17*(len(lines)-1)+34*i), ln, 28, 'b', ink)
	}
}

func drawSuspendTeam(img *image.Gray, r image.Rectangle, abbr, name string) {
	label := abbr
	if label == "" || r.Dx() > 400 && name != "" {
		label = name
	}
	logo := loadAsset("assets/teams/" + abbr + ".png")
	logoW := 0
	if logo != nil {
		logoW = 78
	}
	lines := wrap(label, 32, 'b', r.Dx()-logoW-12, 2)
	if len(lines) == 0 {
		return
	}
	width := 0
	for _, ln := range lines {
		if w := textWidth(face(32, 'b'), ln); w > width {
			width = w
		}
	}
	x := r.Min.X + (r.Dx()-logoW-width)/2
	if logo != nil {
		DrawAsset(img, logo, image.Rect(x, r.Min.Y+14, x+70, r.Max.Y-14))
	}
	for i, ln := range lines {
		drawText(img, x+logoW, r.Min.Y+(r.Dy()+32)/2-4-18*(len(lines)-1)+i*36, ln, 32, 'b', ink)
	}
}

func drawSuspendAgenda(img *image.Gray, y int, agenda model.Agenda, loc *time.Location, lang string) {
	cols := []struct {
		x, right int
		label    string
		events   []model.Event
	}{
		{suspendLeft, 680, i18n.T(lang, "today"), agenda.Today},
		{724, suspendRight, i18n.T(lang, "tomorrow"), agenda.Tomorrow},
	}
	fill(img, image.Rect(701, y+8, 702, y+210), color.Gray{Y: 182})
	for _, c := range cols {
		DrawUIIcon(img, "calendar", image.Rect(c.x, y+6, c.x+38, y+44))
		drawText(img, c.x+48, y+36, c.label, 29, 'b', ink)
		if len(c.events) == 0 {
			drawText(img, c.x, y+100, i18n.T(lang, "no_events"), 25, 'r', muted)
			continue
		}
		for i, e := range c.events {
			if i >= 2 {
				break
			}
			baseline := y + 100 + i*55
			stamp := e.Start.In(loc).Format("15:04")
			if e.AllDay {
				stamp = i18n.T(lang, "all_day")
			}
			drawText(img, c.x, baseline, stamp, 24, 'b', ink)
			x := c.x + textWidth(face(24, 'b'), stamp) + 20
			fill(img, image.Rect(x, baseline-22, x+3, baseline+5), ink)
			drawWrapped(img, x+16, baseline, c.right-x-16, 1, 25, 30, 'r', ink, e.Title)
		}
		if len(c.events) > 2 {
			drawText(img, c.x, y+202, fmt.Sprintf(i18n.T(lang, "more_events"), len(c.events)-2), 22, 'r', muted)
		}
	}
}

func drawSuspendQuote(img *image.Gray, y int, quote string) {
	hline(img, suspendLeft, suspendRight, y, 2)
	drawText(img, 76, y+104, "“", 92, 'b', muted)
	lines := wrap(quote, 32, 'i', 1130, 3)
	for i, ln := range lines {
		drawCentered(img, image.Rect(174, y+58-20*(len(lines)-1)+40*i, suspendRight-24, y+98-20*(len(lines)-1)+40*i), ln, 32, 'i', ink)
	}
}
