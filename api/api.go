// Package api serves the browser UI, preview images and tablet endpoints.
package api

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"news-reader/app"
	"news-reader/auth"
	"news-reader/extract"
	"news-reader/feeds"
	"news-reader/i18n"
	"news-reader/model"
	"news-reader/render"
	"news-reader/sports"
	"news-reader/store"
	"news-reader/weather"
)

// Server is the HTTP API.
type Server struct {
	App     *app.App
	Auth    *auth.Service
	Feeds   *feeds.Poller
	Extract *extract.Service
	Static  string
	Version string

	refreshMu sync.Mutex
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func readJSON(r *http.Request, v any) error {
	defer r.Body.Close()
	return json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(v)
}

// Handler returns the root mux.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]string{"status": "ok", "version": s.Version})
	})
	mux.HandleFunc("POST /api/login", s.login)
	mux.HandleFunc("POST /api/logout", s.logout)
	mux.HandleFunc("GET /api/me", s.Auth.RequireUser(s.me))

	mux.HandleFunc("GET /api/categories", s.Auth.RequireUser(s.categories))
	mux.HandleFunc("GET /api/category-icons", s.Auth.RequireUser(s.categoryIcons))
	mux.HandleFunc("POST /api/categories", s.Auth.RequireUser(s.addCategory))
	mux.HandleFunc("PATCH /api/categories/{id}", s.Auth.RequireUser(s.patchCategory))
	mux.HandleFunc("DELETE /api/categories/{id}", s.Auth.RequireUser(s.deleteCategory))
	mux.HandleFunc("PATCH /api/home-pins", s.Auth.RequireUser(s.patchHomePin))
	mux.HandleFunc("GET /api/feeds", s.Auth.RequireUser(s.listFeeds))
	mux.HandleFunc("POST /api/feeds", s.Auth.RequireUser(s.addFeed))
	mux.HandleFunc("PATCH /api/feeds/{id}", s.Auth.RequireUser(s.patchFeed))
	mux.HandleFunc("DELETE /api/feeds/{id}", s.Auth.RequireUser(s.deleteFeed))
	mux.HandleFunc("POST /api/feeds/poll", s.Auth.RequireUser(s.pollFeeds))

	mux.HandleFunc("GET /api/articles", s.Auth.RequireUser(s.listArticles))
	mux.HandleFunc("GET /api/articles/{id}", s.Auth.RequireUser(s.getArticle))
	mux.HandleFunc("GET /api/articles/{id}/image", s.Auth.RequireUserOrDevice(s.articleImage))
	mux.HandleFunc("PATCH /api/articles/{id}", s.Auth.RequireUser(s.patchArticle))
	mux.HandleFunc("POST /api/articles/{id}/retry", s.Auth.RequireUser(s.retryArticle))

	mux.HandleFunc("GET /api/settings", s.Auth.RequireUser(s.getSettings))
	mux.HandleFunc("PUT /api/settings", s.Auth.RequireUser(s.putSettings))

	mux.HandleFunc("GET /api/devices", s.Auth.RequireUser(s.listDevices))
	mux.HandleFunc("POST /api/devices/register", s.Auth.RequireUser(s.registerDevice))
	mux.HandleFunc("PATCH /api/devices/{id}", s.Auth.RequireUser(s.patchDevice))
	mux.HandleFunc("POST /api/devices/{id}/revoke", s.Auth.RequireUser(s.revokeDevice))
	mux.HandleFunc("GET /api/logs", s.Auth.RequireUser(s.listLogs))

	mux.HandleFunc("GET /preview/suspend.png", s.Auth.RequireUser(s.previewSuspend))
	mux.HandleFunc("GET /preview/home.png", s.Auth.RequireUser(s.previewHome))
	mux.HandleFunc("GET /preview/weather.png", s.Auth.RequireUser(s.previewWeather))
	mux.HandleFunc("GET /preview/weather", s.Auth.RequireUser(s.previewWeatherJSON))
	mux.HandleFunc("GET /preview/more.png", s.Auth.RequireUser(s.previewMore))
	mux.HandleFunc("GET /preview/more", s.Auth.RequireUser(s.previewMoreJSON))
	mux.HandleFunc("GET /preview/settings.png", s.Auth.RequireUser(s.previewSettings))
	mux.HandleFunc("GET /preview/settings", s.Auth.RequireUser(s.previewSettingsJSON))
	mux.HandleFunc("GET /preview/article.png", s.Auth.RequireUser(s.previewArticle))
	mux.HandleFunc("GET /preview/home", s.Auth.RequireUser(s.previewHomeJSON))
	mux.HandleFunc("GET /preview/article", s.Auth.RequireUser(s.previewArticleJSON))
	mux.HandleFunc("GET /preview/team", s.Auth.RequireUser(s.teamScreen))

	mux.HandleFunc("POST /api/device/pair", s.pairDevice)
	mux.HandleFunc("POST /api/device/report", s.Auth.RequireDevice(s.reportDevice))
	mux.HandleFunc("GET /suspend.png", s.Auth.RequireDevice(s.deviceSuspend))

	mux.HandleFunc("GET /eink/home", s.Auth.RequireDevice(s.einkHome))
	mux.HandleFunc("GET /eink/home/screen", s.Auth.RequireDevice(s.einkHomeScreen))
	mux.HandleFunc("GET /eink/category/{id}", s.Auth.RequireDevice(s.einkHome))
	mux.HandleFunc("GET /eink/category/{id}/screen", s.Auth.RequireDevice(s.einkHomeScreen))
	mux.HandleFunc("GET /eink/weather/screen", s.Auth.RequireDevice(s.einkWeather))
	mux.HandleFunc("GET /eink/weather", s.Auth.RequireDevice(s.previewWeatherJSON))
	mux.HandleFunc("GET /eink/sports", s.Auth.RequireDevice(s.einkSports))
	mux.HandleFunc("GET /eink/more", s.Auth.RequireDevice(s.previewMoreJSON))
	mux.HandleFunc("GET /eink/more/screen", s.Auth.RequireDevice(s.einkMoreScreen))
	mux.HandleFunc("PUT /eink/home-pins", s.Auth.RequireDevice(s.patchHomePin))
	mux.HandleFunc("POST /eink/refresh", s.Auth.RequireDevice(s.einkRefresh))
	mux.HandleFunc("GET /eink/teams/{id}", s.Auth.RequireDevice(s.teamScreen))
	mux.HandleFunc("GET /eink/articles/{id}/pages", s.Auth.RequireDevice(s.einkArticlePages))
	mux.HandleFunc("GET /eink/articles/{id}/pages/{n}", s.Auth.RequireDevice(s.einkArticlePage))
	mux.HandleFunc("PUT /eink/articles/{id}/read", s.Auth.RequireDevice(s.einkRead))

	fs := http.FileServer(http.Dir(s.Static))
	mux.Handle("GET /style.css", fs)
	mux.Handle("GET /app.js", fs)
	mux.Handle("GET /favicon.ico", fs)
	mux.Handle("GET /daily-reader.png", fs)
	mux.Handle("GET /assets/", http.StripPrefix("/assets/", http.FileServer(http.FS(render.Assets()))))
	mux.HandleFunc("GET /{$}", s.index)
	mux.HandleFunc("GET /preview", s.index)
	mux.HandleFunc("GET /feeds", s.index)
	mux.HandleFunc("GET /articles", s.index)
	mux.HandleFunc("GET /settings", s.index)
	mux.HandleFunc("GET /devices", s.index)
	mux.HandleFunc("GET /logs", s.index)
	return logReq(mux)
}

func logReq(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		if !strings.HasPrefix(r.URL.Path, "/preview/") && r.URL.Path != "/healthz" {
			fmt.Printf("%s %s %s\n", r.Method, r.URL.Path, time.Since(start).Truncate(time.Millisecond))
		}
	})
}

func (s *Server) index(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, filepath.Join(s.Static, "index.html"))
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var body struct{ Username, Password string }
	if err := readJSON(r, &body); err != nil {
		writeErr(w, 400, "invalid json")
		return
	}
	if err := s.Auth.Login(w, body.Username, body.Password); err != nil {
		writeErr(w, 401, "invalid credentials")
		return
	}
	writeJSON(w, 200, map[string]string{"username": body.Username})
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	s.Auth.Logout(w, r)
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, map[string]string{"username": s.Auth.User(r)})
}

func (s *Server) categories(w http.ResponseWriter, r *http.Request) {
	cats, err := s.App.Store.ListCategories()
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	if cats == nil {
		cats = []model.Category{}
	}
	writeJSON(w, 200, cats)
}

func (s *Server) addCategory(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name string `json:"name"`
		Icon string `json:"icon"`
	}
	if err := readJSON(r, &body); err != nil {
		writeErr(w, 400, "invalid json")
		return
	}
	cat, err := s.App.Store.AddCategoryWithIcon(body.Name, body.Icon)
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	s.App.Invalidate()
	writeJSON(w, 200, cat)
}

func (s *Server) categoryIcons(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, model.CategoryIcons)
}

func (s *Server) patchCategory(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Icon string `json:"icon"`
	}
	if err := readJSON(r, &body); err != nil {
		writeErr(w, 400, "invalid json")
		return
	}
	if err := s.App.Store.SetCategoryIcon(pathID(r), body.Icon); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	s.App.Invalidate()
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (s *Server) deleteCategory(w http.ResponseWriter, r *http.Request) {
	if err := s.App.Store.DeleteCategory(pathID(r)); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	s.App.Invalidate()
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (s *Server) patchHomePin(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Slug   string `json:"slug"`
		Pinned *bool  `json:"pinned"`
	}
	if err := readJSON(r, &body); err != nil || strings.TrimSpace(body.Slug) == "" || body.Pinned == nil {
		writeErr(w, 400, "slug and pinned required")
		return
	}
	home, err := s.App.Store.SetHomePin(body.Slug, *body.Pinned)
	if err != nil {
		status := 400
		if strings.Contains(err.Error(), "limit") {
			status = 409
		}
		writeErr(w, status, err.Error())
		return
	}
	s.App.Invalidate()
	writeJSON(w, 200, map[string]any{"ok": true, "homeCategories": home})
}

func (s *Server) listFeeds(w http.ResponseWriter, r *http.Request) {
	feeds, err := s.App.Store.ListFeeds()
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	if feeds == nil {
		feeds = []model.Feed{}
	}
	writeJSON(w, 200, feeds)
}

func (s *Server) addFeed(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Importance *int   `json:"importance"`
		URL        string `json:"url"`
		Title      string `json:"title"`
		CategoryID int64  `json:"categoryId"`
	}
	if err := readJSON(r, &body); err != nil || body.URL == "" {
		writeErr(w, 400, "url required")
		return
	}
	if body.CategoryID == 0 {
		cats, _ := s.App.Store.ListCategories()
		if len(cats) > 0 {
			body.CategoryID = cats[0].ID
		}
	}
	if body.Title == "" {
		body.Title = body.URL
	}
	importance := 5
	if body.Importance != nil {
		importance = *body.Importance
	}
	if importance < 1 || importance > 10 {
		writeErr(w, 400, "importance must be between 1 and 10")
		return
	}
	f, err := s.App.Store.AddFeed(body.CategoryID, body.Title, body.URL, importance)
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	go func() {
		_, _ = s.Feeds.PollOne(context.Background(), f)
		s.Extract.RunPending(context.Background(), 20)
		s.App.Invalidate()
	}()
	writeJSON(w, 200, f)
}

func pathID(r *http.Request) int64 {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return id
}

func (s *Server) patchFeed(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Importance *int   `json:"importance"`
		CategoryID int64  `json:"categoryId"`
		Title      string `json:"title"`
		Enabled    *bool  `json:"enabled"`
	}
	if err := readJSON(r, &body); err != nil {
		writeErr(w, 400, "invalid json")
		return
	}
	feeds, _ := s.App.Store.ListFeeds()
	var cur model.Feed
	for _, f := range feeds {
		if f.ID == pathID(r) {
			cur = f
		}
	}
	if cur.ID == 0 {
		writeErr(w, 404, "feed not found")
		return
	}
	if body.CategoryID == 0 {
		body.CategoryID = cur.CategoryID
	}
	if body.Title == "" {
		body.Title = cur.Title
	}
	en := cur.Enabled
	if body.Enabled != nil {
		en = *body.Enabled
	}
	importance := cur.Importance
	if body.Importance != nil {
		importance = *body.Importance
	}
	if importance < 1 || importance > 10 {
		writeErr(w, 400, "importance must be between 1 and 10")
		return
	}
	if err := s.App.Store.UpdateFeed(cur.ID, body.CategoryID, body.Title, en, importance); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	s.App.Invalidate()
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (s *Server) deleteFeed(w http.ResponseWriter, r *http.Request) {
	if err := s.App.Store.DeleteFeed(pathID(r)); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (s *Server) pollFeeds(w http.ResponseWriter, r *http.Request) {
	n, err := s.refreshNews(r.Context())
	msg := ""
	if err != nil {
		msg = err.Error()
	}
	writeJSON(w, 200, map[string]any{"added": n, "error": msg})
}

func (s *Server) einkRefresh(w http.ResponseWriter, r *http.Request) {
	s.noteDevice(r)
	n, err := s.refreshNews(r.Context())
	msg := ""
	if err != nil {
		msg = err.Error()
	}
	writeJSON(w, 200, map[string]any{"added": n, "error": msg})
}

func (s *Server) refreshNews(ctx context.Context) (int, error) {
	s.refreshMu.Lock()
	defer s.refreshMu.Unlock()
	n, err := s.Feeds.PollAll(ctx)
	s.Extract.RunPending(ctx, 80)
	_ = s.App.Sports.Refresh()
	s.App.Weather.Invalidate()
	s.App.Invalidate()
	return n, err
}

func (s *Server) listArticles(w http.ResponseWriter, r *http.Request) {
	cat, _ := strconv.ParseInt(r.URL.Query().Get("category"), 10, 64)
	arts, err := s.App.Store.ListArticles(cat, r.URL.Query().Get("unread") == "1", 150)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	if arts == nil {
		arts = []model.Article{}
	}
	for i := range arts {
		arts[i].ContentHTML = ""
		arts[i].ContentText = ""
	}
	writeJSON(w, 200, arts)
}

func (s *Server) getArticle(w http.ResponseWriter, r *http.Request) {
	a, err := s.App.Store.GetArticle(pathID(r))
	if err != nil {
		writeErr(w, 404, "not found")
		return
	}
	writeJSON(w, 200, a)
}

func (s *Server) articleImage(w http.ResponseWriter, r *http.Request) {
	a, err := s.App.Store.GetArticle(pathID(r))
	if err != nil || a.ImagePath == "" {
		http.NotFound(w, r)
		return
	}
	http.ServeFile(w, r, a.ImagePath)
}

func (s *Server) patchArticle(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Hide   *bool `json:"homepageHide"`
		Unread *bool `json:"unread"`
	}
	if err := readJSON(r, &body); err != nil {
		writeErr(w, 400, "invalid json")
		return
	}
	if err := s.App.Store.SetArticleFlags(pathID(r), body.Hide, body.Unread); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	s.App.Invalidate()
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (s *Server) retryArticle(w http.ResponseWriter, r *http.Request) {
	id := pathID(r)
	_ = s.App.Store.RetryExtract(id)
	a, err := s.App.Store.GetArticle(id)
	if err != nil {
		writeErr(w, 404, "not found")
		return
	}
	go func() { _ = s.Extract.Extract(context.Background(), a) }()
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (s *Server) getSettings(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, s.App.Store.LoadSettings())
}

func (s *Server) putSettings(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		writeErr(w, 400, "invalid json")
		return
	}
	var st model.Settings
	if err := json.Unmarshal(raw, &st); err != nil {
		writeErr(w, 400, "invalid json")
		return
	}
	prev := s.App.Store.LoadSettings()
	var flags struct {
		QuotesEnabled *bool `json:"quotesEnabled"`
	}
	_ = json.Unmarshal(raw, &flags)
	if flags.QuotesEnabled == nil {
		st.QuotesEnabled = prev.QuotesEnabled
	}
	if strings.TrimSpace(st.Language) == "" {
		st.Language = prev.Language
	}
	st.Language = i18n.Norm(st.Language)
	if strings.TrimSpace(st.WeatherLabel) == "" {
		st.WeatherLabel = prev.WeatherLabel
	}
	if strings.TrimSpace(st.Timezone) == "" {
		st.Timezone = prev.Timezone
	}
	if strings.TrimSpace(st.FontSize) == "" {
		st.FontSize = prev.FontSize
	}
	if st.SuspendSlots == nil {
		st.SuspendSlots = prev.SuspendSlots
	}
	if st.Quotes == nil {
		st.Quotes = prev.Quotes
	}
	if st.DashboardBands == nil {
		st.DashboardBands = prev.DashboardBands
	}
	if st.HomeCategories == nil {
		st.HomeCategories = prev.HomeCategories
	}
	cats, _ := s.App.Store.ListCategories()
	st.HomeCategories = store.NormalizeHomeCategories(st.HomeCategories, cats)
	if st.CalendarURLs == nil {
		st.CalendarURLs = prev.CalendarURLs
	}
	if _, err := time.LoadLocation(st.Timezone); err != nil {
		writeErr(w, 400, "unknown timezone")
		return
	}
	labelChanged := !strings.EqualFold(strings.TrimSpace(st.WeatherLabel), strings.TrimSpace(prev.WeatherLabel))
	if labelChanged || (prev.WeatherLat == 0 && prev.WeatherLon == 0) {
		place, err := weather.Geocode(st.WeatherLabel, st.Language)
		if err != nil {
			writeErr(w, 400, "could not find coordinates for "+st.WeatherLabel+": "+err.Error())
			return
		}
		st.WeatherLat = place.Latitude
		st.WeatherLon = place.Longitude
	} else {
		st.WeatherLat = prev.WeatherLat
		st.WeatherLon = prev.WeatherLon
	}
	if err := s.App.Store.SaveSettings(st); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	if st.FavoriteTeams != nil {
		_ = s.App.Store.ReplaceTeams(st.FavoriteTeams)
		s.App.Sports.Invalidate()
	}
	s.App.Invalidate()
	writeJSON(w, 200, s.App.Store.LoadSettings())
}

func (s *Server) listDevices(w http.ResponseWriter, r *http.Request) {
	devs, err := s.App.Store.ListDevices()
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	if devs == nil {
		devs = []model.Device{}
	}
	writeJSON(w, 200, devs)
}

func pairCode() string {
	n, _ := rand.Int(rand.Reader, big.NewInt(1000000))
	return fmt.Sprintf("%06d", n.Int64())
}

func (s *Server) registerDevice(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name string `json:"name"`
	}
	_ = readJSON(r, &body)
	id, err := s.App.Store.CreatePendingDevice(body.Name)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	code := pairCode()
	ttl := time.Duration(s.App.Cfg.PairCodeTTLMinutes) * time.Minute
	if err := s.App.Store.PutPairCode(id, code, ttl); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	_ = s.App.Store.InsertLog(model.DeviceLog{DeviceID: id, Slot: "pair", Result: "success", Stage: "register", Detail: "pairing code issued"})
	writeJSON(w, 200, map[string]any{
		"deviceId":   id,
		"code":       code,
		"expiresIn":  int(ttl.Seconds()),
		"serverHint": "http://<this-pc>:8099",
	})
}

func (s *Server) patchDevice(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name string `json:"name"`
	}
	if err := readJSON(r, &body); err != nil || body.Name == "" {
		writeErr(w, 400, "name required")
		return
	}
	if err := s.App.Store.RenameDevice(r.PathValue("id"), body.Name); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (s *Server) revokeDevice(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.App.Store.RevokeDevice(id); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	_ = s.App.Store.InsertLog(model.DeviceLog{DeviceID: id, Slot: "pair", Result: "success", Stage: "revoke"})
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (s *Server) listLogs(w http.ResponseWriter, r *http.Request) {
	logs, err := s.App.Store.ListLogs(r.URL.Query().Get("device"), r.URL.Query().Get("result"), 200)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	if logs == nil {
		logs = []model.DeviceLog{}
	}
	writeJSON(w, 200, logs)
}

func png(w http.ResponseWriter, b []byte, hash string) {
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-store")
	if hash != "" {
		w.Header().Set("ETag", `"`+hash+`"`)
	}
	_, _ = w.Write(b)
}

func (s *Server) previewSuspend(w http.ResponseWriter, r *http.Request) {
	b, h, err := s.App.SuspendImage()
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	png(w, b, h)
}

func queryPage(r *http.Request) int {
	n, _ := strconv.Atoi(r.URL.Query().Get("page"))
	return n
}

func (s *Server) noteDevice(r *http.Request) {
	dev, ok := s.Auth.Device(r)
	if !ok {
		return
	}
	var batt *int
	if raw := strings.TrimSpace(r.URL.Query().Get("battery")); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n >= 0 && n <= 100 {
			batt = &n
		}
	}
	s.App.Store.TouchDevice(dev.ID, batt)
}

func (s *Server) previewHome(w http.ResponseWriter, r *http.Request) {
	s.noteDevice(r)
	cat := r.URL.Query().Get("category")
	if id := r.PathValue("id"); id != "" {
		cat = id
	}
	b, _, err := s.App.HomePNG(cat, queryPage(r))
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	png(w, b, "")
}

func (s *Server) previewHomeJSON(w http.ResponseWriter, r *http.Request) {
	hp, _, err := s.App.Home(r.URL.Query().Get("category"), queryPage(r))
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, hp)
}

func (s *Server) previewWeather(w http.ResponseWriter, r *http.Request) {
	s.noteDevice(r)
	png(w, s.App.WeatherPNG(), "")
}

func (s *Server) previewWeatherJSON(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, map[string]any{"hits": render.WeatherHits()})
}

func (s *Server) previewMore(w http.ResponseWriter, r *http.Request) {
	png(w, s.App.MorePNG(), "")
}

func (s *Server) previewMoreJSON(w http.ResponseWriter, r *http.Request) {
	items := s.App.MoreItems()
	writeJSON(w, 200, map[string]any{"hits": render.MoreHits(items), "categories": items})
}

func (s *Server) previewSettings(w http.ResponseWriter, r *http.Request) {
	png(w, s.App.SettingsPreviewPNG(r.URL.Query().Get("font")), "")
}

func (s *Server) previewSettingsJSON(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, map[string]any{"hits": render.SettingsHits(true)})
}

func (s *Server) einkMoreScreen(w http.ResponseWriter, r *http.Request) {
	s.previewMore(w, r)
}

func (s *Server) teamScreen(w http.ResponseWriter, r *http.Request) {
	id := pathID(r)
	if id == 0 {
		id, _ = strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)
	}
	screen, err := s.App.TeamScreen(id)
	if errors.Is(err, sql.ErrNoRows) {
		writeErr(w, 404, "team not found")
		return
	}
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, 200, screen)
}

func (s *Server) previewArticle(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	b, _, _, err := s.App.ArticlePNG(id, page, r.URL.Query().Get("font"))
	if err != nil {
		writeErr(w, 404, "article not found")
		return
	}
	png(w, b, "")
}

func (s *Server) previewArticleJSON(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)
	_, n, art, err := s.App.ArticlePNG(id, 0, r.URL.Query().Get("font"))
	if err != nil {
		writeErr(w, 404, "article not found")
		return
	}
	writeJSON(w, 200, map[string]any{
		"id": art.ID, "title": art.Title, "count": n, "hits": render.ArticleHits(),
		"language": i18n.Norm(s.App.Store.LoadSettings().Language),
	})
}

func (s *Server) pairDevice(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Code         string `json:"code"`
		Name         string `json:"name"`
		Model        string `json:"model"`
		Firmware     string `json:"firmware"`
		AgentVersion string `json:"agent_version"`
	}
	if err := readJSON(r, &body); err != nil || body.Code == "" {
		writeErr(w, 400, "code required")
		return
	}
	id, err := s.App.Store.ConsumePairCode(strings.TrimSpace(body.Code))
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	tok, err := storeToken()
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	if err := s.App.Store.CompletePair(id, store.HashSecret(tok), body.Name, body.Model, body.Firmware, body.AgentVersion); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	_ = s.App.Store.InsertLog(model.DeviceLog{DeviceID: id, Slot: "pair", Result: "success", Stage: "pair"})
	writeJSON(w, 200, map[string]string{"device_id": id, "token": tok})
}

func storeToken() (string, error) {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", b), nil
}

func (s *Server) reportDevice(w http.ResponseWriter, r *http.Request) {
	dev, _ := s.Auth.Device(r)
	var body model.DeviceLog
	if err := readJSON(r, &body); err != nil {
		writeErr(w, 400, "invalid json")
		return
	}
	body.DeviceID = dev.ID
	if err := s.App.Store.InsertLog(body); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (s *Server) deviceSuspend(w http.ResponseWriter, r *http.Request) {
	if r.URL.Query().Get("force") == "1" {
		s.App.Invalidate()
	}
	b, h, err := s.App.SuspendImage()
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	if match := r.Header.Get("If-None-Match"); match != "" && strings.Contains(match, h) {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	png(w, b, h)
}

func (s *Server) einkHome(w http.ResponseWriter, r *http.Request) {
	s.noteDevice(r)
	cat := r.URL.Query().Get("category")
	if id := r.PathValue("id"); id != "" {
		cat = id
	}
	if r.URL.Query().Get("screen") == "1" {
		var ids []int64
		for _, raw := range r.URL.Query()["story"] {
			id, err := strconv.ParseInt(raw, 10, 64)
			if err != nil || id <= 0 || len(ids) >= 80 {
				writeErr(w, 400, "invalid edition")
				return
			}
			ids = append(ids, id)
		}
		b, hp, err := s.App.EditionPNG(cat, queryPage(r), ids)
		if err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		hp.Screen = b
		hp.ServerVersion = s.Version
		writeJSON(w, 200, hp)
		return
	}
	hp, _, err := s.App.Home(cat, queryPage(r))
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	hp.ServerVersion = s.Version
	writeJSON(w, 200, hp)
}

func (s *Server) einkHomeScreen(w http.ResponseWriter, r *http.Request) {
	s.previewHome(w, r)
}

func (s *Server) einkWeather(w http.ResponseWriter, r *http.Request) {
	s.noteDevice(r)
	png(w, s.App.WeatherPNG(), "")
}

func (s *Server) einkSports(w http.ResponseWriter, r *http.Request) {
	st := s.App.Store.LoadSettings()
	_ = s.App.Sports.Refresh()
	teams, _ := s.App.Store.ListTeams()
	games, _ := s.App.Store.ListGames()
	writeJSON(w, 200, map[string]any{
		"chip":  sports.Featured(teams, games, st.Timezone, st.Language),
		"teams": teams,
		"games": games,
	})
}

func (s *Server) einkArticlePages(w http.ResponseWriter, r *http.Request) {
	id := pathID(r)
	_, n, art, err := s.App.ArticlePNG(id, 0, r.URL.Query().Get("font"))
	if err != nil {
		writeErr(w, 404, "not found")
		return
	}
	writeJSON(w, 200, map[string]any{
		"count": n, "title": art.Title, "id": art.ID,
		"hits":     render.ArticleHits(),
		"language": i18n.Norm(s.App.Store.LoadSettings().Language),
	})
}

func (s *Server) einkArticlePage(w http.ResponseWriter, r *http.Request) {
	id := pathID(r)
	n, _ := strconv.Atoi(r.PathValue("n"))
	b, _, _, err := s.App.ArticlePNG(id, n, r.URL.Query().Get("font"))
	if err != nil {
		writeErr(w, 404, "not found")
		return
	}
	png(w, b, "")
}

func (s *Server) einkRead(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Page   int  `json:"page"`
		Unread bool `json:"unread"`
	}
	_ = readJSON(r, &body)
	if err := s.App.Store.SetReadPage(pathID(r), body.Page, body.Unread); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}
