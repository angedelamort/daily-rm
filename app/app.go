// Package app wires content, rendering and the HTTP surface.
package app

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"sync"
	"time"

	"news-reader/calendar"
	"news-reader/config"
	"news-reader/extract"
	"news-reader/i18n"
	"news-reader/model"
	"news-reader/render"
	"news-reader/sports"
	"news-reader/store"
	"news-reader/weather"
)

// App is the running server core.
type App struct {
	Cfg      *config.Config
	Store    *store.Store
	Weather  *weather.Client
	Calendar *calendar.Client
	Sports   *sports.Client
	DataPath string

	mu          sync.Mutex
	suspendPNG  []byte
	suspendHash string
	suspendAt   time.Time
}

// New constructs the app.
func New(cfg *config.Config, st *store.Store) *App {
	return &App{
		Cfg:      cfg,
		Store:    st,
		Weather:  weather.New(),
		Calendar: calendar.New(),
		Sports:   sports.New(st),
		DataPath: cfg.DataPath,
	}
}

func (a *App) loc() *time.Location {
	tz := a.Store.LoadSettings().Timezone
	loc, err := time.LoadLocation(tz)
	if err != nil {
		return time.Local
	}
	return loc
}

// SuspendView gathers live dashboard data.
func (a *App) SuspendView() model.SuspendView {
	st := a.Store.LoadSettings()
	wx := a.Weather.Get(st.WeatherLat, st.WeatherLon, st.WeatherLabel, st.Timezone)
	ag := a.Calendar.Get(st.CalendarURLs, st.Timezone)
	quote := ""
	if st.QuotesEnabled {
		quote = pickQuote(st.Quotes, time.Now().In(a.loc()), st.Language)
	}
	lang := i18n.Norm(st.Language)
	v := model.SuspendView{
		Now:        time.Now(),
		Timezone:   st.Timezone,
		Language:   lang,
		Weather:    wx,
		Agenda:     ag,
		ShowAgenda: len(st.CalendarURLs) > 0,
		Quote:      quote,
		ShowQuote:  st.QuotesEnabled,
		UpdatedAt:  time.Now(),
		Stale:      wx.Stale || (len(st.CalendarURLs) > 0 && ag.Stale),
	}
	var skipID int64
	if art, ok, err := a.Store.LastReadArticle(); err == nil && ok {
		skipID = art.ID
		v.LastRead = &model.SuspendStory{
			Title:     art.Title,
			Category:  i18n.CategoryName(lang, art.Category),
			ImagePath: art.ImagePath,
		}
	}
	if heads, err := a.Store.UnreadHeadlines(4, skipID); err == nil {
		for _, art := range heads {
			v.Headlines = append(v.Headlines, model.SuspendStory{
				Title:     art.Title,
				Category:  i18n.CategoryName(lang, art.Category),
				ImagePath: art.ImagePath,
			})
		}
	}
	_ = a.Sports.Refresh()
	teams, _ := a.Store.ListTeams()
	games, _ := a.Store.ListGames()
	v.Sports = sports.Featured(teams, games, st.Timezone, lang)
	return v
}

func pickQuote(quotes []string, now time.Time, lang string) string {
	if len(quotes) == 0 {
		return i18n.T(lang, "default_quote")
	}
	return quotes[now.YearDay()%len(quotes)]
}

// SuspendImage returns cached or freshly rendered PNG bytes.
func (a *App) SuspendImage() ([]byte, string, error) {
	a.mu.Lock()
	if len(a.suspendPNG) > 0 && time.Since(a.suspendAt) < 2*time.Minute {
		b, h := a.suspendPNG, a.suspendHash
		a.mu.Unlock()
		return b, h, nil
	}
	a.mu.Unlock()

	path := filepath.Join(a.DataPath, "renders", "suspended.png")
	view := a.SuspendView()
	if err := render.SuspendPNG(path, view); err != nil {
		return nil, "", err
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, "", err
	}
	sum := sha256.Sum256(b)
	hash := hex.EncodeToString(sum[:])
	a.mu.Lock()
	a.suspendPNG = b
	a.suspendHash = hash
	a.suspendAt = time.Now()
	a.mu.Unlock()
	return b, hash, nil
}

// Invalidate drops cached renders after a refresh.
func (a *App) Invalidate() {
	a.mu.Lock()
	a.suspendPNG = nil
	a.suspendAt = time.Time{}
	a.mu.Unlock()
}

func cardFrom(art model.Article, hit model.HitBox, lang string) model.Card {
	return model.Card{
		Source:      art.Publisher(),
		ArticleID:   art.ID,
		Category:    i18n.CategoryName(lang, art.Category),
		Title:       art.Title,
		Synopsis:    extract.CleanSynopsis(art.Synopsis),
		ReadMinutes: art.ReadMinutes,
		Unread:      art.Unread,
		ImageURL:    fmt.Sprintf("/api/articles/%d/image", art.ID),

		Hit: hit,
	}
}

// Home builds the homepage model for a category and page.
func (a *App) Home(category string, page int) (model.HomePage, map[int64]image.Image, error) {
	return a.home(category, page, nil)
}

func (a *App) home(category string, page int, ids []int64) (model.HomePage, map[int64]image.Image, error) {
	if category == "" {
		category = "top"
	}
	arts, err := a.Store.EditionArticles(category, ids)
	if err != nil {
		return model.HomePage{}, nil, err
	}
	st := a.Store.LoadSettings()
	lang := i18n.Norm(st.Language)
	var wx model.Weather
	var chip model.SportsChip
	if (category == "top" || category == "") && page <= 0 {
		_ = a.Sports.Refresh()
		teams, _ := a.Store.ListTeams()
		games, _ := a.Store.ListGames()
		chip = sports.Featured(teams, games, st.Timezone, lang)
		wx = a.Weather.Get(st.WeatherLat, st.WeatherLon, st.WeatherLabel, st.Timezone)
	}

	perFirst := 4 // hero + 3
	perLater := render.HomeGridLater()
	pages := 1
	if len(arts) > perFirst {
		rest := len(arts) - perFirst
		pages = 1 + (rest+perLater-1)/perLater
	}
	if page < 0 {
		page = 0
	}
	if page >= pages {
		page = pages - 1
	}

	hp := model.HomePage{
		Page:         page,
		Pages:        pages,
		Category:     category,
		Language:     lang,
		SectionTitle: "",
		Date:         i18n.FormatHomeDate(time.Now().In(a.loc()), lang),
		Weather:      wx,
		Sports:       chip,
		HomeButtons:  a.homeButtons(lang, st),
	}
	for _, art := range arts {
		hp.Edition = append(hp.Edition, art.ID)
	}
	if category != "" && category != "top" {
		hp.SectionTitle = a.categoryLabel(lang, category)
	}
	if d := a.Store.LatestDevice(); d != nil {
		hp.Battery = d.LastBattery
	}
	if updated := a.Store.LastNewsUpdate(category); updated != nil {
		local := updated.In(a.loc())
		hp.Updated = i18n.FormatHomeClock(local, lang)
		if i18n.FormatHomeDate(local, lang) != hp.Date {
			hp.Updated = local.Format("02/01") + "  " + hp.Updated
		}
	}

	images := map[int64]image.Image{}
	load := func(art model.Article) model.Card {
		card := cardFrom(art, model.HitBox{ID: fmt.Sprintf("article:%d", art.ID)}, lang)
		img := decodeFile(art.ImagePath)
		card.HasImage = img != nil
		if card.HasImage {
			images[art.ID] = img
		}
		return card
	}

	if page == 0 {
		if len(arts) > 0 {
			c := load(arts[0])
			hp.Hero = &c
		}
		for i := 1; i < len(arts) && i < 4; i++ {
			hp.Cards = append(hp.Cards, load(arts[i]))
		}
	} else {
		start := perFirst + (page-1)*perLater
		for i := 0; i < perLater && start+i < len(arts); i++ {
			hp.Cards = append(hp.Cards, load(arts[start+i]))
		}
	}
	render.LayoutHome(&hp)
	hp.Hits = render.HomeHitLayout(hp)
	for _, h := range hp.Hits {
		if len(h.ID) > 4 && h.ID[:4] == "cat:" {
			hp.Categories = append(hp.Categories, h)
		}
	}
	return hp, images, nil
}

func decodeFile(path string) image.Image {
	if path == "" {
		return nil
	}
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		return nil
	}
	return img
}

// HomePNG renders a homepage screen.
func (a *App) HomePNG(category string, page int) ([]byte, model.HomePage, error) {
	return a.EditionPNG(category, page, nil)
}

// EditionPNG renders a page using the order selected when the section was opened.
func (a *App) EditionPNG(category string, page int, ids []int64) ([]byte, model.HomePage, error) {
	hp, images, err := a.home(category, page, ids)
	if err != nil {
		return nil, hp, err
	}
	img := render.DrawHome(hp, images)
	return encodePNG(img), hp, nil
}

// WeatherPNG renders the weather page.
func (a *App) WeatherPNG() []byte {
	st := a.Store.LoadSettings()
	wx := a.Weather.Get(st.WeatherLat, st.WeatherLon, st.WeatherLabel, st.Timezone)
	a.Weather.CompareHighs(&wx, st.WeatherLat, st.WeatherLon, st.Timezone)
	return encodePNG(render.DrawWeatherPage(model.SuspendView{Weather: wx, Now: time.Now(), Timezone: st.Timezone, Language: st.Language}))
}

// ArticlePNG renders one article page and the page count.
func (a *App) ArticlePNG(id int64, page int, font string) ([]byte, int, model.Article, error) {
	art, err := a.Store.GetArticle(id)
	if err != nil {
		return nil, 0, art, err
	}
	if font == "" {
		font = a.Store.LoadSettings().FontSize
	}
	lead := decodeFile(art.ImagePath)
	art.Synopsis = extract.CleanSynopsis(art.Synopsis)
	art.ContentText = extract.CleanArticleText(art.ContentText)
	pages := render.ArticlePages(art, font)
	if page < 0 {
		page = 0
	}
	if page >= len(pages) {
		page = len(pages) - 1
	}
	lang := i18n.Norm(a.Store.LoadSettings().Language)
	art.Category = i18n.CategoryName(lang, art.Category)
	img := render.DrawArticle(art, page, len(pages), font, pages[page], lead, lang)
	return encodePNG(img), len(pages), art, nil
}

func (a *App) categoryLabel(lang, slug string) string {
	if s := i18n.Category(lang, slug); s != slug {
		return s
	}
	if c, err := a.Store.CategoryBySlug(slug); err == nil && c.Name != "" {
		return c.Name
	}
	return slug
}

func (a *App) homeButtons(lang string, st model.Settings) []model.HomeButton {
	cats, _ := a.Store.ListCategories()
	home := store.NormalizeHomeCategories(st.HomeCategories, cats)
	out := make([]model.HomeButton, 0, len(home))
	icons := make(map[string]string, len(cats))
	for _, cat := range cats {
		icons[cat.Slug] = cat.Icon
	}
	for _, slug := range home {
		out = append(out, model.HomeButton{ID: slug, Label: a.categoryLabel(lang, slug), Icon: icons[slug]})
	}
	return out
}

// MoreItems returns every feed category with homepage pin state.
func (a *App) MoreItems() []model.MoreItem {
	cats, err := a.Store.ListCategories()
	if err != nil {
		return nil
	}
	st := a.Store.LoadSettings()
	lang := i18n.Norm(st.Language)
	home := store.NormalizeHomeCategories(st.HomeCategories, cats)
	pinned := map[string]bool{}
	for _, slug := range store.PinnedHomeSlugs(home) {
		pinned[slug] = true
	}
	atLimit := len(store.PinnedHomeSlugs(home)) >= model.HomePinLimit
	var items []model.MoreItem
	for _, c := range cats {
		item := model.MoreItem{
			Category:   c,
			Label:      a.categoryLabel(lang, c.Slug),
			Pinned:     pinned[c.Slug],
			PinEnabled: pinned[c.Slug] || !atLimit,
		}
		items = append(items, item)
	}
	return items
}

// MorePNG renders the extra-categories page.
func (a *App) MorePNG() []byte {
	lang := i18n.Norm(a.Store.LoadSettings().Language)
	return encodePNG(render.DrawMorePage(lang, a.MoreItems()))
}

// SettingsPreviewPNG renders the tablet settings list for the web preview.
func (a *App) SettingsPreviewPNG(font string) []byte {
	st := a.Store.LoadSettings()
	lang := i18n.Norm(st.Language)
	if font == "" {
		font = st.FontSize
	}
	return encodePNG(render.DrawTabletSettings(lang, "", font, "v0.1.3", true))
}

func encodePNG(img image.Image) []byte {
	var buf bytes.Buffer
	encoder := png.Encoder{CompressionLevel: png.BestSpeed}
	if err := encoder.Encode(&buf, img); err != nil {
		return nil
	}
	return buf.Bytes()
}

// EnsureDirs creates cache folders.
func (a *App) EnsureDirs() error {
	for _, d := range []string{
		a.DataPath,
		filepath.Join(a.DataPath, "images"),
		filepath.Join(a.DataPath, "renders"),
	} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return err
		}
	}
	return nil
}
