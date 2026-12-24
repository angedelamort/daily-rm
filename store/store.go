package store

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"time"
	"unicode"

	"golang.org/x/text/unicode/norm"

	"news-reader/i18n"
	"news-reader/model"
)

// Store is the SQLite-backed persistence layer.
type Store struct {
	db *sql.DB
}

// New wraps an open database.
func New(db *sql.DB) *Store { return &Store{db: db} }

func (s *Store) DB() *sql.DB { return s.db }

func nowUnix() int64 { return time.Now().Unix() }

func unixTime(v int64) *time.Time {
	if v <= 0 {
		return nil
	}
	t := time.Unix(v, 0).UTC()
	return &t
}

func hashToken(tok string) string {
	sum := sha256.Sum256([]byte(tok))
	return hex.EncodeToString(sum[:])
}

func randomHex(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// HashSecret returns a hex SHA-256 of a token or pairing code.
func HashSecret(v string) string { return hashToken(v) }

// RandomToken returns a URL-safe random hex token.
func RandomToken(nBytes int) (string, error) { return randomHex(nBytes) }

func (s *Store) GetSetting(key, fallback string) string {
	var v string
	err := s.db.QueryRow(`SELECT value FROM settings WHERE key = ?`, key).Scan(&v)
	if err != nil || v == "" {
		return fallback
	}
	return v
}

func (s *Store) SetSetting(key, value string) error {
	_, err := s.db.Exec(`INSERT INTO settings(key, value) VALUES(?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value`, key, value)
	return err
}

func splitCSV(v string) []string {
	if strings.TrimSpace(v) == "" {
		return nil
	}
	parts := strings.Split(v, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func quotesEnabledValue(on bool) string {
	if on {
		return "1"
	}
	return "0"
}

func splitLines(v string) []string {
	if strings.TrimSpace(v) == "" {
		return nil
	}
	var out []string
	for _, line := range strings.Split(v, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			out = append(out, line)
		}
	}
	return out
}

// DefaultSettings fills first-run dashboard values.
func DefaultSettings() model.Settings {
	return model.Settings{
		Language:       i18n.Default,
		WeatherLat:     45.50,
		WeatherLon:     -73.57,
		WeatherLabel:   "Montréal",
		Timezone:       "America/Toronto",
		SuspendSlots:   []string{"06:00", "12:00", "17:00"},
		Quotes:         []string{"Small, consistent steps lead to big results."},
		QuotesEnabled:  true,
		DashboardBands: []string{"header", "now", "dayparts", "forecast", "agenda", "quote", "footer"},
		FontSize:       "medium",
		HomeCategories: []string{"top", "technology", "science", "gaming", "sports", "world", "business", "more"},
	}
}

// LoadSettings reads dashboard configuration.
func (s *Store) LoadSettings() model.Settings {
	d := DefaultSettings()
	var lat, lon float64
	fmt.Sscanf(s.GetSetting("weather_lat", fmt.Sprintf("%g", d.WeatherLat)), "%f", &lat)
	fmt.Sscanf(s.GetSetting("weather_lon", fmt.Sprintf("%g", d.WeatherLon)), "%f", &lon)
	if lat == 0 && lon == 0 {
		lat, lon = d.WeatherLat, d.WeatherLon
	}
	st := model.Settings{
		Language:       i18n.Norm(s.GetSetting("language", d.Language)),
		WeatherLat:     lat,
		WeatherLon:     lon,
		WeatherLabel:   s.GetSetting("weather_label", d.WeatherLabel),
		Timezone:       s.GetSetting("timezone", d.Timezone),
		SuspendSlots:   splitCSV(s.GetSetting("suspend_slots", strings.Join(d.SuspendSlots, ","))),
		CalendarURLs:   splitLines(s.GetSetting("calendar_urls", "")),
		Quotes:         splitLines(s.GetSetting("quotes", strings.Join(d.Quotes, "\n"))),
		QuotesEnabled:  s.GetSetting("quotes_enabled", "1") != "0",
		DashboardBands: splitCSV(s.GetSetting("dashboard_bands", strings.Join(d.DashboardBands, ","))),
		FontSize:       s.GetSetting("font_size", d.FontSize),
		HomeCategories: splitCSV(s.GetSetting("home_categories", strings.Join(d.HomeCategories, ","))),
	}
	if len(st.SuspendSlots) == 0 {
		st.SuspendSlots = d.SuspendSlots
	}
	if len(st.Quotes) == 0 {
		st.Quotes = d.Quotes
	}
	if len(st.HomeCategories) == 0 {
		st.HomeCategories = d.HomeCategories
	}
	st.HomeCategories = NormalizeHomeCategories(st.HomeCategories, mustCats(s))
	teams, _ := s.ListTeams()
	st.FavoriteTeams = teams
	return st
}

// SaveSettings writes dashboard configuration.
func (s *Store) SaveSettings(st model.Settings) error {
	pairs := map[string]string{
		"language":        i18n.Norm(st.Language),
		"weather_lat":     fmt.Sprintf("%g", st.WeatherLat),
		"weather_lon":     fmt.Sprintf("%g", st.WeatherLon),
		"weather_label":   st.WeatherLabel,
		"timezone":        st.Timezone,
		"suspend_slots":   strings.Join(st.SuspendSlots, ","),
		"calendar_urls":   strings.Join(st.CalendarURLs, "\n"),
		"quotes":          strings.Join(st.Quotes, "\n"),
		"quotes_enabled":  quotesEnabledValue(st.QuotesEnabled),
		"dashboard_bands": strings.Join(st.DashboardBands, ","),
		"font_size":       st.FontSize,
		"home_categories": strings.Join(NormalizeHomeCategories(st.HomeCategories, mustCats(s)), ","),
	}
	for k, v := range pairs {
		if err := s.SetSetting(k, v); err != nil {
			return err
		}
	}
	return nil
}

// Seed inserts default categories, quotes and a Canadiens favorite.
func (s *Store) Seed() error {
	cats := []struct {
		name, slug string
		sort       int
	}{
		{"World", "world", 1},
		{"Technology", "technology", 2},
		{"Science", "science", 3},
		{"Gaming", "gaming", 4},
		{"Sports", "sports", 5},
		{"Business", "business", 6},
		{"Environment", "environment", 7},
	}
	for _, c := range cats {
		if _, err := s.db.Exec(`INSERT OR IGNORE INTO categories(name, slug, sort, builtin) VALUES(?,?,?,1)`, c.name, c.slug, c.sort); err != nil {
			return err
		}
	}
	if _, err := s.db.Exec(`UPDATE categories SET builtin = 1 WHERE slug IN ('world','technology','science','gaming','sports','business','environment')`); err != nil {
		return err
	}
	if s.GetSetting("quotes", "") == "" {
		_ = s.SaveSettings(DefaultSettings())
	}
	var n int
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM teams`).Scan(&n)
	if n == 0 {
		_, _ = s.db.Exec(`INSERT INTO teams(league, espn_id, name, abbrev, sort) VALUES('nhl','mtl','Montréal Canadiens','MTL',1)`)
	}
	return nil
}

const categorySelect = `SELECT id, name, slug, sort, builtin, icon FROM categories`

func scanCategory(sc interface{ Scan(...any) error }) (model.Category, error) {
	var c model.Category
	var builtin int
	err := sc.Scan(&c.ID, &c.Name, &c.Slug, &c.Sort, &builtin, &c.Icon)
	c.Builtin = builtin != 0
	if c.Builtin || !model.ValidCategoryIcon(c.Icon) {
		c.Icon = model.DefaultCategoryIcon(c.Slug)
	}
	return c, err
}

// ListCategories returns categories in sort order.
func (s *Store) ListCategories() ([]model.Category, error) {
	rows, err := s.db.Query(categorySelect + ` ORDER BY sort, name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Category
	for rows.Next() {
		c, err := scanCategory(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// CategoryBySlug looks up a category.
func (s *Store) CategoryBySlug(slug string) (model.Category, error) {
	return scanCategory(s.db.QueryRow(categorySelect+` WHERE slug = ?`, slug))
}

// CategoryByID looks up a category.
func (s *Store) CategoryByID(id int64) (model.Category, error) {
	return scanCategory(s.db.QueryRow(categorySelect+` WHERE id = ?`, id))
}

// Slugify turns a display name into a URL slug.
func Slugify(name string) string {
	t := norm.NFD.String(strings.ToLower(strings.TrimSpace(name)))
	var b strings.Builder
	dash := false
	for _, r := range t {
		if unicode.Is(unicode.Mn, r) {
			continue
		}
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			dash = false
			continue
		}
		if !dash && b.Len() > 0 {
			b.WriteByte('-')
			dash = true
		}
	}
	return strings.Trim(b.String(), "-")
}

func reservedCategorySlug(slug string) bool {
	return slug == "" || slug == "top" || slug == "more"
}

// AddCategory inserts a custom feed category.
func (s *Store) AddCategory(name string) (model.Category, error) {
	return s.AddCategoryWithIcon(name, "")
}

// AddCategoryWithIcon inserts a custom category with a selected pictogram.
func (s *Store) AddCategoryWithIcon(name, icon string) (model.Category, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return model.Category{}, fmt.Errorf("name required")
	}
	base := Slugify(name)
	if reservedCategorySlug(base) {
		return model.Category{}, fmt.Errorf("invalid category name")
	}
	if icon != "" && !model.ValidCategoryIcon(icon) {
		return model.Category{}, fmt.Errorf("invalid category icon")
	}
	slug := base
	for i := 2; ; i++ {
		if _, err := s.CategoryBySlug(slug); err != nil {
			break
		}
		slug = fmt.Sprintf("%s-%d", base, i)
	}
	var maxSort int
	_ = s.db.QueryRow(`SELECT COALESCE(MAX(sort), 0) FROM categories`).Scan(&maxSort)
	if icon == "" {
		icon = model.DefaultCategoryIcon(slug)
	}
	res, err := s.db.Exec(`INSERT INTO categories(name, slug, sort, builtin, icon) VALUES(?,?,?,0,?)`, name, slug, maxSort+1, icon)
	if err != nil {
		return model.Category{}, err
	}
	id, _ := res.LastInsertId()
	return s.CategoryByID(id)
}

// SetCategoryIcon changes the pictogram of an existing custom category.
func (s *Store) SetCategoryIcon(id int64, icon string) error {
	if !model.ValidCategoryIcon(icon) {
		return fmt.Errorf("invalid category icon")
	}
	res, err := s.db.Exec(`UPDATE categories SET icon = ? WHERE id = ? AND builtin = 0`, icon, id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return fmt.Errorf("custom category not found")
	}
	return nil
}

// DeleteCategory removes a custom category that has no feeds.
func (s *Store) DeleteCategory(id int64) error {
	cat, err := s.CategoryByID(id)
	if err != nil {
		return err
	}
	if cat.Builtin {
		return fmt.Errorf("built-in categories cannot be removed")
	}
	var n int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM feeds WHERE category_id = ?`, id).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return fmt.Errorf("remove or move the feeds in this category first")
	}
	_, err = s.db.Exec(`DELETE FROM categories WHERE id = ?`, id)
	if err != nil {
		return err
	}
	st := s.LoadSettings()
	st.HomeCategories = NormalizeHomeCategories(st.HomeCategories, mustCats(s))
	return s.SaveSettings(st)
}

func mustCats(s *Store) []model.Category {
	cats, _ := s.ListCategories()
	return cats
}

// PinnedHomeSlugs returns the homepage category pins, excluding top and more.
func PinnedHomeSlugs(home []string) []string {
	var out []string
	for _, slug := range home {
		if slug == "" || slug == "top" || slug == "more" {
			continue
		}
		out = append(out, slug)
	}
	return out
}

// NormalizeHomeCategories keeps À la une first, Plus last, and at most HomePinLimit pins.
func NormalizeHomeCategories(in []string, cats []model.Category) []string {
	known := map[string]bool{}
	for _, c := range cats {
		known[c.Slug] = true
	}
	seen := map[string]bool{"top": true, "more": true}
	var pins []string
	for _, slug := range in {
		slug = strings.TrimSpace(slug)
		if seen[slug] || !known[slug] {
			continue
		}
		if len(pins) >= model.HomePinLimit {
			break
		}
		pins = append(pins, slug)
		seen[slug] = true
	}
	if len(pins) == 0 && len(in) == 0 {
		for _, slug := range []string{"technology", "science", "gaming", "sports", "world", "business"} {
			if known[slug] {
				pins = append(pins, slug)
			}
		}
	}
	out := []string{"top"}
	out = append(out, pins...)
	return append(out, "more")
}

// SetHomePin pins or unpins a category on the homepage bar.
func (s *Store) SetHomePin(slug string, pinned bool) ([]string, error) {
	slug = strings.TrimSpace(slug)
	if _, err := s.CategoryBySlug(slug); err != nil {
		return nil, fmt.Errorf("unknown category")
	}
	st := s.LoadSettings()
	cats := mustCats(s)
	home := NormalizeHomeCategories(st.HomeCategories, cats)
	pins := PinnedHomeSlugs(home)
	has := false
	for _, p := range pins {
		if p == slug {
			has = true
			break
		}
	}
	if pinned {
		if has {
			st.HomeCategories = home
			return home, s.SaveSettings(st)
		}
		if len(pins) >= model.HomePinLimit {
			return home, fmt.Errorf("homepage pin limit reached")
		}
		pins = append(pins, slug)
	} else if has {
		next := pins[:0]
		for _, p := range pins {
			if p != slug {
				next = append(next, p)
			}
		}
		pins = next
	}
	st.HomeCategories = append([]string{"top"}, append(pins, "more")...)
	if err := s.SaveSettings(st); err != nil {
		return nil, err
	}
	return st.HomeCategories, nil
}

func scanFeed(sc interface{ Scan(...any) error }) (model.Feed, error) {
	var f model.Feed
	var enabled, lastPoll int64
	err := sc.Scan(&f.ID, &f.CategoryID, &f.Category, &f.Title, &f.URL, &enabled, &f.Importance, &f.ETag, &f.LastModified, &lastPoll, &f.LastError)
	f.Enabled = enabled != 0
	f.LastPoll = unixTime(lastPoll)
	return f, err
}

const feedSelect = `SELECT f.id, f.category_id, c.name, f.title, f.url, f.enabled, f.importance, f.etag, f.last_modified, f.last_poll, f.last_error
FROM feeds f JOIN categories c ON c.id = f.category_id`

// ListFeeds returns all feeds.
func (s *Store) ListFeeds() ([]model.Feed, error) {
	rows, err := s.db.Query(feedSelect + ` ORDER BY c.sort, f.title`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Feed
	for rows.Next() {
		f, err := scanFeed(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

// EnabledFeeds returns feeds the poller should fetch.
func (s *Store) EnabledFeeds() ([]model.Feed, error) {
	rows, err := s.db.Query(feedSelect + ` WHERE f.enabled = 1 ORDER BY f.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Feed
	for rows.Next() {
		f, err := scanFeed(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

// AddFeed inserts a feed URL.
func (s *Store) AddFeed(categoryID int64, title, url string, priority ...int) (model.Feed, error) {
	importance := 5
	if len(priority) > 0 {
		importance = priority[0]
	}
	res, err := s.db.Exec(`INSERT INTO feeds(category_id, title, url, enabled, importance) VALUES(?,?,?,1,?)`, categoryID, title, url, importance)
	if err != nil {
		return model.Feed{}, err
	}
	id, _ := res.LastInsertId()
	return scanFeed(s.db.QueryRow(feedSelect+` WHERE f.id = ?`, id))
}

// UpdateFeed preserves priority when the caller only changes feed metadata.
func (s *Store) UpdateFeed(id int64, categoryID int64, title string, enabled bool, priority ...int) error {
	var importance any
	if len(priority) > 0 {
		importance = priority[0]
	}
	en := 0
	if enabled {
		en = 1
	}
	_, err := s.db.Exec(`UPDATE feeds SET category_id=?, title=?, enabled=?, importance=COALESCE(?, importance) WHERE id=?`, categoryID, title, en, importance, id)
	return err
}

// DeleteFeed removes a feed and its articles.
func (s *Store) DeleteFeed(id int64) error {
	_, err := s.db.Exec(`DELETE FROM feeds WHERE id = ?`, id)
	return err
}

// MarkFeedPoll stores poll metadata.
func (s *Store) MarkFeedPoll(id int64, title, etag, lastMod, lastErr string) error {
	_, err := s.db.Exec(`UPDATE feeds SET title=CASE WHEN ? != '' THEN ? ELSE title END,
		etag=?, last_modified=?, last_poll=?, last_error=?, last_success=CASE WHEN ?='' THEN ? ELSE last_success END WHERE id=?`,
		title, title, etag, lastMod, nowUnix(), lastErr, lastErr, nowUnix(), id)
	return err
}

// UpsertArticle inserts a new item. inserted is false when the GUID already exists.
func (s *Store) UpsertArticle(a model.Article) (id int64, inserted bool, err error) {
	var existing int64
	err = s.db.QueryRow(`SELECT id FROM articles WHERE feed_id=? AND guid=?`, a.FeedID, a.GUID).Scan(&existing)
	if err == nil {
		return existing, false, nil
	}
	if err != sql.ErrNoRows {
		return 0, false, err
	}
	pub := int64(0)
	if a.PublishedAt != nil {
		pub = a.PublishedAt.Unix()
	}
	res, err := s.db.Exec(`INSERT INTO articles(feed_id, guid, url, title, author, published_at, summary, synopsis, extract_status)
		VALUES(?,?,?,?,?,?,?,?,?)`,
		a.FeedID, a.GUID, a.URL, a.Title, a.Author, pub, a.Summary, a.Synopsis, "pending")
	if err != nil {
		return 0, false, err
	}
	id, _ = res.LastInsertId()
	_, _ = s.db.Exec(`INSERT OR IGNORE INTO article_state(article_id, unread, updated_at) VALUES(?,1,?)`, id, nowUnix())
	return id, true, nil
}

func scanArticle(sc interface{ Scan(...any) error }) (model.Article, error) {
	var a model.Article
	var pub, unread, hide int64
	err := sc.Scan(&a.ID, &a.FeedID, &a.FeedTitle, &a.CategoryID, &a.Category, &a.GUID, &a.URL, &a.Title, &a.Author,
		&pub, &a.Summary, &a.Synopsis, &a.ContentHTML, &a.ContentText, &a.ImagePath, &a.ImageURL,
		&a.ExtractStatus, &a.WordCount, &hide, &unread)
	a.HomepageHide = hide != 0
	a.Unread = unread != 0
	a.PublishedAt = unixTime(pub)
	if a.WordCount > 0 {
		a.ReadMinutes = (a.WordCount + 199) / 200
		if a.ReadMinutes < 1 {
			a.ReadMinutes = 1
		}
	} else {
		a.ReadMinutes = 1
	}
	if a.Synopsis == "" {
		a.Synopsis = a.Summary
	}
	return a, err
}

const articleSelect = `SELECT a.id, a.feed_id, f.title, c.id, c.name, a.guid, a.url, a.title, a.author,
	a.published_at, a.summary, a.synopsis, a.content_html, a.content_text, a.image_path, a.image_url,
	a.extract_status, a.word_count, a.homepage_hide, COALESCE(st.unread, 1)
FROM articles a
JOIN feeds f ON f.id = a.feed_id
JOIN categories c ON c.id = f.category_id
LEFT JOIN article_state st ON st.article_id = a.id`

// ListArticles returns recent articles, optionally filtered.
func (s *Store) ListArticles(categoryID int64, unreadOnly bool, limit int) ([]model.Article, error) {
	if limit <= 0 {
		limit = 100
	}
	q := articleSelect + ` WHERE f.enabled = 1`
	args := []any{}
	if categoryID > 0 {
		q += ` AND c.id = ?`
		args = append(args, categoryID)
	}
	if unreadOnly {
		q += ` AND COALESCE(st.unread,1) = 1`
	}
	q += ` ORDER BY a.published_at DESC, a.id DESC LIMIT ?`
	args = append(args, limit)
	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Article
	for rows.Next() {
		a, err := scanArticle(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// LastNewsUpdate returns the latest successful check of an enabled feed in this section.
func (s *Store) LastNewsUpdate(category string) *time.Time {
	var ts int64
	err := s.db.QueryRow(`SELECT COALESCE(MAX(f.last_success),0) FROM feeds f JOIN categories c ON c.id=f.category_id WHERE f.enabled=1 AND (? IN ('','top','more') OR c.slug=?)`, category, category).Scan(&ts)
	if err != nil {
		return nil
	}
	return unixTime(ts)
}

func storyURL(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Host == "" {
		return ""
	}
	q := u.Query()
	for key := range q {
		if strings.HasPrefix(strings.ToLower(key), "utm_") || key == "fbclid" || key == "gclid" {
			q.Del(key)
		}
	}
	u.RawQuery = q.Encode()
	u.Fragment = ""
	u.Host = strings.ToLower(u.Host)
	return strings.TrimSuffix(u.String(), "/")
}

// EditionArticles preserves the selection and order while feeds are polling.
func (s *Store) EditionArticles(category string, ids []int64) ([]model.Article, error) {
	if len(ids) == 0 {
		return s.HomepageArticles(category, 80)
	}
	encoded, err := json.Marshal(ids)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.Query(articleSelect+` JOIN json_each(?) edition ON a.id=edition.value
 WHERE f.enabled=1 AND a.homepage_hide=0 AND (? IN ('','top','more') OR c.slug=?)
 ORDER BY edition.key`, string(encoded), category, category)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var articles []model.Article
	for rows.Next() {
		a, err := scanArticle(rows)
		if err != nil {
			return nil, err
		}
		articles = append(articles, a)
	}
	return articles, rows.Err()
}

// HomepageArticles returns visible stories for the front page or a category.
func (s *Store) HomepageArticles(categorySlug string, limit int) ([]model.Article, error) {
	if limit <= 0 {
		limit = 40
	}
	q := articleSelect + ` WHERE a.homepage_hide = 0 AND f.enabled = 1`
	args := []any{}
	if categorySlug != "" && categorySlug != "top" && categorySlug != "more" {
		q += ` AND c.slug = ?`
		args = append(args, categorySlug)
	}
	// Stable per edition. Each priority step adds up to 30 minutes of
	// randomized delay. Even a priority 10 story can lead the page.
	if len(args) == 0 {
		q += ` ORDER BY a.published_at - f.importance * ((a.id * 1103515245 + ? * 123457) % 1801) DESC, a.id DESC`
		args = append(args, time.Now().Unix()/1800)
	} else {
		q += ` ORDER BY a.published_at DESC, a.id DESC`
	}
	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	urls, titles := map[string]bool{}, map[string]bool{}
	var out []model.Article
	for rows.Next() {
		a, err := scanArticle(rows)
		if err != nil {
			return nil, err
		}
		link := storyURL(a.URL)
		title := strings.Join(strings.Fields(strings.ToLower(a.Title)), " ")
		if link != "" && urls[link] || title != "" && titles[title] {
			continue
		}
		urls[link], titles[title] = true, true
		out = append(out, a)
		if len(out) == limit {
			break
		}
	}
	return out, rows.Err()
}

// GetArticle loads one article.
func (s *Store) GetArticle(id int64) (model.Article, error) {
	return scanArticle(s.db.QueryRow(articleSelect+` WHERE a.id = ?`, id))
}

// PendingExtracts returns articles that still need a fetch.
func (s *Store) PendingExtracts(limit int) ([]model.Article, error) {
	rows, err := s.db.Query(articleSelect+` WHERE a.extract_status IN ('pending','failed') ORDER BY a.id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Article
	for rows.Next() {
		a, err := scanArticle(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// SaveExtract stores extracted article content.
func (s *Store) SaveExtract(id int64, html, text, synopsis, imagePath, imageURL, status string, words int) error {
	_, err := s.db.Exec(`UPDATE articles SET content_html=?, content_text=?, synopsis=?, image_path=?, image_url=?, extract_status=?, word_count=? WHERE id=?`,
		html, text, synopsis, imagePath, imageURL, status, words, id)
	return err
}

// SetArticleFlags updates hide / unread.
func (s *Store) SetArticleFlags(id int64, hide *bool, unread *bool) error {
	if hide != nil {
		v := 0
		if *hide {
			v = 1
		}
		if _, err := s.db.Exec(`UPDATE articles SET homepage_hide=? WHERE id=?`, v, id); err != nil {
			return err
		}
	}
	if unread != nil {
		v := 0
		if *unread {
			v = 1
		}
		_, err := s.db.Exec(`INSERT INTO article_state(article_id, unread, updated_at) VALUES(?,?,?)
			ON CONFLICT(article_id) DO UPDATE SET unread=excluded.unread, updated_at=excluded.updated_at`, id, v, nowUnix())
		return err
	}
	return nil
}

// LastReadArticle returns the most recently opened or marked-read story.
func (s *Store) LastReadArticle() (model.Article, bool, error) {
	a, err := scanArticle(s.db.QueryRow(articleSelect + ` WHERE COALESCE(st.unread,1) = 0 ORDER BY st.updated_at DESC, a.id DESC LIMIT 1`))
	if err == sql.ErrNoRows {
		return model.Article{}, false, nil
	}
	if err != nil {
		return model.Article{}, false, err
	}
	return a, true, nil
}

// UnreadHeadlines returns recent unread homepage stories, skipping one id.
func (s *Store) UnreadHeadlines(limit int, skipID int64) ([]model.Article, error) {
	if limit <= 0 {
		limit = 4
	}
	q := articleSelect + ` WHERE a.homepage_hide = 0 AND f.enabled = 1 AND COALESCE(st.unread,1) = 1`
	args := []any{}
	if skipID > 0 {
		q += ` AND a.id != ?`
		args = append(args, skipID)
	}
	q += ` ORDER BY a.published_at DESC, a.id DESC LIMIT ?`
	args = append(args, limit)
	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Article
	for rows.Next() {
		a, err := scanArticle(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// SetReadPage stores tablet reading position and marks the article read.
func (s *Store) SetReadPage(id int64, page int, unread bool) error {
	u := 0
	if unread {
		u = 1
	}
	_, err := s.db.Exec(`INSERT INTO article_state(article_id, unread, last_page, updated_at) VALUES(?,?,?,?)
		ON CONFLICT(article_id) DO UPDATE SET unread=excluded.unread, last_page=excluded.last_page, updated_at=excluded.updated_at`,
		id, u, page, nowUnix())
	return err
}

// RetryExtract marks an article pending again.
func (s *Store) RetryExtract(id int64) error {
	_, err := s.db.Exec(`UPDATE articles SET extract_status='pending' WHERE id=?`, id)
	return err
}

// ListTeams returns favorite teams.
func (s *Store) ListTeams() ([]model.Team, error) {
	rows, err := s.db.Query(`SELECT id, league, espn_id, name, abbrev, sort FROM teams ORDER BY sort, name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Team
	for rows.Next() {
		var t model.Team
		if err := rows.Scan(&t.ID, &t.League, &t.ESPNID, &t.Name, &t.Abbrev, &t.Sort); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// ReplaceTeams overwrites the favorite team list.
func (s *Store) ReplaceTeams(teams []model.Team) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM teams`); err != nil {
		return err
	}
	for i, t := range teams {
		if t.League == "" || t.ESPNID == "" {
			continue
		}
		if t.Sort == 0 {
			t.Sort = i + 1
		}
		if _, err := tx.Exec(`INSERT INTO teams(league, espn_id, name, abbrev, sort) VALUES(?,?,?,?,?)`,
			strings.ToLower(t.League), strings.ToLower(t.ESPNID), t.Name, strings.ToUpper(t.Abbrev), t.Sort); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// SaveGames replaces cached games for a team.
func (s *Store) SaveGames(teamID int64, games []model.Game) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM games WHERE team_id=?`, teamID); err != nil {
		return err
	}
	now := nowUnix()
	for _, g := range games {
		start := int64(0)
		if g.StartAt != nil {
			start = g.StartAt.Unix()
		}
		if _, err := tx.Exec(`INSERT INTO games(team_id, opponent, start_at, status, team_score, opp_score, fetched_at)
			VALUES(?,?,?,?,?,?,?)`, teamID, g.Opponent, start, g.Status, g.TeamScore, g.OppScore, now); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ListGames returns cached games for all favorite teams.
func (s *Store) ListGames() ([]model.Game, error) {
	rows, err := s.db.Query(`SELECT g.id, g.team_id, t.name, g.opponent, g.start_at, g.status, g.team_score, g.opp_score, g.fetched_at
		FROM games g JOIN teams t ON t.id = g.team_id ORDER BY g.start_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Game
	for rows.Next() {
		var g model.Game
		var start, fetched int64
		if err := rows.Scan(&g.ID, &g.TeamID, &g.TeamName, &g.Opponent, &start, &g.Status, &g.TeamScore, &g.OppScore, &fetched); err != nil {
			return nil, err
		}
		g.StartAt = unixTime(start)
		g.FetchedAt = time.Unix(fetched, 0).UTC()
		out = append(out, g)
	}
	return out, rows.Err()
}

// CountUsers returns the number of local accounts.
func (s *Store) CountUsers() (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&n)
	return n, err
}

// CreateUser stores a bcrypt hash.
func (s *Store) CreateUser(username, hash string) error {
	_, err := s.db.Exec(`INSERT INTO users(username, password_hash, created_at) VALUES(?,?,?)`, username, hash, nowUnix())
	return err
}

// UserHash returns the stored password hash.
func (s *Store) UserHash(username string) (string, error) {
	var h string
	err := s.db.QueryRow(`SELECT password_hash FROM users WHERE username=?`, username).Scan(&h)
	return h, err
}

// PutSession stores a hashed session token.
func (s *Store) PutSession(token, username string, ttl time.Duration) error {
	_, err := s.db.Exec(`INSERT INTO sessions(token_hash, username, expires_at) VALUES(?,?,?)`,
		hashToken(token), username, time.Now().Add(ttl).Unix())
	return err
}

// SessionUser returns the username for a live session.
func (s *Store) SessionUser(token string) (string, error) {
	var user string
	var exp int64
	err := s.db.QueryRow(`SELECT username, expires_at FROM sessions WHERE token_hash=?`, hashToken(token)).Scan(&user, &exp)
	if err != nil {
		return "", err
	}
	if time.Now().Unix() > exp {
		_, _ = s.db.Exec(`DELETE FROM sessions WHERE token_hash=?`, hashToken(token))
		return "", sql.ErrNoRows
	}
	return user, nil
}

// DeleteSession logs a browser out.
func (s *Store) DeleteSession(token string) error {
	_, err := s.db.Exec(`DELETE FROM sessions WHERE token_hash=?`, hashToken(token))
	return err
}

func scanDevice(sc interface{ Scan(...any) error }) (model.Device, error) {
	var d model.Device
	var paired, seen, okAt, failAt, revoked int64
	var battery sql.NullInt64
	err := sc.Scan(&d.ID, &d.Name, &d.Model, &d.Firmware, &d.AgentVersion, &paired, &seen, &okAt, &failAt, &battery, &d.LastWifi, &d.LastImageHash, &revoked)
	d.PairedAt = unixTime(paired)
	d.LastSeenAt = unixTime(seen)
	d.LastSuccessAt = unixTime(okAt)
	d.LastFailureAt = unixTime(failAt)
	d.RevokedAt = unixTime(revoked)
	if battery.Valid {
		v := int(battery.Int64)
		d.LastBattery = &v
	}
	d.Pending = paired == 0 && revoked == 0
	return d, err
}

const deviceSelect = `SELECT id, name, model, firmware, agent_version, paired_at, last_seen_at, last_success_at, last_failure_at,
	last_battery, last_wifi, last_image_hash, revoked_at FROM devices`

// ListDevices returns registered and pending tablets.
func (s *Store) ListDevices() ([]model.Device, error) {
	rows, err := s.db.Query(deviceSelect + ` ORDER BY paired_at DESC, name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Device
	for rows.Next() {
		d, err := scanDevice(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// GetDevice loads one device.
func (s *Store) GetDevice(id string) (model.Device, error) {
	return scanDevice(s.db.QueryRow(deviceSelect+` WHERE id=?`, id))
}

// CreatePendingDevice starts registration and returns the device id.
func (s *Store) CreatePendingDevice(name string) (string, error) {
	id, err := randomHex(8)
	if err != nil {
		return "", err
	}
	if name == "" {
		name = "reMarkable"
	}
	_, err = s.db.Exec(`INSERT INTO devices(id, name) VALUES(?,?)`, id, name)
	return id, err
}

// PutPairCode stores a hashed pairing code.
func (s *Store) PutPairCode(deviceID, code string, ttl time.Duration) error {
	_, err := s.db.Exec(`INSERT INTO pair_codes(code_hash, device_id, expires_at) VALUES(?,?,?)`,
		hashToken(code), deviceID, time.Now().Add(ttl).Unix())
	return err
}

// ConsumePairCode validates a pairing code and returns the pending device id.
func (s *Store) ConsumePairCode(code string) (string, error) {
	var deviceID string
	var exp, used int64
	err := s.db.QueryRow(`SELECT device_id, expires_at, used_at FROM pair_codes WHERE code_hash=?`, hashToken(code)).
		Scan(&deviceID, &exp, &used)
	if err != nil {
		return "", fmt.Errorf("invalid pairing code")
	}
	if used != 0 {
		return "", fmt.Errorf("pairing code already used")
	}
	if time.Now().Unix() > exp {
		return "", fmt.Errorf("pairing code expired")
	}
	_, err = s.db.Exec(`UPDATE pair_codes SET used_at=? WHERE code_hash=?`, nowUnix(), hashToken(code))
	return deviceID, err
}

// CompletePair stores the device token hash and metadata.
func (s *Store) CompletePair(id, tokenHash, name, modelName, firmware, agent string) error {
	_, err := s.db.Exec(`UPDATE devices SET token_hash=?, name=CASE WHEN ? != '' THEN ? ELSE name END,
		model=?, firmware=?, agent_version=?, paired_at=?, last_seen_at=?, revoked_at=0 WHERE id=?`,
		tokenHash, name, name, modelName, firmware, agent, nowUnix(), nowUnix(), id)
	return err
}

// DeviceByToken finds a non-revoked device for a bearer token.
func (s *Store) DeviceByToken(token string) (model.Device, error) {
	var id string
	err := s.db.QueryRow(`SELECT id FROM devices WHERE token_hash=? AND revoked_at=0 AND paired_at>0`, hashToken(token)).Scan(&id)
	if err != nil {
		return model.Device{}, err
	}
	_, _ = s.db.Exec(`UPDATE devices SET last_seen_at=? WHERE id=?`, nowUnix(), id)
	return s.GetDevice(id)
}

// RenameDevice updates the display name.
func (s *Store) RenameDevice(id, name string) error {
	_, err := s.db.Exec(`UPDATE devices SET name=? WHERE id=?`, name, id)
	return err
}

// RevokeDevice disables the token immediately.
func (s *Store) RevokeDevice(id string) error {
	_, err := s.db.Exec(`UPDATE devices SET revoked_at=?, token_hash='' WHERE id=?`, nowUnix(), id)
	return err
}

// TouchDevice records that a tablet is online, optionally with battery.
func (s *Store) TouchDevice(id string, battery *int) {
	if id == "" {
		return
	}
	if battery != nil {
		_, _ = s.db.Exec(`UPDATE devices SET last_battery=?, last_seen_at=? WHERE id=?`, *battery, nowUnix(), id)
		return
	}
	_, _ = s.db.Exec(`UPDATE devices SET last_seen_at=? WHERE id=?`, nowUnix(), id)
}

// InsertLog records a device or server event.
func (s *Store) InsertLog(l model.DeviceLog) error {
	at := l.At
	if at.IsZero() {
		at = time.Now().UTC()
	}
	var battery any
	if l.Battery != nil {
		battery = *l.Battery
	}
	_, err := s.db.Exec(`INSERT INTO device_log(device_id, at, received_at, slot, result, stage, error, image_hash, battery, wifi, duration_ms, detail)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?)`,
		l.DeviceID, at.Unix(), nowUnix(), l.Slot, l.Result, l.Stage, l.Error, l.ImageHash, battery, l.Wifi, l.DurationMs, l.Detail)
	if err != nil {
		return err
	}
	if l.DeviceID != "" {
		if l.Battery != nil {
			_, _ = s.db.Exec(`UPDATE devices SET last_battery=?, last_wifi=?, last_seen_at=? WHERE id=?`, *l.Battery, l.Wifi, nowUnix(), l.DeviceID)
		}
		if l.Result == "success" || l.Result == "unchanged" {
			_, _ = s.db.Exec(`UPDATE devices SET last_success_at=?, last_image_hash=CASE WHEN ? != '' THEN ? ELSE last_image_hash END WHERE id=?`,
				nowUnix(), l.ImageHash, l.ImageHash, l.DeviceID)
		}
		if l.Result == "failed" {
			_, _ = s.db.Exec(`UPDATE devices SET last_failure_at=? WHERE id=?`, nowUnix(), l.DeviceID)
		}
	}
	return nil
}

// ListLogs returns newest device events.
func (s *Store) ListLogs(deviceID, result string, limit int) ([]model.DeviceLog, error) {
	if limit <= 0 {
		limit = 200
	}
	q := `SELECT l.id, l.device_id, COALESCE(d.name,''), l.at, l.received_at, l.slot, l.result, l.stage, l.error, l.image_hash, l.battery, l.wifi, l.duration_ms, l.detail
		FROM device_log l LEFT JOIN devices d ON d.id = l.device_id WHERE 1=1`
	args := []any{}
	if deviceID != "" {
		q += ` AND l.device_id=?`
		args = append(args, deviceID)
	}
	if result != "" {
		q += ` AND l.result=?`
		args = append(args, result)
	}
	q += ` ORDER BY l.id DESC LIMIT ?`
	args = append(args, limit)
	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.DeviceLog
	for rows.Next() {
		var l model.DeviceLog
		var at, rec int64
		var battery sql.NullInt64
		if err := rows.Scan(&l.ID, &l.DeviceID, &l.DeviceName, &at, &rec, &l.Slot, &l.Result, &l.Stage, &l.Error, &l.ImageHash, &battery, &l.Wifi, &l.DurationMs, &l.Detail); err != nil {
			return nil, err
		}
		l.At = time.Unix(at, 0).UTC()
		l.ReceivedAt = time.Unix(rec, 0).UTC()
		if battery.Valid {
			v := int(battery.Int64)
			l.Battery = &v
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

// LatestDevice returns the most recently seen registered device, if any.
func (s *Store) LatestDevice() *model.Device {
	d, err := scanDevice(s.db.QueryRow(deviceSelect + ` WHERE revoked_at=0 AND paired_at>0 ORDER BY last_seen_at DESC LIMIT 1`))
	if err != nil {
		return nil
	}
	return &d
}

// PurgeOld removes expired logs and old unstarred articles.
func (s *Store) PurgeOld(articleDays, logDays int) error {
	if logDays > 0 {
		cut := time.Now().AddDate(0, 0, -logDays).Unix()
		if _, err := s.db.Exec(`DELETE FROM device_log WHERE received_at < ?`, cut); err != nil {
			return err
		}
	}
	if articleDays > 0 {
		cut := time.Now().AddDate(0, 0, -articleDays).Unix()
		_, err := s.db.Exec(`DELETE FROM articles WHERE published_at > 0 AND published_at < ? AND id NOT IN (SELECT article_id FROM article_state WHERE starred=1)`, cut)
		return err
	}
	return nil
}

// JSON helper kept for settings dumps.
func mustJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}
