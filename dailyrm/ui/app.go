package ui

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"log"
	"os"
	"strconv"
	"strings"

	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"

	"time"

	"news-reader/dailyrm/api"
	"news-reader/dailyrm/battery"
	"news-reader/dailyrm/cache"
	"news-reader/dailyrm/config"
	"news-reader/dailyrm/fb"
	"news-reader/dailyrm/input"
	"news-reader/dailyrm/launcher"
	"news-reader/dailyrm/update"
	"news-reader/dailysuspend"
	"news-reader/i18n"
	"news-reader/model"
)

type viewKind int

const (
	viewHome viewKind = iota
	viewWeather
	viewTeam
	viewMore
	viewArticle
	viewSettings
	viewKeyboard
	viewSuspendPreview
	viewConnecting
	viewOffline
)

const idleTimeout = 10 * time.Minute

// App is the Daily Reader tablet UI.
type App struct {
	edition  *edition
	readDone chan struct{}
	cfg      *config.Config
	cfgPath  string
	client   *api.Client
	cache    *cache.Store
	fb       fb.Device
	in       input.Device
	w, h     int

	view     viewKind
	category string
	page     int
	home     model.HomePage
	homePNG  []byte
	turns    int

	teamID   int64
	teamHits []model.HitBox
	moreHits []model.HitBox

	articleID       int64
	artPage         int
	artPages        int
	artHits         []model.HitBox
	articleFromTeam bool
	lang            string

	settingsSel  int
	settingsMsg  string
	settingsHits []model.HitBox
	editField    int
	editBuf      string
	editReturn   viewKind
	updateMsg    string
	available    *update.Release

	loading        bool
	loadGen        int
	loads          chan homeLoad
	offlineMsg     string
	offlineHits    []model.HitBox
	connectingText string
}

type homeLoad struct {
	background bool
	gen        int
	home       model.HomePage
	page       int
	lang       string
	png        []byte
	err        error
}

func New(cfg *config.Config, path string, client *api.Client, store *cache.Store, device fb.Device, in input.Device) *App {
	w, h := device.Size()
	return &App{cfg: cfg, cfgPath: path, client: client, cache: store, fb: device, in: in, w: w, h: h, category: "top", lang: i18n.Default}
}

func (a *App) tr(key string) string { return i18n.T(a.lang, key) }

func (a *App) settingRows() []string {
	return append([]string{"server", "pair", "font"}, a.settingsActions()...)
}

func (a *App) settingsActions() []string {
	action := []string{"check", "install"}
	if dailysuspend.Installed() {
		action = append(action, "suspend-refresh", "suspend-remove")
	} else {
		action = append(action, "suspend-install")
	}
	action = append(action, "poweroff")
	if !launcher.BookInstalled() {
		action = append(action, "book-install")
	}
	return append(action, "cache", "save", "exit")
}

func articleFontPx(name string) int {
	switch name {
	case "small":
		return 24
	case "large":
		return 34
	default:
		return 28
	}
}

func fontChipRect(i int) image.Rectangle {
	const (
		chipY = 392
		chipH = 84
		chipW = 220
		chipG = 24
	)
	x := 50 + i*(chipW+chipG)
	return image.Rect(x, chipY, x+chipW, chipY+chipH)
}

func (a *App) Run(ctx context.Context) error {
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	a.loads = make(chan homeLoad, 1)
	tick := time.NewTicker(time.Minute)
	defer tick.Stop()
	events := watchInput(runCtx, a.in.Events(runCtx), idleTimeout, cancel)
	if a.cfg.ServerURL == "" || a.cfg.Token == "" {
		a.openSettings(a.tr("set_need_setup"))
	} else {
		a.reloadHome(runCtx)
	}
	for {
		select {
		case <-runCtx.Done():
			return runCtx.Err()
		case <-tick.C:
			if a.view == viewHome && !a.loading && a.edition != nil && time.Since(a.edition.started) >= 30*time.Minute {
				a.loadHome(runCtx, false)
			}
		case res := <-a.loads:
			a.finishHomeLoad(res)
		case e, ok := <-events:
			if !ok {
				return nil
			}
			if e.Kind == input.KeyPower {
				return nil
			}
			if e.Kind == input.KeyExit {
				// Stay in Daily Reader until Yomi's Home-release handler has run,
				// otherwise that launcher sees xochitl come back and opens Yomi.
				time.Sleep(1200 * time.Millisecond)
				return nil
			}
			if err := a.handle(runCtx, e); err != nil {
				var restart *update.RestartRequired
				if errors.As(err, &restart) || err == context.Canceled {
					return err
				}
				log.Printf("ui: %v", err)
				a.showOffline(err)
			}
		}
	}
}

func (a *App) reloadHome(ctx context.Context) {
	a.loadHome(ctx, true)
}

func (a *App) loadHome(ctx context.Context, showConnecting bool) {
	if a.cfg.ServerURL == "" || a.cfg.Token == "" {
		a.openSettings(a.tr("set_need_setup"))
		return
	}
	background := !showConnecting && a.view == viewHome
	a.loadGen++
	gen := a.loadGen
	a.loading = true
	if showConnecting {
		a.view = viewConnecting
		if a.connectingText == "" {
			a.connectingText = a.tr("conn_connecting")
		}
		a.drawConnecting()
	}
	pending := a.requestPage(pageKey{a.category, a.page}, a.lang)
	go func() {
		res := pending.wait()
		res.gen = gen
		res.background = background
		select {
		case a.loads <- res:
		case <-ctx.Done():
		}
	}()
}

func (a *App) leaveSettings(ctx context.Context) {
	if a.cfg.Token == "" {
		return
	}
	if len(a.homePNG) > 0 {
		a.view = viewHome
		if err := a.drawPNG(a.homePNG, true); err != nil {
			a.showOffline(err)
		}
		return
	}
	a.loadHome(ctx, false)
}

func (a *App) finishHomeLoad(res homeLoad) {
	if res.gen != a.loadGen {
		return
	}
	a.loading = false
	if res.background && (a.view != viewHome || res.err != nil && !unauthorized(res.err)) {
		return
	}
	if res.err != nil {
		a.handleConnectError(res.err)
		return
	}
	a.applyHome(res)
	a.connectingText = ""
	if err := a.drawPNG(res.png, true); err != nil {
		a.showOffline(err)
	}
}

type pageKey struct {
	category string
	page     int
}

type pendingPage struct {
	done   chan struct{}
	result homeLoad
}

func (p *pendingPage) wait() homeLoad {
	<-p.done
	return p.result
}

type edition struct {
	stories map[string][]int64
	started time.Time
	pages   map[pageKey]*pendingPage
	order   []pageKey
}

// Only the event loop updates the map. Workers publish the image and hits together.
func (a *App) requestPage(key pageKey, lang string) *pendingPage {
	if a.edition == nil || time.Since(a.edition.started) >= 30*time.Minute {
		a.edition = &edition{stories: make(map[string][]int64), started: time.Now(), pages: make(map[pageKey]*pendingPage)}
	}
	e := a.edition
	if p := e.pages[key]; p != nil {
		select {
		case <-p.done:
			if p.result.err == nil {
				return p
			}
		default:
			return p
		}
	} else {
		if len(e.order) >= 18 {
			delete(e.pages, e.order[0])
			e.order = e.order[1:]
		}
		e.order = append(e.order, key)
	}
	pending := &pendingPage{done: make(chan struct{})}
	e.pages[key] = pending
	ids := e.stories[key.category]
	client := a.client
	go func() {
		defer close(pending.done)
		hp, err := client.HomeWithScreen(key.category, key.page, ids)
		b := hp.Screen
		hp.Screen = nil
		if err == nil && len(b) == 0 {
			b, err = client.HomeScreen(key.category, key.page)
		}
		if hp.Language != "" {
			lang = i18n.Norm(hp.Language)
		}
		pending.result = homeLoad{home: hp, page: hp.Page, lang: lang, png: b, err: err}
	}()
	return pending
}

func (a *App) applyHome(res homeLoad) {
	if a.edition != nil {
		a.edition.stories[a.category] = res.home.Edition
	}
	if res.page+1 < res.home.Pages {
		a.requestPage(pageKey{a.category, res.page + 1}, res.lang)
	}
	a.view = viewHome
	a.home = res.home
	a.page = res.page
	a.homePNG = res.png
	if res.lang != "" {
		a.lang = res.lang
	}
}

// watchInput exits like yomi-rm: power, idle timeout, or a sleep/wake clock jump.
func watchInput(ctx context.Context, source <-chan input.Event, idle time.Duration, cancel context.CancelFunc) <-chan input.Event {
	events := make(chan input.Event, 32)
	go func() {
		defer close(events)
		timer := time.NewTimer(idle)
		defer timer.Stop()
		wake := time.NewTicker(2 * time.Second)
		defer wake.Stop()
		lastWall := time.Now()
		for {
			select {
			case <-ctx.Done():
				return
			case <-timer.C:
				log.Print("Idle timeout: returning to the stock interface")
				cancel()
				return
			case <-wake.C:
				now := time.Now()
				if now.Sub(lastWall) > 15*time.Second {
					log.Print("Sleep/wake detected: returning to the stock interface")
					cancel()
					return
				}
				lastWall = now
			case e, ok := <-source:
				if !ok || e.Kind == input.KeyPower {
					log.Print("Input ended or Power released: returning to the stock interface")
					cancel()
					return
				}
				timer.Reset(idle)
				lastWall = time.Now()
				select {
				case events <- e:
				default:
				}
			}
		}
	}()
	return events
}

func (a *App) handle(ctx context.Context, e input.Event) error {
	switch a.view {
	case viewConnecting:
		return a.handleConnecting(e)
	case viewOffline:
		return a.handleOffline(ctx, e)
	case viewSettings, viewKeyboard:
		return a.handleSettings(ctx, e)
	case viewSuspendPreview:
		if e.Kind == input.Tap || e.Kind == input.KeyHome || e.Kind == input.KeyLeft || e.Kind == input.KeyRight {
			a.openSettings(a.tr("set_suspend_refreshed"))
		}
		return nil
	case viewArticle:
		return a.handleArticle(e)
	case viewTeam:
		return a.handleTeam(e)
	case viewMore:
		return a.handleMore(e)
	case viewWeather:
		if e.Kind == input.KeyHome || e.Kind == input.KeyLeft || e.Kind == input.Tap {
			return a.showHome()
		}
	default:
		return a.handleHome(e)
	}
	return nil
}

func (a *App) handleHome(e input.Event) error {
	switch e.Kind {
	case input.KeyLeft:
		if a.page > 0 {
			a.page--
			return a.showHome()
		}
	case input.KeyRight:
		if a.page+1 < a.home.Pages {
			a.page++
			return a.showHome()
		}
	case input.KeyHome:
		if a.category != "top" || a.page != 0 {
			a.category, a.page = "top", 0
			return a.showHome()
		}
	case input.Tap:
		return a.tapHome(e.X, e.Y)
	}
	return nil
}

func (a *App) tapHome(x, y int) error {
	for _, h := range a.home.Hits {
		if x < h.X || y < h.Y || x >= h.X+h.W || y >= h.Y+h.H {
			continue
		}
		switch {
		case h.ID == "exit":
			return context.Canceled
		case h.ID == "settings":
			a.openSettings("")
			return nil
		case h.ID == "weather":
			return a.showWeather()
		case h.ID == "sports":
			if a.home.Sports.TeamID > 0 {
				return a.showTeam(a.home.Sports.TeamID)
			}
			a.category, a.page = "sports", 0
			return a.showHome()
		case h.ID == "first":
			if a.page != 0 || a.category != "top" {
				a.category, a.page = "top", 0
				return a.showHome()
			}
			return nil
		case h.ID == "reload":
			return a.refreshNews()
		case strings.HasPrefix(h.ID, "article:"):
			id, _ := strconv.ParseInt(strings.TrimPrefix(h.ID, "article:"), 10, 64)
			return a.showArticle(id)
		case strings.HasPrefix(h.ID, "cat:"):
			slug := strings.TrimPrefix(h.ID, "cat:")
			if slug == "more" {
				return a.showMore()
			}
			a.category, a.page = slug, 0
			return a.showHome()
		}
	}

	return nil
}

func (a *App) handleArticle(e input.Event) error {
	switch e.Kind {
	case input.KeyHome:
		return a.showHome()
	case input.KeyLeft:
		if a.artPage > 0 {
			a.artPage--
			return a.drawArticle()
		}
		return a.returnFromArticle()
	case input.KeyRight:
		if a.artPage+1 < a.artPages {
			a.artPage++
			return a.drawArticle()
		}
	case input.Tap:
		for _, h := range a.artHits {
			if e.X >= h.X && e.Y >= h.Y && e.X < h.X+h.W && e.Y < h.Y+h.H && h.ID == "back" {
				return a.returnFromArticle()
			}
		}
		if e.Y < 90 && e.X < 270 {
			return a.returnFromArticle()
		}
		if e.X < a.w/3 {
			return a.handleArticle(input.Event{Kind: input.KeyLeft})
		}
		if e.X > 2*a.w/3 {
			return a.handleArticle(input.Event{Kind: input.KeyRight})
		}
	}
	return nil
}

func (a *App) returnFromArticle() error {
	if a.articleFromTeam {
		return a.showTeam(a.teamID)
	}
	return a.showHome()
}

func (a *App) handleTeam(e input.Event) error {
	switch e.Kind {
	case input.KeyHome, input.KeyLeft:
		return a.showHome()
	case input.Tap:
		for _, h := range a.teamHits {
			if e.X < h.X || e.Y < h.Y || e.X >= h.X+h.W || e.Y >= h.Y+h.H {
				continue
			}
			if h.ID == "back" {
				return a.showHome()
			}
			if strings.HasPrefix(h.ID, "article:") {
				id, err := strconv.ParseInt(strings.TrimPrefix(h.ID, "article:"), 10, 64)
				if err == nil && id > 0 {
					return a.showArticle(id)
				}
			}
		}
	}
	return nil
}

func (a *App) refreshNews() error {
	a.loadGen++
	a.loading = false
	a.connectingText = a.tr("home_refreshing")
	a.view = viewConnecting
	a.drawConnecting()
	if err := a.client.RefreshNews(); err != nil {
		a.connectingText = ""
		a.handleConnectError(err)
		return nil
	}
	a.edition = nil
	_ = a.cache.Clear()
	if store, err := cache.New(config.CacheDir()); err == nil {
		a.cache = store
	}
	a.homePNG = nil
	a.page = 0
	a.connectingText = ""
	return a.showHome()
}

func (a *App) showHome() error {
	if a.loading {
		a.loadGen++
		a.loading = false
	}
	res := a.requestPage(pageKey{a.category, a.page}, a.lang).wait()
	if res.err != nil {
		a.handleConnectError(res.err)
		return nil
	}
	a.applyHome(res)
	if err := a.drawPNG(res.png, a.turns%max(1, a.cfg.FullRefreshEvery) == 0); err != nil {
		a.handleConnectError(err)
	}
	return nil
}

func (a *App) showWeather() error {
	a.view = viewWeather
	b, err := a.client.WeatherScreen()
	if err != nil {
		return a.fail(err)
	}
	return a.drawPNG(b, true)
}

func (a *App) showMore() error {
	info, err := a.client.More()
	if err != nil {
		return a.fail(err)
	}
	b, err := a.client.MoreScreen()
	if err != nil {
		return a.fail(err)
	}
	a.view = viewMore
	a.moreHits = info.Hits
	return a.drawPNG(b, true)
}

func (a *App) handleMore(e input.Event) error {
	switch e.Kind {
	case input.KeyHome, input.KeyLeft:
		return a.showHome()
	case input.Tap:
		for _, h := range a.moreHits {
			if e.X < h.X || e.Y < h.Y || e.X >= h.X+h.W || e.Y >= h.Y+h.H {
				continue
			}
			if h.ID == "back" {
				return a.showHome()
			}
			if strings.HasPrefix(h.ID, "pin:") {
				if err := a.client.SetHomePin(strings.TrimPrefix(h.ID, "pin:"), true); err != nil {
					return a.fail(err)
				}
				a.edition = nil
				return a.showMore()
			}
			if strings.HasPrefix(h.ID, "unpin:") {
				if err := a.client.SetHomePin(strings.TrimPrefix(h.ID, "unpin:"), false); err != nil {
					return a.fail(err)
				}
				a.edition = nil
				return a.showMore()
			}
			if strings.HasPrefix(h.ID, "cat:") {
				a.category, a.page = strings.TrimPrefix(h.ID, "cat:"), 0
				return a.showHome()
			}
		}
	}
	return nil
}

func (a *App) showTeam(id int64) error {
	screen, err := a.client.TeamScreen(id)
	if err != nil {
		return a.fail(err)
	}
	a.view = viewTeam
	a.teamID = id
	a.teamHits = screen.Hits
	if screen.Language != "" {
		a.lang = i18n.Norm(screen.Language)
	}
	return a.drawPNG(screen.PNG, true)
}

func (a *App) showArticle(id int64) error {
	info, err := a.client.ArticlePages(id, a.cfg.FontSize)
	if err != nil {
		return a.fail(err)
	}
	a.articleFromTeam = a.view == viewTeam
	a.view = viewArticle
	a.articleID = id
	a.artPage = 0
	a.artPages = info.Count
	a.artHits = info.Hits
	if info.Language != "" {
		a.lang = i18n.Norm(info.Language)
	}

	return a.drawArticle()
}

func (a *App) drawArticle() error {
	key := fmt.Sprintf("art-v3-%d-%d-%s-%s", a.articleID, a.artPage, a.cfg.FontSize, a.lang)
	b := a.cache.Get(key)
	if b == nil {
		var err error
		b, err = a.client.ArticleScreen(a.articleID, a.artPage, a.cfg.FontSize)
		if err != nil {
			return a.fail(err)
		}
		a.cache.Put(key, b)
	}
	// Serialize progress writes so an earlier page cannot overwrite a later one.
	previous := a.readDone
	done := make(chan struct{})
	a.readDone = done
	go func(id int64, page int) {
		defer close(done)
		if previous != nil {
			<-previous
		}
		_ = a.client.MarkRead(id, page)
	}(a.articleID, a.artPage)
	return a.drawPNG(b, a.turns%max(1, a.cfg.FullRefreshEvery) == 0)
}

func (a *App) fail(err error) error {
	a.handleConnectError(err)
	return nil
}

func (a *App) handleConnectError(err error) {
	if unauthorized(err) {
		a.forgetPairing()
		a.openSettings(a.tr("set_need_pair"))
		return
	}
	a.showOffline(err)
}

func unauthorized(err error) bool {
	if err == nil {
		return false
	}
	s := strings.ToLower(err.Error())
	return strings.Contains(s, "http 401") || strings.Contains(s, "http 403")
}

func sameServerURL(a, b string) bool {
	return strings.TrimRight(strings.TrimSpace(a), "/") == strings.TrimRight(strings.TrimSpace(b), "/")
}

func (a *App) forgetPairing() {
	a.cfg.DeviceID = ""
	a.cfg.Token = ""
	a.homePNG = nil
	a.edition = nil
	if a.client != nil {
		a.client.Set(a.cfg.ServerURL, "")
	}
	if a.cfgPath != "" {
		_ = config.Save(a.cfgPath, a.cfg)
	}
	a.syncSuspendAuth()
}

func (a *App) syncSuspendAuth() {
	if _, err := os.Stat("/home/root/.config/daily-reader"); err != nil {
		return
	}
	cfg, err := dailysuspend.Load()
	if err != nil {
		cfg = &dailysuspend.Config{Timezone: "America/Toronto", Slots: "06:00,12:00,17:00"}
	}
	cfg.ServerURL = a.cfg.ServerURL
	cfg.DeviceID = a.cfg.DeviceID
	cfg.Token = a.cfg.Token
	_ = dailysuspend.Save(cfg)
}

func (a *App) drawPNG(b []byte, full bool) error {
	img, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		return err
	}
	a.turns++
	wave := uint32(fb.WaveformGC16)
	if !full {
		wave = fb.WaveformGC16Fast
	}
	return a.fb.DrawImage(img, wave, full)
}

func drawText(img *image.Gray, x, y int, s string, scale int) {
	d := font.Drawer{Dst: img, Src: image.NewUniform(color.Gray{Y: 0}), Face: basicfont.Face7x13}
	d.Dot = fixed.P(x, y)
	if scale <= 1 {
		d.DrawString(s)
		return
	}
	// draw once; e-ink UI uses PNG screens for real type.
	d.DrawString(s)
}

func (a *App) openSettings(msg string) {
	a.settingsMsg = msg
	a.view = viewSettings
	a.drawSettings()
}

func (a *App) drawSettings() {
	img := image.NewGray(image.Rect(0, 0, a.w, a.h))
	draw.Draw(img, img.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	outline(img, image.Rect(36, 16, 256, 80))
	drawUIText(img, 56, 58, "← "+a.tr("back"), 22, true)
	drawUIText(img, 48, 140, a.tr("set_title"), 42, true)
	if a.settingsMsg != "" {
		drawUIText(img, 48, 176, clip(a.settingsMsg, 70), 22, false)
	}

	hits := []model.HitBox{{ID: "back", X: 36, Y: 16, W: 220, H: 64}}
	drawUIText(img, 50, 220, a.tr("set_server"), 28, true)
	if a.cfg.ServerURL != "" {
		drawUIText(img, 520, 220, clip(a.cfg.ServerURL, 40), 22, false)
	}
	fill(img, image.Rect(48, 248, 1356, 249), color.Gray{Y: 40})
	hits = append(hits, model.HitBox{ID: "server", X: 36, Y: 188, W: 1332, H: 80})

	drawUIText(img, 50, 310, a.tr("set_pair"), 28, true)
	fill(img, image.Rect(48, 338, 1356, 339), color.Gray{Y: 40})
	hits = append(hits, model.HitBox{ID: "pair", X: 36, Y: 278, W: 1332, H: 80})

	drawUIText(img, 50, 360, a.tr("set_font"), 28, true)
	selected := a.cfg.FontSize
	if selected != "small" && selected != "large" {
		selected = "medium"
	}
	for i, size := range []string{"small", "medium", "large"} {
		r := fontChipRect(i)
		label := a.tr("font_" + size)
		px := articleFontPx(size)
		if size == selected {
			fill(img, r, color.Gray{Y: 20})
			drawUICentered(img, r, label, px, false, color.Gray{Y: 255})
		} else {
			outline(img, r)
			drawUICentered(img, r, label, px, false, color.Gray{Y: 0})
		}
		hits = append(hits, model.HitBox{ID: "font:" + size, X: r.Min.X, Y: r.Min.Y, W: r.Dx(), H: r.Dy()})
	}
	drawUIText(img, 50, 524, a.tr("set_font_sample"), articleFontPx(selected), false)

	drawUIText(img, 50, 590, a.tr("set_version"), 28, true)
	drawUIText(img, 370, 590, clip(update.Version, 18), 22, false)
	serverVersion := a.home.ServerVersion
	if serverVersion == "" {
		serverVersion = "?"
	}
	drawUIText(img, 710, 590, a.tr("set_server_version"), 28, true)
	drawUIText(img, 1050, 590, clip(serverVersion, 18), 22, false)
	fill(img, image.Rect(48, 618, 1356, 619), color.Gray{Y: 40})

	labels := map[string]string{
		"check":           a.tr("set_check"),
		"install":         a.tr("set_install"),
		"suspend-install": a.tr("set_suspend_install"),
		"suspend-remove":  a.tr("set_suspend_remove"),
		"suspend-refresh": a.tr("set_suspend_refresh"),
		"poweroff":        a.tr("set_poweroff"),
		"book-install":    a.tr("set_book_install"),
		"cache":           a.tr("set_cache"),
		"save":            a.tr("set_save"),
		"exit":            a.tr("set_exit"),
	}
	values := map[string]string{
		"check": a.updateMsg,
	}
	if enabled, err := dailysuspend.AutomaticPowerOffEnabled(); err != nil {
		values["poweroff"] = a.tr("set_poweroff_unknown")
	} else if enabled {
		values["poweroff"] = a.tr("set_poweroff_on")
	} else {
		values["poweroff"] = a.tr("set_poweroff_off")
	}
	if a.available != nil {
		values["install"] = a.available.Tag
	}
	action := a.settingsActions()
	for i, id := range action {
		y := 680 + i*90
		if a.settingsSel == i+3 {
			fill(img, image.Rect(30, y-40, a.w-30, y+30), color.Gray{Y: 230})
		}
		drawUIText(img, 50, y, labels[id], 28, true)
		if values[id] != "" {
			drawUIText(img, 620, y, clip(values[id], 36), 22, false)
		}
		fill(img, image.Rect(48, y+28, 1356, y+29), color.Gray{Y: 40})
		hits = append(hits, model.HitBox{ID: id, X: 36, Y: y - 52, W: 1332, H: 80})
	}
	a.settingsHits = hits
	drawUIText(img, 48, a.h-40, a.tr("set_hold_hint"), 20, false)
	_ = a.fb.DrawImage(img, fb.WaveformGC16, true)
}

func (a *App) handleSettings(ctx context.Context, e input.Event) error {
	if a.view == viewKeyboard {
		return a.handleKeyboard(e)
	}
	switch e.Kind {
	case input.KeyHome:
		if a.cfg.Token != "" {
			a.leaveSettings(ctx)
			return nil
		}
	case input.KeyLeft:
		if a.settingsSel > 0 {
			a.settingsSel--
			a.drawSettings()
		}
	case input.KeyRight:
		if a.settingsSel+1 < len(a.settingRows()) {
			a.settingsSel++
			a.drawSettings()
		}
	case input.Confirm:
		rows := a.settingRows()
		if a.settingsSel >= len(rows) {
			a.settingsSel = len(rows) - 1
		}
		return a.activateSetting(ctx, rows[a.settingsSel])
	case input.Tap:
		if e.X >= 36 && e.Y >= 16 && e.X < 256 && e.Y < 80 {
			if a.cfg.Token != "" {
				a.leaveSettings(ctx)
			}
			return nil
		}
		for _, h := range a.settingsHits {
			if e.X < h.X || e.Y < h.Y || e.X >= h.X+h.W || e.Y >= h.Y+h.H {
				continue
			}
			return a.activateSetting(ctx, h.ID)
		}
	}
	return nil
}

func (a *App) activateSetting(ctx context.Context, id string) error {
	switch {
	case id == "back":
		if a.cfg.Token != "" {
			a.leaveSettings(ctx)
			return nil
		}
	case id == "server":
		a.beginEdit(0, a.cfg.ServerURL)
	case id == "pair":
		a.beginEdit(1, "")
	case id == "font" || strings.HasPrefix(id, "font:"):
		if strings.HasPrefix(id, "font:") {
			a.cfg.FontSize = strings.TrimPrefix(id, "font:")
		} else {
			switch a.cfg.FontSize {
			case "small":
				a.cfg.FontSize = "medium"
			case "medium":
				a.cfg.FontSize = "large"
			default:
				a.cfg.FontSize = "small"
			}
		}
		_ = config.Save(a.cfgPath, a.cfg)
		a.drawSettings()
	case id == "check":
		rel, err := update.Check(ctx)
		if err != nil {
			a.updateMsg = err.Error()
			a.available = nil
			a.settingsMsg = err.Error()
		} else if rel == nil {
			a.available = nil
			a.updateMsg = a.tr("set_up_to_date")
			a.settingsMsg = a.tr("set_up_to_date") + " (" + update.Version + ")"
		} else {
			a.available = rel
			a.updateMsg = a.tr("set_available") + " " + rel.Tag
			a.settingsMsg = a.updateMsg
		}
		a.drawSettings()
	case id == "install":
		if a.available == nil {
			if a.updateMsg == a.tr("set_up_to_date") {
				a.settingsMsg = a.tr("set_up_to_date") + " (" + update.Version + ")"
			} else {
				a.settingsMsg = a.tr("set_check_first")
			}
			a.drawSettings()
			return nil
		}
		path, err := update.Install(ctx, a.available)
		if err != nil {
			a.updateMsg = err.Error()
			a.drawSettings()
			return nil
		}
		return &update.RestartRequired{Path: path}
	case id == "suspend-refresh":
		return a.refreshSuspendScreen()
	case id == "suspend-install":
		if err := update.EnsureSuspend(ctx); err != nil {
			a.settingsMsg = err.Error()
			a.drawSettings()
			return nil
		}
		if err := dailysuspend.Install(); err != nil {
			a.settingsMsg = err.Error()
			a.drawSettings()
			return nil
		}
		a.settingsMsg = a.tr("set_suspend_installed")
		a.drawSettings()
	case id == "suspend-remove":
		if err := dailysuspend.Uninstall(); err != nil {
			a.settingsMsg = err.Error()
			a.drawSettings()
			return nil
		}
		a.settingsMsg = a.tr("set_suspend_removed")
		a.drawSettings()
	case id == "poweroff":
		enabled, err := dailysuspend.AutomaticPowerOffEnabled()
		if err == nil {
			err = dailysuspend.SetAutomaticPowerOff(!enabled)
		}
		if err != nil {
			a.settingsMsg = err.Error()
		} else if enabled {
			a.settingsMsg = a.tr("set_poweroff_disabled")
		} else {
			a.settingsMsg = a.tr("set_poweroff_enabled")
		}
		a.drawSettings()
	case id == "book-install":
		if err := update.EnsureLauncher(ctx); err != nil {
			a.settingsMsg = err.Error()
			a.drawSettings()
			return nil
		}
		if err := launcher.Install(); err != nil {
			a.settingsMsg = err.Error()
			a.drawSettings()
			return nil
		}
		a.settingsMsg = a.tr("set_book_installed")
		a.drawSettings()
	case id == "cache":
		a.edition = nil
		_ = a.cache.Clear()
		_, _ = cache.New(config.CacheDir())
		a.homePNG = nil
		a.settingsMsg = a.tr("set_cache_cleared")
		a.drawSettings()
	case id == "save":
		_ = config.Save(a.cfgPath, a.cfg)
		a.edition = nil
		a.client.Set(a.cfg.ServerURL, a.cfg.Token)
		a.reloadHome(ctx)
	case id == "exit":
		return context.Canceled
	}
	return nil
}

func (a *App) refreshSuspendScreen() error {
	a.settingsMsg = a.tr("set_suspend_refreshing")
	a.drawSettings()
	cfg, err := dailysuspend.Load()
	if err != nil {
		cfg = &dailysuspend.Config{}
	}
	if a.cfg.ServerURL != "" {
		cfg.ServerURL = a.cfg.ServerURL
	}
	if a.cfg.Token != "" {
		cfg.Token = a.cfg.Token
	}
	if cfg.ServerURL == "" || cfg.Token == "" {
		a.settingsMsg = a.tr("set_need_setup")
		a.drawSettings()
		return nil
	}
	hash, _, err := dailysuspend.FetchFresh(cfg)
	if err != nil {
		a.settingsMsg = err.Error()
		a.drawSettings()
		return nil
	}
	_ = dailysuspend.Report(cfg, map[string]any{
		"at": time.Now().UTC(), "slot": "manual", "result": "success", "stage": "download",
		"imageHash": hash, "agent_version": update.Version, "battery": battery.Percent(), "wifi": "up",
	})
	b, err := os.ReadFile(dailysuspend.ImagePath())
	if err != nil {
		a.settingsMsg = err.Error()
		a.drawSettings()
		return nil
	}
	a.view = viewSuspendPreview
	return a.drawPNG(b, true)
}

func (a *App) beginEdit(field int, value string) {
	if a.view != viewKeyboard {
		a.editReturn = a.view
	}
	a.editField = field
	a.editBuf = value
	a.view = viewKeyboard
	a.drawKeyboard()
}

func (a *App) leaveKeyboard() {
	if a.editReturn == viewOffline {
		a.view = viewOffline
		a.drawOffline()
		return
	}
	a.view = viewSettings
	a.drawSettings()
}

var keys = []string{
	"1234567890",
	"qwertyuiop",
	"asdfghjkl:",
	"zxcvbnm./-",
}

func (a *App) drawKeyboard() {
	img := image.NewGray(image.Rect(0, 0, a.w, a.h))
	draw.Draw(img, img.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	title := a.tr("set_server")
	if a.editField == 1 {
		title = a.tr("set_pair")
	}
	drawUIText(img, 40, 70, title, 32, true)
	drawUIText(img, 40, 130, clip(a.editBuf+"_", 60), 28, false)
	for r, row := range keys {
		for c, ch := range row {
			x := 40 + c*130
			y := 220 + r*140
			outline(img, image.Rect(x, y, x+120, y+120))
			drawUIText(img, x+45, y+75, string(ch), 28, true)
		}
	}
	outline(img, image.Rect(40, 800, 400, 900))
	drawUIText(img, 80, 865, a.tr("kb_backspace"), 28, true)
	outline(img, image.Rect(500, 800, 860, 900))
	drawUIText(img, 600, 865, a.tr("kb_done"), 28, true)
	outline(img, image.Rect(960, 800, 1320, 900))
	drawUIText(img, 1040, 865, a.tr("kb_cancel"), 28, true)
	_ = a.fb.DrawImage(img, fb.WaveformGC16, true)
}

func (a *App) handleKeyboard(e input.Event) error {
	switch e.Kind {
	case input.KeyHome:
		a.leaveKeyboard()
	case input.Tap:
		if e.Y >= 800 && e.Y <= 900 {
			switch {
			case e.X < 400:
				if a.editBuf != "" {
					a.editBuf = a.editBuf[:len(a.editBuf)-1]
					a.drawKeyboard()
				}
			case e.X < 860:
				return a.commitEdit()
			default:
				a.leaveKeyboard()
			}
			return nil
		}
		if e.Y >= 220 && e.Y < 220+4*140 {
			r := (e.Y - 220) / 140
			c := (e.X - 40) / 130
			if r >= 0 && r < len(keys) && c >= 0 && c < len(keys[r]) {
				a.editBuf += string(keys[r][c])
				a.drawKeyboard()
			}
		}
	}
	return nil
}

func (a *App) commitEdit() error {
	if a.editField == 0 {
		next := strings.TrimSpace(a.editBuf)
		changed := !sameServerURL(a.cfg.ServerURL, next)
		a.cfg.ServerURL = next
		if changed {
			a.forgetPairing()
			a.settingsMsg = a.tr("set_need_pair")
			a.editReturn = viewSettings
		} else {
			_ = config.Save(a.cfgPath, a.cfg)
			a.edition = nil
			a.client.Set(a.cfg.ServerURL, a.cfg.Token)
		}
	} else {
		id, tok, err := api.Pair(a.cfg.ServerURL, strings.TrimSpace(a.editBuf), "reMarkable 1", update.Version)
		if err != nil {
			a.settingsMsg = err.Error()
		} else {
			a.cfg.DeviceID = id
			a.cfg.Token = tok
			_ = config.Save(a.cfgPath, a.cfg)
			a.edition = nil
			a.client.Set(a.cfg.ServerURL, a.cfg.Token)
			a.syncSuspendAuth()
			a.settingsMsg = a.tr("set_paired")
		}
	}
	a.leaveKeyboard()
	return nil
}

func clip(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}

func fill(img *image.Gray, r image.Rectangle, c color.Color) {
	draw.Draw(img, r, image.NewUniform(c), image.Point{}, draw.Src)
}

func outline(img *image.Gray, r image.Rectangle) {
	fill(img, image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+3), color.Black)
	fill(img, image.Rect(r.Min.X, r.Max.Y-3, r.Max.X, r.Max.Y), color.Black)
	fill(img, image.Rect(r.Min.X, r.Min.Y, r.Min.X+3, r.Max.Y), color.Black)
	fill(img, image.Rect(r.Max.X-3, r.Min.Y, r.Max.X, r.Max.Y), color.Black)
}

func drawScaled(dst *image.Gray, x, y int, s string, scale int) {
	for i, ch := range s {
		drawGlyph(dst, x+i*7*scale, y, byte(ch), scale)
	}
}

func drawGlyph(dst *image.Gray, x, y int, ch byte, scale int) {
	d := font.Drawer{Face: basicfont.Face7x13}
	_ = d
	// Render via the basic font into a tiny mask by sampling Face7x13 metrics through DrawString on a temp image.
	tmp := image.NewGray(image.Rect(0, 0, 8, 14))
	dr := font.Drawer{Dst: tmp, Src: image.NewUniform(color.Black), Face: basicfont.Face7x13}
	dr.Dot = fixed.P(0, 13)
	dr.DrawString(string(ch))
	for gy := 0; gy < 13; gy++ {
		for gx := 0; gx < 7; gx++ {
			if tmp.GrayAt(gx, gy).Y < 128 {
				fill(dst, image.Rect(x+gx*scale, y-13*scale+gy*scale, x+(gx+1)*scale, y-13*scale+(gy+1)*scale), color.Black)
			}
		}
	}
}
