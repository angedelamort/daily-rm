package sports

import (
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/net/html"

	"news-reader/i18n"
	"news-reader/model"
)

const nhlAPI = "https://api-web.nhle.com/v1/"

type nhlText struct {
	Default string `json:"default"`
	French  string `json:"fr"`
}

func (t nhlText) local(lang string) string {
	if lang == i18n.FR && t.French != "" {
		return t.French
	}
	return t.Default
}

type nhlStanding struct {
	TeamAbbrev       nhlText
	TeamName         nhlText
	PlaceName        nhlText
	DivisionName     string
	ConferenceName   string
	SeasonID         int
	GamesPlayed      int
	Points           int
	Wins             int
	Losses           int
	OTLosses         int
	DivisionSequence int
	WildcardSequence int
	GoalFor          int
	GoalAgainst      int
	L10Wins          int
	L10Losses        int
	L10OTLosses      int
}

func (s nhlStanding) view(lang string) model.TeamStanding {
	return model.TeamStanding{
		Abbrev: s.TeamAbbrev.Default, Name: s.PlaceName.local(lang),
		Division: s.DivisionName, Conference: s.ConferenceName,
		Games: s.GamesPlayed, Points: s.Points, Wins: s.Wins, Losses: s.Losses, OTLosses: s.OTLosses,
		DivisionRank: s.DivisionSequence, WildcardRank: s.WildcardSequence,
		GoalsFor: s.GoalFor, GoalsAgainst: s.GoalAgainst,
		Last10Wins: s.L10Wins, Last10Losses: s.L10Losses, Last10OTLosses: s.L10OTLosses,
	}
}

type nhlSide struct {
	Abbrev     string
	CommonName nhlText
	PlaceName  nhlText
	Score      *int
}

type nhlGame struct {
	Season            int
	GameType          int
	StartTimeUTC      time.Time
	GameState         string
	GameScheduleState string
	Venue             nhlText
	AwayTeam          nhlSide
	HomeTeam          nhlSide
	GameOutcome       struct{ LastPeriodType string }
	TVBroadcasts      []struct {
		CountryCode string
		Network     string
	}
}

type nhlPlayer struct {
	FirstName      nhlText
	LastName       nhlText
	GamesPlayed    int
	Goals          int
	Assists        int
	Points         int
	Wins           int
	SavePercentage *float64
}

type nhlStats struct {
	Season  json.Number
	Skaters []nhlPlayer
	Goalies []nhlPlayer
}

// Cache independently successful responses so one upstream failure does not
// erase the rest of the dashboard.
type nhlSnapshot struct {
	mu        sync.Mutex
	attempted time.Time
	updated   time.Time
	stale     bool
	standings []nhlStanding
	games     []nhlGame
	stats     nhlStats
	news      []model.TeamNews
	logo      image.Image
}

func nhlCode(t model.Team) string {
	code := strings.ToUpper(t.Abbrev)
	if code == "" {
		code = strings.ToUpper(t.ESPNID)
	}
	switch code {
	case "LA":
		return "LAK"
	case "NJ":
		return "NJD"
	case "SJ":
		return "SJS"
	case "TB":
		return "TBL"
	case "UTAH":
		return "UTA"
	}
	return code
}

func (c *Client) nhlJSON(path string, dst any) error {
	r, err := c.http.Get(nhlAPI + path)
	if err != nil {
		return err
	}
	defer r.Body.Close()
	if r.StatusCode != http.StatusOK {
		return fmt.Errorf("NHL HTTP %d", r.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(r.Body, 4<<20)).Decode(dst)
}

func (c *Client) teamLogo(t model.Team) (image.Image, error) {
	id := strings.ToLower(t.ESPNID)
	if id == "" {
		id = strings.ToLower(t.Abbrev)
	}
	if strings.Trim(id, "abcdefghijklmnopqrstuvwxyz0123456789") != "" || id == "" {
		return nil, fmt.Errorf("invalid team logo ID")
	}
	r, err := c.http.Get("https://a.espncdn.com/i/teamlogos/nhl/500/" + id + ".png")
	if err != nil {
		return nil, err
	}
	defer r.Body.Close()
	if r.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("logo HTTP %d", r.StatusCode)
	}
	return png.Decode(io.LimitReader(r.Body, 2<<20))
}

// TeamDashboard gathers NHL data for the selected favorite team. Returned
// games are localized and sorted for display in the reader's timezone.
func (c *Client) TeamDashboard(t model.Team, lang string, now time.Time) (model.TeamPage, image.Image) {
	lang = i18n.Norm(lang)
	code := nhlCode(t)
	page := model.TeamPage{Team: t, Abbrev: code, Name: t.Name, Language: lang, Now: now}
	if !strings.EqualFold(t.League, "nhl") || len(code) < 2 || len(code) > 3 || strings.Trim(code, "ABCDEFGHIJKLMNOPQRSTUVWXYZ") != "" {
		return page, nil
	}
	key := code + "/" + lang
	c.nhlMu.Lock()
	if c.nhl == nil {
		c.nhl = make(map[string]*nhlSnapshot)
	}
	snap := c.nhl[key]
	if snap == nil {
		snap = &nhlSnapshot{}
		c.nhl[key] = snap
	}
	c.nhlMu.Unlock()

	snap.mu.Lock()
	defer snap.mu.Unlock()
	if time.Since(snap.attempted) >= 3*time.Minute {
		c.refreshNHL(snap, t, code, lang)
	}
	page.UpdatedAt = snap.updated
	page.Stale = snap.stale
	page.News = append([]model.TeamNews(nil), snap.news...)
	season, _ := snap.stats.Season.Int64()
	page.Season = int(season)
	for _, s := range snap.standings {
		if s.TeamAbbrev.Default == code {
			standing := s.view(lang)
			page.Standing = &standing
			page.Season = s.SeasonID
			if name := s.TeamName.local(lang); name != "" {
				page.Name = name
			}
			page.Race, page.RaceWildcard = playoffRace(s, snap.standings, lang)
			break
		}
	}
	if lang == i18n.FR && code == "MTL" {
		page.Name = "Canadiens de Montréal"
	}
	var games []model.TeamGame
	for _, game := range snap.games {
		if g, ok := game.view(code, lang, now.Location()); ok {
			games = append(games, g)
		}
		if page.Season == 0 {
			page.Season = game.Season
		}
	}
	// Previously cached ESPN schedules still make the page useful when the NHL
	// schedule endpoint cannot be reached.
	if len(games) == 0 && c.store != nil {
		cached, _ := c.store.ListGames()
		for _, g := range cached {
			if g.TeamID == t.ID && g.StartAt != nil {
				games = append(games, model.TeamGame{
					StartAt: g.StartAt.In(now.Location()), Opponent: g.Opponent, OpponentAbbr: nhlOpponentAbbrev(g.Opponent),
					Status: g.Status, TeamScore: g.TeamScore, OpponentScore: g.OppScore,
				})
				if page.UpdatedAt.IsZero() || g.FetchedAt.After(page.UpdatedAt) {
					page.UpdatedAt = g.FetchedAt
				}
			}
		}
	}
	selectGames(&page, games)
	page.Leaders = leaders(snap.stats, lang)
	return page, snap.logo
}

func (c *Client) refreshNHL(s *nhlSnapshot, t model.Team, code, lang string) {
	// Network requests run together to keep the time to open a team page low.
	var schedule struct{ Games []nhlGame }
	var standings struct{ Standings []nhlStanding }
	var stats nhlStats
	var news []model.TeamNews
	var logo image.Image
	var scheduleErr, standingsErr, statsErr, newsErr error
	var wg sync.WaitGroup
	wg.Go(func() { scheduleErr = c.nhlJSON("club-schedule-season/"+code+"/now", &schedule) })
	wg.Go(func() { standingsErr = c.nhlJSON("standings/now", &standings) })
	wg.Go(func() { statsErr = c.nhlJSON("club-stats/"+code+"/now", &stats) })
	wg.Go(func() { news, newsErr = c.teamNews(code, lang) })
	if s.logo == nil && code != "MTL" {
		wg.Go(func() { logo, _ = c.teamLogo(t) })
	}
	wg.Wait()
	s.attempted = time.Now()
	if scheduleErr == nil {
		s.games = schedule.Games
	}
	if standingsErr == nil {
		s.standings = standings.Standings
	}
	if statsErr == nil {
		s.stats = stats
	}
	if newsErr == nil {
		s.news = news
	}
	if logo != nil {
		s.logo = logo
	}
	s.stale = scheduleErr != nil || standingsErr != nil || statsErr != nil || newsErr != nil
	if scheduleErr == nil || standingsErr == nil || statsErr == nil || newsErr == nil {
		s.updated = s.attempted
	}
}

func playoffRace(own nhlStanding, standings []nhlStanding, lang string) ([]model.TeamStanding, bool) {
	wildcard := own.WildcardSequence > 0
	var rows []model.TeamStanding
	for _, other := range standings {
		if wildcard {
			if other.ConferenceName == own.ConferenceName && other.WildcardSequence > 0 {
				rows = append(rows, other.view(lang))
			}
		} else if other.DivisionName == own.DivisionName {
			rows = append(rows, other.view(lang))
		}
	}
	sort.SliceStable(rows, func(i, j int) bool {
		if wildcard {
			return rows[i].WildcardRank < rows[j].WildcardRank
		}
		return rows[i].DivisionRank < rows[j].DivisionRank
	})
	if len(rows) > 4 {
		for i := 4; i < len(rows); i++ {
			if rows[i].Abbrev == own.TeamAbbrev.Default {
				rows[3] = rows[i]
				break
			}
		}
		rows = rows[:4]
	}
	return rows, wildcard
}

func (g nhlGame) view(code, lang string, loc *time.Location) (model.TeamGame, bool) {
	if g.GameType != 2 && g.GameType != 3 || g.StartTimeUTC.IsZero() {
		return model.TeamGame{}, false
	}
	if g.GameScheduleState != "" && g.GameScheduleState != "OK" {
		return model.TeamGame{}, false
	}
	side, other := g.AwayTeam, g.HomeTeam
	home := g.HomeTeam.Abbrev == code
	if home {
		side, other = g.HomeTeam, g.AwayTeam
	}
	if side.Abbrev != code {
		return model.TeamGame{}, false
	}
	game := model.TeamGame{
		StartAt: g.StartTimeUTC.In(loc), Opponent: other.CommonName.local(lang),
		OpponentAbbr: other.Abbrev, OpponentCity: other.PlaceName.local(lang),
		Home: home, HomeKnown: true, Venue: g.Venue.local(lang), Outcome: g.GameOutcome.LastPeriodType,
	}
	switch g.GameState {
	case "FINAL", "OFF":
		game.Status = "final"
	case "LIVE", "CRIT":
		game.Status = "live"
	case "FUT", "PRE":
		game.Status = "scheduled"
	default:
		return model.TeamGame{}, false
	}
	if game.Status != "scheduled" && side.Score != nil && other.Score != nil {
		game.TeamScore = strconv.Itoa(*side.Score)
		game.OpponentScore = strconv.Itoa(*other.Score)
	}
	seen := map[string]bool{}
	for _, b := range g.TVBroadcasts {
		if b.CountryCode == "CA" && b.Network != "" && !seen[b.Network] {
			game.Broadcasts = append(game.Broadcasts, b.Network)
			seen[b.Network] = true
		}
	}
	return game, true
}

func selectGames(page *model.TeamPage, games []model.TeamGame) {
	sort.SliceStable(games, func(i, j int) bool { return games[i].StartAt.Before(games[j].StartAt) })
	var final, future []model.TeamGame
	for _, game := range games {
		switch game.Status {
		case "final":
			final = append(final, game)
		case "live":
			copy := game
			page.LiveOrNext = &copy
		case "scheduled":
			if game.StartAt.After(page.Now.Add(-3 * time.Hour)) {
				future = append(future, game)
			}
		}
	}
	if len(final) > 0 {
		page.Last = &final[len(final)-1]
		page.Recent = final[max(0, len(final)-5):]
		for i := len(final) - 1; i >= 0; i-- {
			game := final[i]
			team, teamErr := strconv.Atoi(game.TeamScore)
			opp, oppErr := strconv.Atoi(game.OpponentScore)
			if teamErr != nil || oppErr != nil || team <= opp && game.Outcome != "OT" && game.Outcome != "SO" {
				break
			}
			page.PointStreak++
		}
	}
	if page.LiveOrNext == nil && len(future) > 0 {
		page.LiveOrNext = &future[0]
		future = future[1:]
	}
	page.Upcoming = future[:min(3, len(future))]
}

func leaders(stats nhlStats, lang string) []model.TeamLeader {
	var result []model.TeamLeader
	for _, metric := range []struct {
		category string
		value    func(nhlPlayer) int
	}{
		{"points", func(p nhlPlayer) int { return p.Points }},
		{"goals", func(p nhlPlayer) int { return p.Goals }},
		{"assists", func(p nhlPlayer) int { return p.Assists }},
	} {
		var best *nhlPlayer
		for i := range stats.Skaters {
			p := &stats.Skaters[i]
			if p.GamesPlayed > 0 && (best == nil || metric.value(*p) > metric.value(*best)) {
				best = p
			}
		}
		if best != nil {
			result = append(result, model.TeamLeader{
				Name:     best.FirstName.local(lang) + " " + best.LastName.local(lang),
				Category: metric.category, Value: strconv.Itoa(metric.value(*best)),
				Detail: fmt.Sprintf("%d %s · %d %s", best.Goals, i18n.T(lang, "team_goals_short"), best.Assists, i18n.T(lang, "team_assists_short")),
			})
		}
	}
	var best *nhlPlayer
	for i := range stats.Goalies {
		p := &stats.Goalies[i]
		if p.GamesPlayed > 0 && (best == nil || p.Wins > best.Wins) {
			best = p
		}
	}
	if best != nil {
		detail := ""
		if best.SavePercentage != nil {
			detail = fmt.Sprintf("%.1f%% %s", *best.SavePercentage*100, i18n.T(lang, "team_saves"))
			if lang == i18n.FR {
				detail = strings.Replace(detail, ".", ",", 1)
			}
		}
		result = append(result, model.TeamLeader{
			Name:     best.FirstName.local(lang) + " " + best.LastName.local(lang),
			Category: "wins", Value: strconv.Itoa(best.Wins), Detail: detail,
		})
	}
	return result
}

var nhlNewsSlugs = map[string]string{
	"ANA": "ducks", "BOS": "bruins", "BUF": "sabres", "CAR": "hurricanes",
	"CBJ": "bluejackets", "CGY": "flames", "CHI": "blackhawks", "COL": "avalanche",
	"DAL": "stars", "DET": "redwings", "EDM": "oilers", "FLA": "panthers",
	"LAK": "kings", "MIN": "wild", "MTL": "canadiens", "NJD": "devils",
	"NSH": "predators", "NYI": "islanders", "NYR": "rangers", "OTT": "senators",
	"PHI": "flyers", "PIT": "penguins", "SEA": "kraken", "SJS": "sharks",
	"STL": "blues", "TBL": "lightning", "TOR": "mapleleafs", "UTA": "mammoth",
	"VAN": "canucks", "VGK": "goldenknights", "WPG": "jets", "WSH": "capitals",
}

func nhlOpponentAbbrev(name string) string {
	normalized := strings.ToLower(strings.Join(strings.Fields(name), ""))
	for code, slug := range nhlNewsSlugs {
		if strings.HasSuffix(normalized, slug) {
			return code
		}
	}
	return abbrev(name)
}

func (c *Client) teamNews(code, lang string) ([]model.TeamNews, error) {
	slug := nhlNewsSlugs[code]
	if slug == "" {
		return nil, nil
	}
	prefix := "/" + slug + "/news/"
	if code == "MTL" && lang == i18n.FR {
		prefix = "/fr" + prefix
	}
	r, err := c.http.Get("https://www.nhl.com" + prefix)
	if err != nil {
		return nil, err
	}
	defer r.Body.Close()
	if r.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("NHL news HTTP %d", r.StatusCode)
	}
	return parseTeamNews(r.Body, prefix)
}

func htmlAttr(node *html.Node, key string) string {
	for _, attr := range node.Attr {
		if attr.Key == key {
			return attr.Val
		}
	}
	return ""
}

func nodeText(node *html.Node) string {
	var parts []string
	var visit func(*html.Node)
	visit = func(n *html.Node) {
		if n.Type == html.TextNode {
			parts = append(parts, strings.Fields(n.Data)...)
		}
		for ch := n.FirstChild; ch != nil; ch = ch.NextSibling {
			visit(ch)
		}
	}
	visit(node)
	return strings.Join(parts, " ")
}

func parseTeamNews(body io.Reader, prefix string) ([]model.TeamNews, error) {
	root, err := html.Parse(io.LimitReader(body, 4<<20))
	if err != nil {
		return nil, err
	}
	var news []model.TeamNews
	seen := map[string]bool{}
	var card func(*html.Node, *model.TeamNews)
	card = func(n *html.Node, story *model.TeamNews) {
		if n.Type == html.ElementNode {
			if story.Title == "" && (n.Data == "h2" || n.Data == "h3" || n.Data == "h4") {
				story.Title = nodeText(n)
			}
			if n.Data == "time" && story.PublishedAt.IsZero() {
				value := htmlAttr(n, "datetime")
				if len(value) >= 10 {
					story.PublishedAt, _ = time.Parse("2006-01-02", value[:10])
				}
			}
			if story.Summary == "" && n.Data == "p" {
				story.Summary = nodeText(n)
			}
		}
		for ch := n.FirstChild; ch != nil; ch = ch.NextSibling {
			card(ch, story)
		}
	}
	var visit func(*html.Node)
	visit = func(n *html.Node) {
		if len(news) >= 12 {
			return
		}
		if n.Type == html.ElementNode && n.Data == "a" {
			href := htmlAttr(n, "href")
			if u, err := url.Parse(href); err == nil && u.Host == "" && strings.HasPrefix(u.Path, prefix) && u.Path != prefix && !seen[u.Path] {
				story := model.TeamNews{URL: "https://www.nhl.com" + u.Path, Source: "NHL.com"}
				card(n, &story)
				if story.Title != "" && !story.PublishedAt.IsZero() {
					news = append(news, story)
					seen[u.Path] = true
				}
			}
		}
		for ch := n.FirstChild; ch != nil; ch = ch.NextSibling {
			visit(ch)
		}
	}
	visit(root)
	if len(news) == 0 {
		return nil, fmt.Errorf("NHL news cards unavailable")
	}
	return news, nil
}
