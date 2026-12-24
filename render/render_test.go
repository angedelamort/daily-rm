package render

import (
	"image"
	"strings"
	"testing"
	"time"

	"news-reader/model"
)

func TestTeamScreenOnlyLinksLocalArticles(t *testing.T) {
	page := model.TeamPage{
		Abbrev: "MTL", Name: "Canadiens de Montréal", Language: "fr", Now: time.Now(),
		News: []model.TeamNews{
			{Title: "Nouvelle officielle", URL: "https://www.nhl.com/fr/canadiens/news/example"},
			{Title: "Article disponible", ArticleID: 12},
		},
	}
	img, hits := DrawTeam(page, nil)
	if img.Bounds().Dx() != model.EinkWidth || img.Bounds().Dy() != model.EinkHeight {
		t.Fatalf("size %v", img.Bounds())
	}
	if len(hits) != 2 || hits[0].ID != "back" || hits[1].ID != "article:12" {
		t.Fatalf("unexpected team controls: %+v", hits)
	}
}

func TestDrawSuspendSize(t *testing.T) {
	img := DrawSuspend(model.SuspendView{
		Now:      time.Date(2025, 3, 25, 8, 24, 0, 0, time.UTC),
		Timezone: "UTC",
		Language: "en",
		Weather: model.Weather{
			Current:   model.CurrentWX{TempC: 4, FeelsC: 2, Icon: "partly", WindKmh: 15, WindDir: "NW", Humidity: 40},
			Morning:   model.DayPart{TempC: 2, Icon: "partly", PrecipChance: 20},
			Afternoon: model.DayPart{TempC: 6, Icon: "rain", PrecipChance: 60},
			Evening:   model.DayPart{TempC: 3, Icon: "cloud", PrecipChance: 30},
			Daily: []model.DailyWX{
				{Date: "2025-03-26", Weekday: "Wed", HighC: 7, LowC: 1, Icon: "cloud", PrecipChance: 70},
			},
			Sunrise: "06:47", Sunset: "19:12",
		},
		Quote:    "Small, consistent steps lead to big results.",
		LastRead: &model.SuspendStory{Title: "A quiet morning briefing", Category: "World"},
		Headlines: []model.SuspendStory{
			{Title: "City council votes on the transit plan", Category: "World"},
			{Title: "New battery lasts a full week", Category: "Technology"},
		},
		Sports: model.SportsChip{Visible: true, HomeAbbr: "MTL", AwayAbbr: "CBJ", When: "Tonight 19:00"},
	})
	if img.Bounds().Dx() != model.EinkWidth || img.Bounds().Dy() != model.EinkHeight {
		t.Fatalf("size %v", img.Bounds())
	}
}

func TestHomeHitLayoutHidesStripsOffFrontPage(t *testing.T) {
	front := model.HomePage{Category: "top", Page: 0, Sports: model.SportsChip{Visible: true}}
	LayoutHome(&front)
	hits := HomeHitLayout(front)
	if !hasHit(hits, "weather") || !hasHit(hits, "sports") {
		t.Fatalf("front page should expose weather/sports: %+v", hits)
	}

	later := model.HomePage{Category: "top", Page: 1, Sports: model.SportsChip{Visible: true}}
	later.Cards = make([]model.Card, 9)
	for i := range later.Cards {
		later.Cards[i].ArticleID = int64(i + 1)
	}
	LayoutHome(&later)
	hits = HomeHitLayout(later)
	if hasHit(hits, "weather") || hasHit(hits, "sports") {
		t.Fatalf("later page should hide weather/sports: %+v", hits)
	}
	if later.Cards[0].Hit.Y >= 372 {
		t.Fatalf("later cards should move up, y=%d", later.Cards[0].Hit.Y)
	}
	if later.Cards[8].Hit.Y <= later.Cards[0].Hit.Y {
		t.Fatalf("expected a 3x3 grid, first y=%d last y=%d", later.Cards[0].Hit.Y, later.Cards[8].Hit.Y)
	}
	if later.Cards[8].Hit.Y+later.Cards[8].Hit.H > 1536 {
		t.Fatalf("3x3 grid overlaps pager, bottom=%d", later.Cards[8].Hit.Y+later.Cards[8].Hit.H)
	}
	if hasHit(hits, "prev") || hasHit(hits, "next") {
		t.Fatalf("homepage should not keep left/right arrows: %+v", hits)
	}
	if !hasHit(hits, "first") || !hasHit(hits, "reload") {
		t.Fatalf("homepage should expose first-page and refresh: %+v", hits)
	}
	first, reload := hitByID(hits, "first"), hitByID(hits, "reload")
	if first.X > 40 || first.Y != 1536 || first.H != 88 {
		t.Fatalf("home icon hit should sit on the left pager row: %+v", first)
	}
	if !hasHit(hits, "settings") || !hasHit(hits, "exit") || reload.X < 1000 || reload.Y != first.Y || reload.H != first.H {
		t.Fatalf("refresh icon hit should sit on the right pager row: %+v", reload)
	}

	cat := model.HomePage{Category: "technology", Page: 0, Sports: model.SportsChip{Visible: true}}
	cat.Hero = &model.Card{ArticleID: 1}
	LayoutHome(&cat)
	hits = HomeHitLayout(cat)
	if hasHit(hits, "weather") || hasHit(hits, "sports") {
		t.Fatalf("category page should hide weather/sports: %+v", hits)
	}
	if cat.Hero.Hit.Y >= 372 {
		t.Fatalf("category hero should move up, y=%d", cat.Hero.Hit.Y)
	}
	if len(cat.Cards) == 0 {
		cat.Cards = []model.Card{{ArticleID: 2}}
		LayoutHome(&cat)
	}
	if cat.Cards[0].Hit.H <= 620 {
		t.Fatalf("category cards should fill down to the pager, h=%d", cat.Cards[0].Hit.H)
	}
}

func TestDrawHomeSize(t *testing.T) {
	page := model.HomePage{
		Language: "fr",
		Date:     "mar. 22 déc. 2026",
		Updated:  "15:02",
		Category: "top",
		Pages:    3,
		Hero:     &model.Card{ArticleID: 1, Category: "Monde", Title: "Universités américaines et athlètes étrangers", Synopsis: "Match opposant deux universités.", ReadMinutes: 5, HasImage: true},
		Cards: []model.Card{
			{ArticleID: 2, Category: "Monde", Title: "Annulation de seul ensemble", Synopsis: "À quelques jours de Noël.", ReadMinutes: 4, HasImage: true},
		},
		Weather: model.Weather{Current: model.CurrentWX{TempC: -2, FeelsC: -6, Icon: "cloud"}, Label: "Montréal"},
		Sports:  model.SportsChip{Visible: true, HomeAbbr: "MTL", AwayAbbr: "CBJ", When: "Ce soir 19:00"},
	}
	LayoutHome(&page)
	img := DrawHome(page, nil)
	if img.Bounds().Dx() != model.EinkWidth || img.Bounds().Dy() != model.EinkHeight {
		t.Fatalf("size %v", img.Bounds())
	}
}

func TestEmbeddedWeatherIcon(t *testing.T) {
	img := DrawSuspend(model.SuspendView{
		Timezone: "UTC",
		Language: "en",
		Weather:  model.Weather{Current: model.CurrentWX{Icon: "sun", TempC: 1}},
	})
	if img.Bounds().Dx() != model.EinkWidth {
		t.Fatalf("size %v", img.Bounds())
	}
	if weatherAsset("sun") == nil {
		t.Fatal("missing sun illustration")
	}
	if uiAsset("rss") == nil {
		t.Fatal("missing rss icon")
	}
}

func TestCategoryIconAssetsAndRendering(t *testing.T) {
	for _, choice := range model.CategoryIcons {
		asset := uiAsset(choice.ID)
		if asset == nil || asset.Bounds().Dx() != 320 || asset.Bounds().Dy() != 320 {
			t.Errorf("missing or incorrectly sized category icon %q", choice.ID)
		}
	}
	page := model.HomePage{
		HomeButtons: []model.HomeButton{{ID: "custom-news", Label: "Custom news", Icon: "ai"}},
	}
	home := DrawHome(page, nil)
	more := DrawMorePage("en", []model.MoreItem{{Category: model.Category{Slug: "custom-news", Icon: "ai"}}})
	for _, screen := range []struct {
		img *image.Gray
		r   image.Rectangle
	}{
		{home, image.Rect(54, 1656, 114, 1716)},
		{more, image.Rect(68, 184, 128, 244)},
	} {
		expected := newCanvas()
		DrawUIIcon(expected, "ai", screen.r)
		for y := screen.r.Min.Y; y < screen.r.Max.Y; y++ {
			for x := screen.r.Min.X; x < screen.r.Max.X; x++ {
				if screen.img.GrayAt(x, y) != expected.GrayAt(x, y) {
					t.Fatalf("selected category icon differs at %d,%d", x, y)
				}
			}
		}
	}
}

func TestArticleFirstPageFillsBelowLeadImage(t *testing.T) {
	text := strings.Repeat("Le premier ministre se rendra en France pour une visite officielle. ", 80)
	pages := ArticlePages(model.Article{
		Title:       "Voyage en France",
		ImagePath:   "cover.jpg",
		Synopsis:    "Le premier ministre du Québec.",
		ContentText: text,
	}, "medium")
	if len(pages) < 2 {
		t.Fatalf("expected the long article to paginate, got %d page(s)", len(pages))
	}
	lines := strings.Split(pages[0], "\n")
	if len(lines) < 16 {
		t.Fatalf("first page stopped too early (%d lines); lead image was likely counted twice", len(lines))
	}
}

func TestArticlePagesKeepParagraphBreaks(t *testing.T) {
	pages := ArticlePages(model.Article{
		Title:       "Titre",
		ContentText: "Premier paragraphe assez long pour occuper une ligne.\nDeuxième paragraphe ensuite.",
	}, "medium")
	if len(pages) == 0 {
		t.Fatal("expected pages")
	}
	if !strings.Contains(pages[0], "\n\n") {
		t.Fatalf("paragraphs should keep a break: %q", pages[0])
	}
}

func TestHomeWithoutPhotoUsesText(t *testing.T) {
	page := model.HomePage{
		Language: "fr",
		Date:     "mar. 22 déc. 2026",
		Category: "top",
		Pages:    1,
		Hero:     &model.Card{ArticleID: 1, Category: "Monde", Title: "Sans photo", Synopsis: "Le paragraphe remplace le trou gris quand l'article n'a pas d'image.", ReadMinutes: 3},
		Cards: []model.Card{
			{ArticleID: 2, Category: "Monde", Title: "Carte sans photo", Synopsis: "Un paragraphe lisible à la place de l'image manquante.", ReadMinutes: 2},
		},
	}
	LayoutHome(&page)
	img := DrawHome(page, nil)
	hero := page.Hero.Hit
	if img.GrayAt(hero.X+20, hero.Y+20).Y != 255 {
		t.Fatalf("hero without photo should stay on paper, got %d", img.GrayAt(hero.X+20, hero.Y+20).Y)
	}
}

func TestArticlePagesSkipBlankRuns(t *testing.T) {
	pages := ArticlePages(model.Article{
		Title:       "Titre",
		ImagePath:   "cover.jpg",
		ContentText: "Premier paragraphe avec assez de texte pour remplir.\n\n\n\n   \n\nDeuxième paragraphe lisible ensuite.",
	}, "large")
	if len(pages) == 0 {
		t.Fatal("expected pages")
	}
	for i, p := range pages {
		if strings.TrimSpace(p) == "" {
			t.Fatalf("blank page %d: %q", i, pages)
		}
	}
}

func TestArticleBackHit(t *testing.T) {
	h := ArticleBackHit()
	if h.ID != "back" || h.W < 80 || h.H < 40 {
		t.Fatalf("%+v", h)
	}
}

func TestSettingsHitsFontAndInstall(t *testing.T) {
	hits := SettingsHits(false)
	if !hasHit(hits, "back") || !hasHit(hits, "font:small") || !hasHit(hits, "font:medium") || !hasHit(hits, "font:large") {
		t.Fatalf("settings should expose back and font chips: %+v", hits)
	}
	if !hasHit(hits, "check") || !hasHit(hits, "install") {
		t.Fatalf("settings should expose check and install: %+v", hits)
	}
	if !hasHit(hits, "suspend-install") {
		t.Fatal("first-run settings should offer suspend screen install")
	}
	if !hasHit(hits, "book-install") {
		t.Fatal("first-run settings should offer the Daily Reader library book")
	}
	img := DrawTabletSettings("fr", "", "medium", "v0.1.3", true)
	if img.Bounds().Dx() != model.EinkWidth || img.Bounds().Dy() != model.EinkHeight {
		t.Fatalf("size %v", img.Bounds())
	}
}

func TestMoreHitsIncludePins(t *testing.T) {
	items := []model.MoreItem{
		{Category: model.Category{Slug: "world"}, Pinned: true, PinEnabled: true},
		{Category: model.Category{Slug: "environment"}, Pinned: false, PinEnabled: false},
	}
	hits := MoreHits(items)
	if !hasHit(hits, "cat:world") || !hasHit(hits, "unpin:world") {
		t.Fatalf("pinned row should open and unpin: %+v", hits)
	}
	if !hasHit(hits, "cat:environment") || hasHit(hits, "pin:environment") {
		t.Fatalf("disabled pin should stay untappable: %+v", hits)
	}
}

func hasHit(hits []model.HitBox, id string) bool {
	return hitByID(hits, id).ID != ""
}

func hitByID(hits []model.HitBox, id string) model.HitBox {
	for _, h := range hits {
		if h.ID == id {
			return h
		}
	}
	return model.HitBox{}
}

func TestWeatherTrend(t *testing.T) {
	v := model.SuspendView{Language: "fr", Timezone: "America/Toronto"}
	start := time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)
	for i := 0; i < 14; i++ {
		high := float64(i%5) - 6
		v.Weather.Daily = append(v.Weather.Daily, model.DailyWX{Date: start.AddDate(0, 0, i).Format(time.DateOnly), HighC: high, LowC: high - 6, Icon: "mostly_sunny", HistoricalHigh: &high})
	}
	for _, n := range []int{0, 1, 6, 7, 8, 14} {
		w := v
		w.Weather.Daily = w.Weather.Daily[:n]
		img := DrawWeatherPage(w)

		if n == 14 && img.GrayAt(144+13*91, 1480+266*2/6).Y > 100 {
			t.Fatalf("last forecast point missing for %d days", n)
		}
	}
}
