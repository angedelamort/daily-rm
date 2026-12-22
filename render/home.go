package render

import (
	"fmt"
	"image"
	"image/color"
	"strings"
	"time"

	"news-reader/i18n"
	"news-reader/model"
)

var defaultButtons = []model.HomeButton{
	{ID: "top", Label: "Top Stories"},
	{ID: "technology", Label: "Technology"},
	{ID: "science", Label: "Science"},
	{ID: "gaming", Label: "Gaming"},
	{ID: "sports", Label: "Sports"},
	{ID: "world", Label: "World"},
	{ID: "business", Label: "Business"},
	{ID: "more", Label: "More"},
}

const (
	homePagerY     = 1568
	homeGridBottom = 1528
	homeGridLater  = 9
)

// HomeShowsStrips reports whether weather/sports belong on this homepage.
// They appear only on the Top Stories front page.
func HomeShowsStrips(page model.HomePage) bool {
	cat := page.Category
	if cat == "" {
		cat = "top"
	}
	return cat == "top" && page.Page <= 0
}

func homeContentTop(page model.HomePage) int {
	if HomeShowsStrips(page) {
		return 372
	}
	if page.Category != "" && page.Category != "top" {
		return 210
	}
	return 156
}

func homeIsHeroPage(page model.HomePage) bool {
	return page.Page <= 0
}

func homeButtons(page model.HomePage) []model.HomeButton {
	if len(page.HomeButtons) > 0 {
		return page.HomeButtons
	}
	return defaultButtons
}

func homeButtonSlot(buttons []model.HomeButton, i int) int {
	if buttons[i].ID == "more" {
		return 7
	}
	slot := 0
	for j := 0; j < i; j++ {
		if buttons[j].ID != "more" {
			slot++
		}
	}
	return slot
}

// LayoutHome assigns card rectangles for the current strips/title layout.
func LayoutHome(page *model.HomePage) {
	page.ShowStrips = HomeShowsStrips(*page)
	top := homeContentTop(*page)
	if homeIsHeroPage(*page) {
		if page.Hero != nil {
			page.Hero.Hit = model.HitBox{ID: fmt.Sprintf("article:%d", page.Hero.ArticleID), X: 48, Y: top, W: 1308, H: 460}
		}
		cardY := top + 500
		if page.ShowStrips {
			cardY = 872
		}
		for i := range page.Cards {
			x := 48 + i*444
			page.Cards[i].Hit = model.HitBox{ID: fmt.Sprintf("article:%d", page.Cards[i].ArticleID), X: x, Y: cardY, W: 420, H: 620}
		}
		return
	}
	rows := 3
	rowH := (homeGridBottom - top) / rows
	cardH := rowH - 18
	for i := range page.Cards {
		col := i % 3
		row := i / 3
		x := 48 + col*444
		y := top + row*rowH
		page.Cards[i].Hit = model.HitBox{ID: fmt.Sprintf("article:%d", page.Cards[i].ArticleID), X: x, Y: y, W: 420, H: cardH}
	}
}

// HomeHitLayout returns tappable regions for a homepage model.
func HomeHitLayout(page model.HomePage) []model.HitBox {
	var hits []model.HitBox
	hits = append(hits, model.HitBox{ID: "settings", X: 1108, Y: 20, W: 70, H: 70})
	if HomeShowsStrips(page) {
		hits = append(hits, model.HitBox{ID: "weather", X: 36, Y: 150, W: 900, H: 200})
		if page.Sports.Visible {
			hits = append(hits, model.HitBox{ID: "sports", X: 950, Y: 150, W: 418, H: 200})
		}
	}
	if page.Hero != nil {
		hits = append(hits, page.Hero.Hit)
	}
	for _, c := range page.Cards {
		hits = append(hits, c.Hit)
	}
	hits = append(hits, model.HitBox{ID: "prev", X: 36, Y: 1536, W: 220, H: 88})
	hits = append(hits, model.HitBox{ID: "next", X: 1148, Y: 1536, W: 220, H: 88})
	buttons := homeButtons(page)
	for i := range buttons {
		slot := homeButtonSlot(buttons, i)
		col := slot % 4
		row := slot / 4
		hits = append(hits, model.HitBox{
			ID: "cat:" + buttons[i].ID,
			X:  36 + col*342,
			Y:  1640 + row*110,
			W:  326,
			H:  96,
		})
	}
	return hits
}

// DrawHome renders the Daily Reader homepage.
func DrawHome(page model.HomePage, images map[int64]image.Image) *image.Gray {
	lang := i18n.Norm(page.Language)
	img := newCanvas()
	drawText(img, 48, 78, i18n.T(lang, "app_name"), 48, 'b', ink)
	drawText(img, 48, 112, i18n.T(lang, "tagline"), 18, 'r', muted)
	drawCentered(img, image.Rect(360, 18, 1044, 62), page.Date, 28, 'b', ink)
	batt := 0
	battLabel := "—%"
	if page.Battery != nil {
		batt = *page.Battery
		battLabel = fmt.Sprintf("%d%%", batt)
	}
	DrawUIIcon(img, "settings", image.Rect(1092, 28, 1144, 80))
	DrawUIIcon(img, batteryIcon(batt), image.Rect(1156, 32, 1204, 76))
	drawText(img, 1212, 64, battLabel, 22, 'b', ink)
	if page.Updated != "" {
		drawCentered(img, image.Rect(360, 64, 1044, 108), "~ "+i18n.T(lang, "last_updated")+" "+page.Updated+" ~", 18, 'r', muted)
	}
	hline(img, 36, 1368, 128, 2)

	if HomeShowsStrips(page) {
		drawHomeStrips(img, page, lang)
	} else if page.SectionTitle != "" {
		drawText(img, 48, 178, page.SectionTitle, 36, 'b', ink)
		hline(img, 36, 1368, 198, 2)
	}

	compact := !homeIsHeroPage(page)
	if homeIsHeroPage(page) && page.Hero != nil {
		hero := page.Hero
		hit := hero.Hit
		if hit.W == 0 {
			top := homeContentTop(page)
			hit = model.HitBox{X: 48, Y: top, W: 1308, H: 460}
		}
		hr := image.Rect(hit.X, hit.Y, hit.X+652, hit.Y+hit.H-12)
		drawCover(img, images[hero.ArticleID], hr)
		tx := 730
		drawText(img, tx, hit.Y+38, strings.ToUpper(hero.Category), 18, 'b', muted)
		drawWrapped(img, tx, hit.Y+98, 620, 3, 36, 44, 'b', ink, hero.Title)
		drawWrapped(img, tx, hit.Y+248, 620, 3, 22, 30, 'r', muted, hero.Synopsis)
		drawText(img, tx, hit.Y+388, fmt.Sprintf(i18n.T(lang, "min_read"), hero.ReadMinutes), 18, 'r', muted)
		if hero.Unread {
			fill(img, image.Rect(712, hit.Y+20, 722, hit.Y+30), ink)
		}
		hline(img, 36, 1368, hit.Y+hit.H+16, 2)
		for _, c := range page.Cards {
			r := image.Rect(c.Hit.X, c.Hit.Y, c.Hit.X+c.Hit.W, c.Hit.Y+c.Hit.H)
			drawCard(img, c, images[c.ArticleID], r, lang, false)
		}
	} else {
		for _, c := range page.Cards {
			r := image.Rect(c.Hit.X, c.Hit.Y, c.Hit.X+c.Hit.W, c.Hit.Y+c.Hit.H)
			if r.Dx() == 0 {
				continue
			}
			drawCard(img, c, images[c.ArticleID], r, lang, compact)
		}
	}

	drawPagerDots(img, page.Page, page.Pages, homePagerY)

	buttons := homeButtons(page)
	for i, b := range buttons {
		slot := homeButtonSlot(buttons, i)
		col := slot % 4
		row := slot / 4
		r := image.Rect(36+col*342, 1640+row*110, 36+col*342+326, 1640+row*110+96)
		outline(img, r, 2)
		icon := b.ID
		if uiAsset(icon) == nil {
			icon = "rss"
		}
		DrawUIIcon(img, icon, image.Rect(r.Min.X+16, r.Min.Y+18, r.Min.X+72, r.Min.Y+74))
		label := b.Label
		if label == "" {
			label = i18n.Category(lang, b.ID)
		}
		drawText(img, r.Min.X+84, r.Min.Y+58, label, 22, 'b', ink)
	}
	_ = time.Now
	return img
}

func drawHomeStrips(img *image.Gray, page model.HomePage, lang string) {
	DrawWeatherIcon(img, 48, 150, 80, page.Weather.Current.Icon)
	drawText(img, 140, 200, degC(page.Weather.Current.TempC), 42, 'b', ink)
	drawText(img, 140, 232, i18n.T(lang, "feels_like")+" "+degC(page.Weather.Current.FeelsC), 18, 'r', muted)
	parts := []struct {
		label string
		p     model.DayPart
		x     int
	}{
		{i18n.T(lang, "morning"), page.Weather.Morning, 340},
		{i18n.T(lang, "afternoon"), page.Weather.Afternoon, 530},
		{i18n.T(lang, "evening"), page.Weather.Evening, 720},
	}
	for _, p := range parts {
		drawCentered(img, image.Rect(p.x, 148, p.x+170, 176), p.label, 18, 'b', ink)
		DrawWeatherIcon(img, p.x+50, 180, 56, p.p.Icon)
		drawCentered(img, image.Rect(p.x, 250, p.x+170, 278), degC(p.p.TempC), 22, 'b', ink)
		drawCentered(img, image.Rect(p.x, 280, p.x+170, 308), fmt.Sprintf("%d%%", p.p.PrecipChance), 16, 'r', muted)
	}
	vline(img, 920, 148, 330, 2)
	if page.Sports.Visible {
		matchup := page.Sports.HomeAbbr
		if page.Sports.AwayAbbr != "" {
			matchup += "   vs   " + page.Sports.AwayAbbr
		}
		drawCentered(img, image.Rect(940, 160, 1360, 200), matchup, 26, 'b', ink)
		when := page.Sports.When
		if page.Sports.Score != "" {
			when = page.Sports.Score + "  " + page.Sports.When
		}
		drawCentered(img, image.Rect(940, 230, 1360, 280), when, 28, 'b', ink)
	} else {
		drawCentered(img, image.Rect(940, 200, 1360, 260), page.Weather.Label, 22, 'r', muted)
	}
	hline(img, 36, 1368, 348, 2)
}

func drawCard(img *image.Gray, c model.Card, src image.Image, r image.Rectangle, lang string, compact bool) {
	photoPct := 42
	titleLines, titleSize, titleLead := 3, 24, 30
	synLines, synSize, synLead := 2, 18, 24
	if compact {
		photoPct = 40
		titleLines, titleSize, titleLead = 2, 22, 26
		synLines, synSize, synLead = 2, 16, 21
	}
	photoH := r.Dy() * photoPct / 100
	pr := image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+photoH)
	drawCover(img, src, pr)
	y := pr.Max.Y + 28
	drawText(img, r.Min.X, y, strings.ToUpper(c.Category), 16, 'b', muted)
	y += 34
	n := drawWrapped(img, r.Min.X, y, r.Dx(), titleLines, titleSize, titleLead, 'b', ink, c.Title)
	if n < 1 {
		n = 1
	}
	y += n*titleLead + 8
	n = drawWrapped(img, r.Min.X, y, r.Dx(), synLines, synSize, synLead, 'r', muted, c.Synopsis)
	if n < 1 {
		n = 0
	}
	y += n*synLead + 12
	if y > r.Max.Y-8 {
		y = r.Max.Y - 8
	}
	drawText(img, r.Min.X, y, fmt.Sprintf(i18n.T(lang, "min_read"), c.ReadMinutes), 16, 'r', muted)
	if c.Unread {
		fill(img, image.Rect(r.Max.X-14, r.Min.Y+8, r.Max.X-4, r.Min.Y+18), ink)
	}
}

func drawPagerDots(img *image.Gray, page, pages, cy int) {
	if pages < 1 {
		pages = 1
	}
	if pages > 10 {
		pages = 10
	}
	if page < 0 {
		page = 0
	}
	if page >= pages {
		page = pages - 1
	}
	dotW := pages * 32
	dx := (model.EinkWidth - dotW) / 2
	for i := 0; i < pages; i++ {
		cx := dx + i*32 + 12
		if i == page {
			circle(img, cx, cy, 9, color.Gray{Y: 0}, true)
		} else {
			circle(img, cx, cy, 9, color.Gray{Y: 0}, false)
		}
	}
}

// HomeGridLater is the number of cards on pages after the hero page.
func HomeGridLater() int { return homeGridLater }
