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
	homePagerY      = 1568
	homeGridBottom  = 1528
	homeGridLater   = 9
	homeActionSize  = 52
	homeActionLeft  = 36
	homeActionRight = 36 + 3*342 + 326
	homeActionHitY  = 1536
	homeActionHitH  = 88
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
		heroH := 460
		if page.Hero != nil && !page.Hero.HasImage {
			heroH = 280
		}
		if page.Hero != nil {
			page.Hero.Hit = model.HitBox{ID: fmt.Sprintf("article:%d", page.Hero.ArticleID), X: 48, Y: top, W: 1308, H: heroH}
		}
		cardY := top + heroH + 40
		cardH := 1520 - cardY
		for i := range page.Cards {
			x := 48 + i*444
			page.Cards[i].Hit = model.HitBox{ID: fmt.Sprintf("article:%d", page.Cards[i].ArticleID), X: x, Y: cardY, W: 420, H: cardH}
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
	hits = append(hits, homeActionHit("first", 0))
	hits = append(hits, homeActionHit("reload", 1))
	hits = append(hits, homeActionHit("settings", 2), homeActionHit("exit", 3))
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
	drawText(img, 48, 78, i18n.T(lang, "app_name"), 54, 'b', ink)
	drawText(img, 48, 114, i18n.T(lang, "tagline"), 24, 'b', soft)
	batt := 0
	battLabel := "—%"
	if page.Battery != nil {
		batt = *page.Battery
		battLabel = fmt.Sprintf("%d%%", batt)
	}
	drawRight(img, 1076, 56, page.Date, 30, 'b', ink)
	DrawUIIcon(img, batteryIcon(batt), image.Rect(1156, 32, 1204, 76))
	drawText(img, 1212, 66, battLabel, 26, 'b', ink)
	if page.Updated != "" {
		drawRight(img, 1076, 108, i18n.T(lang, "feeds_checked")+" "+page.Updated, 24, 'r', soft)
	}
	hline(img, 36, 1368, 132, 2)

	if HomeShowsStrips(page) {
		drawHomeStrips(img, page, lang)
	} else if page.SectionTitle != "" {
		drawText(img, 48, 182, page.SectionTitle, 42, 'b', ink)
		hline(img, 36, 1368, 198, 2)
	}

	compact := !homeIsHeroPage(page)
	if homeIsHeroPage(page) && page.Hero != nil {
		hero := page.Hero
		hit := hero.Hit
		if hit.W == 0 {
			top := homeContentTop(page)
			h := 460
			if images[hero.ArticleID] == nil && !hero.HasImage {
				h = 280
			}
			hit = model.HitBox{X: 48, Y: top, W: 1308, H: h}
		}
		src := images[hero.ArticleID]
		if src != nil {
			hero.HasImage = true
		}
		drawHero(img, *hero, src, hit, lang)
		hline(img, 36, 1368, hit.Y+hit.H+16, 2)
		for _, c := range page.Cards {
			r := image.Rect(c.Hit.X, c.Hit.Y, c.Hit.X+c.Hit.W, c.Hit.Y+c.Hit.H)
			src := images[c.ArticleID]
			if src != nil {
				c.HasImage = true
			}
			drawCard(img, c, src, r, lang, false)
		}
	} else {
		for _, c := range page.Cards {
			r := image.Rect(c.Hit.X, c.Hit.Y, c.Hit.X+c.Hit.W, c.Hit.Y+c.Hit.H)
			if r.Dx() == 0 {
				continue
			}
			src := images[c.ArticleID]
			if src != nil {
				c.HasImage = true
			}
			drawCard(img, c, src, r, lang, compact)
		}
	}

	drawPager(img, page.Page, page.Pages)
	DrawUIIcon(img, "home", homeActionRect(0))
	DrawUIIcon(img, "refresh", homeActionRect(1))
	DrawUIIcon(img, "settings", homeActionRect(2))
	DrawUIIcon(img, "logout", homeActionRect(3))

	buttons := homeButtons(page)
	for i, b := range buttons {
		slot := homeButtonSlot(buttons, i)
		col := slot % 4
		row := slot / 4
		r := image.Rect(36+col*342, 1640+row*110, 36+col*342+326, 1640+row*110+96)
		outline(img, r, 2)
		drawCategoryIcon(img, b.Icon, b.ID, image.Rect(r.Min.X+18, r.Min.Y+16, r.Min.X+78, r.Min.Y+76))
		label := b.Label
		if label == "" {
			label = i18n.Category(lang, b.ID)
		}
		drawHomeButtonLabel(img, image.Rect(r.Min.X+88, r.Min.Y, r.Max.X-12, r.Max.Y), label)
	}
	_ = time.Now
	return img
}

func drawHomeStrips(img *image.Gray, page model.HomePage, lang string) {
	DrawWeatherIcon(img, 48, 154, 88, page.Weather.Current.Icon)
	drawText(img, 148, 208, degC(page.Weather.Current.TempC), 54, 'b', ink)
	drawText(img, 148, 246, i18n.T(lang, "feels_like")+" "+degC(page.Weather.Current.FeelsC), 24, 'r', soft)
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
		drawCentered(img, image.Rect(p.x, 148, p.x+170, 180), p.label, 24, 'b', ink)
		DrawWeatherIcon(img, p.x+52, 184, 58, p.p.Icon)
		drawCentered(img, image.Rect(p.x, 248, p.x+170, 280), degC(p.p.TempC), 28, 'b', ink)
		drawCentered(img, image.Rect(p.x, 282, p.x+170, 314), fmt.Sprintf("%d%%", p.p.PrecipChance), 24, 'r', soft)
	}
	vline(img, 920, 148, 336, 2)
	if page.Sports.Visible {
		matchup := page.Sports.HomeAbbr
		if page.Sports.AwayAbbr != "" {
			matchup += "   vs   " + page.Sports.AwayAbbr
		}
		drawCentered(img, image.Rect(940, 164, 1360, 214), matchup, 32, 'b', ink)
		when := page.Sports.When
		if page.Sports.Score != "" {
			when = page.Sports.Score + "  " + page.Sports.When
		}
		drawCentered(img, image.Rect(940, 230, 1360, 286), when, 32, 'b', ink)
	} else {
		drawCentered(img, image.Rect(940, 200, 1360, 270), page.Weather.Label, 26, 'r', soft)
	}
	hline(img, 36, 1368, 348, 2)
}

func drawCardSource(img *image.Gray, x, y, width, size int, c model.Card) {
	label := strings.ToUpper(strings.TrimSpace(c.Category))
	if c.Source != "" && label != "" {
		label += "  \u00b7"
	}
	for size > 16 && textWidth(face(size, 'b'), label) > width*2/3 {
		size--
	}
	if label != "" {
		// Leave space for the publisher even for custom category names.
		available := width
		if c.Source != "" {
			available = width * 2 / 3
		}
		lines := wrap(label, size, 'b', available, 1)
		if len(lines) == 0 {
			return
		}
		label = lines[0]
		drawText(img, x, y, label, size, 'b', soft)
		advance := textWidth(face(size, 'b'), label) + 10
		x += advance
		width -= advance
	}
	if lines := wrap(c.Source, size, 'i', width, 1); len(lines) > 0 {
		drawText(img, x, y, lines[0], size, 'i', soft)
	}
}

func drawHero(img *image.Gray, hero model.Card, src image.Image, hit model.HitBox, lang string) {
	tx, width, synLines := 730, 620, 3
	y := hit.Y + 40
	if src != nil {
		drawCover(img, src, image.Rect(hit.X, hit.Y, hit.X+652, hit.Y+hit.H-12))
	} else {
		tx, width, synLines = hit.X, hit.W, 6
	}
	drawCardSource(img, tx, y, width, 24, hero)
	y += 52
	n := drawWrapped(img, tx, y, width, 3, 40, 48, 'b', ink, hero.Title)
	if n < 1 {
		n = 1
	}
	y += n*48 + 18
	n = drawWrapped(img, tx, y, width, synLines, 26, 34, 'r', ink, hero.Synopsis)
	readY := hit.Y + 400
	if src == nil {
		if n < 1 {
			n = 1
		}
		readY = y + n*34 + 28
		if readY > hit.Y+hit.H-16 {
			readY = hit.Y + hit.H - 16
		}
	}
	drawText(img, tx, readY, fmt.Sprintf(i18n.T(lang, "min_read"), hero.ReadMinutes), 24, 'r', soft)
	if hero.Unread {
		markX := tx - 18
		if src != nil {
			markX = 712
		}
		fill(img, image.Rect(markX, hit.Y+20, markX+12, hit.Y+32), ink)
	}
}

func drawCard(img *image.Gray, c model.Card, src image.Image, r image.Rectangle, lang string, compact bool) {
	photoPct := 40
	titleLines, titleSize, titleLead := 3, 32, 38
	synLines, synSize, synLead := 2, 24, 30
	catSize, readSize := 22, 22
	if compact {
		photoPct = 36
		titleLines, titleSize, titleLead = 2, 28, 34
		synLines, synSize, synLead = 2, 22, 28
	}
	y := r.Min.Y + 28
	if src != nil {
		photoH := r.Dy() * photoPct / 100
		if !compact {
			textNeed := 30 + 34 + titleLines*titleLead + 10 + synLines*synLead + 14 + readSize + 16
			if room := r.Dy() - textNeed; room > photoH {
				photoH = room
			}
		}
		pr := image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+photoH)
		drawCover(img, src, pr)
		y = pr.Max.Y + 30
	} else {
		synLines = 5
		if compact {
			synLines = 4
		}
	}
	drawCardSource(img, r.Min.X, y, r.Dx(), catSize, c)
	y += 34
	n := drawWrapped(img, r.Min.X, y, r.Dx(), titleLines, titleSize, titleLead, 'b', ink, c.Title)
	if n < 1 {
		n = 1
	}
	y += n*titleLead + 10
	n = drawWrapped(img, r.Min.X, y, r.Dx(), synLines, synSize, synLead, 'r', ink, c.Synopsis)
	if n < 1 {
		n = 0
	}
	y += n*synLead + 14
	if y > r.Max.Y-8 {
		y = r.Max.Y - 8
	}
	drawText(img, r.Min.X, y, fmt.Sprintf(i18n.T(lang, "min_read"), c.ReadMinutes), readSize, 'r', soft)
	if c.Unread {
		fill(img, image.Rect(r.Max.X-16, r.Min.Y+8, r.Max.X-4, r.Min.Y+20), ink)
	}
}

func homeActionRect(side int) image.Rectangle {
	y := homePagerY - homeActionSize/2
	if side > 0 {
		right := homeActionRight - (3-side)*108
		return image.Rect(right-homeActionSize, y, right, y+homeActionSize)
	}
	return image.Rect(homeActionLeft, y, homeActionLeft+homeActionSize, y+homeActionSize)
}

func homeActionHit(id string, side int) model.HitBox {
	r := homeActionRect(side)
	pad := 22
	x := r.Min.X - pad
	if x < 8 {
		x = 8
	}
	w := r.Dx() + pad*2
	if x+w > model.EinkWidth-8 {
		w = model.EinkWidth - 8 - x
	}
	return model.HitBox{ID: id, X: x, Y: homeActionHitY, W: w, H: homeActionHitH}
}

func drawPager(img *image.Gray, page, pages int) {
	drawPagerDots(img, page, pages, homePagerY)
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
			circle(img, cx, cy, 10, color.Gray{Y: 0}, true)
		} else {
			circle(img, cx, cy, 10, color.Gray{Y: 0}, false)
		}
	}
}

func drawHomeButtonLabel(img *image.Gray, r image.Rectangle, label string) {
	size := 32
	for size > 24 && textWidth(face(size, 'b'), label) > r.Dx() {
		size--
	}
	drawCentered(img, r, label, size, 'b', ink)
}

func drawRight(img *image.Gray, right, y int, s string, size int, kind byte, col color.Color) {
	if s == "" {
		return
	}
	drawText(img, right-textWidth(face(size, kind), s), y, s, size, kind, col)
}

// HomeGridLater is the number of cards on pages after the hero page.
func HomeGridLater() int { return homeGridLater }
