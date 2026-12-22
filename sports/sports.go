// Package sports fetches favorite-team scores from ESPN's site API.
package sports

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"news-reader/i18n"
	"news-reader/model"
	"news-reader/store"
)

// espnScore accepts either a string or {"displayValue":"3"} from ESPN.
type espnScore string

func (s *espnScore) UnmarshalJSON(b []byte) error {
	b = bytesTrim(b)
	if len(b) == 0 || string(b) == "null" {
		*s = ""
		return nil
	}
	if b[0] == '"' {
		var v string
		if err := json.Unmarshal(b, &v); err != nil {
			return err
		}
		*s = espnScore(v)
		return nil
	}
	var obj struct {
		DisplayValue string  `json:"displayValue"`
		Value        float64 `json:"value"`
	}
	if err := json.Unmarshal(b, &obj); err != nil {
		return err
	}
	if obj.DisplayValue != "" {
		*s = espnScore(obj.DisplayValue)
		return nil
	}
	*s = espnScore(fmt.Sprintf("%.0f", obj.Value))
	return nil
}

func bytesTrim(b []byte) []byte {
	i, j := 0, len(b)
	for i < j && (b[i] == ' ' || b[i] == '\n' || b[i] == '\t' || b[i] == '\r') {
		i++
	}
	for j > i && (b[j-1] == ' ' || b[j-1] == '\n' || b[j-1] == '\t' || b[j-1] == '\r') {
		j--
	}
	return b[i:j]
}

// Client caches ESPN responses.
type Client struct {
	store *store.Store
	http  *http.Client
	mu    sync.Mutex
	at    time.Time

	nhlMu sync.Mutex
	nhl   map[string]*nhlSnapshot
}

// New creates a sports client.
func New(st *store.Store) *Client {
	return &Client{store: st, http: &http.Client{Timeout: 20 * time.Second}, nhl: make(map[string]*nhlSnapshot)}
}

type espnSchedule struct {
	Events []espnEvent `json:"events"`
}

type espnEvent struct {
	Date         string `json:"date"`
	Name         string `json:"name"`
	ShortName    string `json:"shortName"`
	Competitions []struct {
		Status struct {
			Type struct {
				State       string `json:"state"`
				Completed   bool   `json:"completed"`
				ShortDetail string `json:"shortDetail"`
				Description string `json:"description"`
			} `json:"type"`
		} `json:"status"`
		Competitors []struct {
			HomeAway string    `json:"homeAway"`
			Score    espnScore `json:"score"`
			Team     struct {
				Abbreviation string `json:"abbreviation"`
				DisplayName  string `json:"displayName"`
				ShortName    string `json:"shortDisplayName"`
			} `json:"team"`
		} `json:"competitors"`
	} `json:"competitions"`
}

// Invalidate drops the ESPN refresh timer so the next Refresh fetches immediately.
func (c *Client) Invalidate() {
	c.mu.Lock()
	c.at = time.Time{}
	c.mu.Unlock()
}

// Refresh pulls schedules for favorite teams when the cache is older than a few minutes.
func (c *Client) Refresh() error {
	c.mu.Lock()
	if time.Since(c.at) < 3*time.Minute {
		c.mu.Unlock()
		return nil
	}
	c.mu.Unlock()

	teams, err := c.store.ListTeams()
	if err != nil {
		return err
	}
	var first error
	for _, t := range teams {
		games, err := c.fetchTeam(t)
		if err != nil {
			if first == nil {
				first = err
			}
			continue
		}
		_ = c.store.SaveGames(t.ID, games)
	}
	c.mu.Lock()
	c.at = time.Now()
	c.mu.Unlock()
	return first
}

func (c *Client) fetchTeam(t model.Team) ([]model.Game, error) {
	league := strings.ToLower(t.League)
	sport := sportPath(league)
	if sport == "" {
		return nil, fmt.Errorf("unsupported league %s", t.League)
	}
	url := fmt.Sprintf("https://site.api.espn.com/apis/site/v2/sports/%s/%s/teams/%s/schedule", sport, league, strings.ToLower(t.ESPNID))
	resp, err := c.http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("espn HTTP %d", resp.StatusCode)
	}
	var raw espnSchedule
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, err
	}
	var games []model.Game
	for _, ev := range raw.Events {
		g := model.Game{TeamID: t.ID, Status: "scheduled"}
		if ts, ok := parseESPNTime(ev.Date); ok {
			g.StartAt = &ts
		}
		if len(ev.Competitions) == 0 {
			continue
		}
		comp := ev.Competitions[0]
		state := comp.Status.Type.State
		switch state {
		case "in":
			g.Status = "live"
		case "post":
			g.Status = "final"
		default:
			g.Status = "scheduled"
		}
		for _, side := range comp.Competitors {
			abbr := strings.ToUpper(side.Team.Abbreviation)
			name := side.Team.ShortName
			if name == "" {
				name = side.Team.DisplayName
			}
			if strings.EqualFold(abbr, t.Abbrev) || strings.EqualFold(side.Team.Abbreviation, t.ESPNID) {
				g.TeamScore = string(side.Score)
			} else {
				g.Opponent = name
				g.OppScore = string(side.Score)
			}
		}
		if g.Opponent == "" {
			g.Opponent = ev.ShortName
		}
		games = append(games, g)
	}
	return games, nil
}

func parseESPNTime(v string) (time.Time, bool) {
	for _, layout := range []string{time.RFC3339, "2006-01-02T15:04Z", "2006-01-02T15:04:05Z"} {
		if ts, err := time.Parse(layout, v); err == nil {
			return ts, true
		}
	}
	return time.Time{}, false
}

func sportPath(league string) string {
	switch league {
	case "nhl":
		return "hockey"
	case "nba":
		return "basketball"
	case "nfl":
		return "football"
	case "mlb":
		return "baseball"
	case "mls":
		return "soccer"
	default:
		return ""
	}
}

// Featured picks the homepage sports chip for the local timezone.
func Featured(teams []model.Team, games []model.Game, tz, lang string) model.SportsChip {
	if len(teams) == 0 {
		return model.SportsChip{}
	}
	loc, err := time.LoadLocation(tz)
	if err != nil {
		loc = time.Local
	}
	now := time.Now().In(loc)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	tomorrow := today.Add(48 * time.Hour)

	var live, recent, upcoming *model.Game
	teamName := map[int64]model.Team{}
	for _, t := range teams {
		teamName[t.ID] = t
	}
	for i := range games {
		g := &games[i]
		if g.Status == "live" {
			live = g
			break
		}
		if g.StartAt == nil {
			continue
		}
		start := g.StartAt.In(loc)
		if g.Status == "final" && start.After(today) && start.Before(today.Add(24*time.Hour)) {
			recent = g
		}
		if g.Status == "scheduled" && start.After(now.Add(-3*time.Hour)) && start.Before(tomorrow) {
			if upcoming == nil || start.Before(upcoming.StartAt.In(loc)) {
				upcoming = g
			}
		}
	}
	pick := live
	if pick == nil {
		pick = recent
	}
	if pick == nil {
		pick = upcoming
	}
	if pick == nil {
		// Fall back to the next scheduled game so the chip stays useful.
		for i := range games {
			g := &games[i]
			if g.Status == "scheduled" && g.StartAt != nil && g.StartAt.After(now) {
				if pick == nil || g.StartAt.Before(*pick.StartAt) {
					pick = g
				}
			}
		}
	}
	if pick == nil {
		t := teams[0]
		if !strings.EqualFold(t.League, "nhl") {
			return model.SportsChip{}
		}
		return model.SportsChip{
			Visible: true, TeamID: t.ID, League: t.League,
			Home: t.Name, HomeAbbr: t.Abbrev, When: i18n.T(lang, "team_summary"),
		}
	}
	t := teamName[pick.TeamID]
	oppAbbr := abbrev(pick.Opponent)
	if strings.EqualFold(t.League, "nhl") {
		oppAbbr = nhlOpponentAbbrev(pick.Opponent)
	}
	chip := model.SportsChip{
		Visible:  true,
		League:   t.League,
		Home:     t.Abbrev,
		Away:     pick.Opponent,
		HomeAbbr: t.Abbrev,
		AwayAbbr: oppAbbr,
		Status:   pick.Status,
	}
	if strings.EqualFold(t.League, "nhl") {
		chip.TeamID = t.ID
	}
	if pick.Status == "live" || pick.Status == "final" {
		chip.Score = strings.TrimSpace(pick.TeamScore + "–" + pick.OppScore)
		if pick.Status == "final" {
			chip.When = i18n.T(lang, "final")
		} else {
			chip.When = i18n.T(lang, "live")
		}
	} else if pick.StartAt != nil {
		start := pick.StartAt.In(loc)
		if start.Year() == now.Year() && start.YearDay() == now.YearDay() {
			chip.When = i18n.T(lang, "tonight") + " " + start.Format("15:04")
		} else if start.Year() == now.Year() && start.YearDay() == now.YearDay()+1 {
			chip.When = i18n.T(lang, "tomorrow") + " " + start.Format("15:04")
		} else {
			chip.When = i18n.FormatChipDay(start, lang)
		}
	}
	return chip
}

func abbrev(name string) string {
	parts := strings.Fields(name)
	if len(parts) == 0 {
		return ""
	}
	last := []rune(parts[len(parts)-1])
	if len(last) >= 3 {
		return strings.ToUpper(string(last[:3]))
	}
	return strings.ToUpper(string(last))
}
