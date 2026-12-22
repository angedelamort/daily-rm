package sports

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"news-reader/model"
)

type nhlTestTransport map[string]string

func (responses nhlTestTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	body, ok := responses[r.URL.Path]
	if !ok {
		return nil, fmt.Errorf("unavailable %s", r.URL.Path)
	}
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
}

func TestNHLTeamDashboard(t *testing.T) {
	responses := nhlTestTransport{
		"/v1/standings/now": `{"standings":[
			{"teamAbbrev":{"default":"MTL"},"teamName":{"default":"Montréal Canadiens"},
			 "placeName":{"default":"Montréal"},"divisionName":"Atlantic","conferenceName":"Eastern",
			 "seasonId":20262027,"wildcardSequence":1,"divisionSequence":4,"gamesPlayed":37,
			 "wins":18,"losses":12,"otLosses":7,"points":43,"goalFor":108,"goalAgainst":111},
			{"teamAbbrev":{"default":"BUF"},"placeName":{"default":"Buffalo"},
			 "divisionName":"Atlantic","conferenceName":"Eastern","wildcardSequence":2,"points":41}
		]}`,
		"/v1/club-schedule-season/MTL/now": `{"games":[
			{"season":20262027,"gameType":2,"startTimeUTC":"2026-12-19T23:00:00Z","gameState":"OFF","gameScheduleState":"OK",
			 "awayTeam":{"abbrev":"MTL","score":4},"homeTeam":{"abbrev":"MIN","score":3},
			 "gameOutcome":{"lastPeriodType":"OT"}},
			{"season":20262027,"gameType":2,"startTimeUTC":"2026-12-23T00:00:00Z","gameState":"FUT","gameScheduleState":"OK",
			 "awayTeam":{"abbrev":"MTL"},"homeTeam":{"abbrev":"CBJ","commonName":{"default":"Blue Jackets"}},
			 "tvBroadcasts":[{"countryCode":"CA","network":"RDS"},{"countryCode":"US","network":"CBJHN"}]},
			{"season":20262027,"gameType":2,"startTimeUTC":"2026-12-27T00:00:00Z","gameState":"FUT","gameScheduleState":"OK",
			 "homeTeam":{"abbrev":"MTL"},"awayTeam":{"abbrev":"TOR"}}
		]}`,
		"/v1/club-stats/MTL/now": `{"season":"20262027","gameType":2,"skaters":[
			{"firstName":{"default":"Nick"},"lastName":{"default":"Suzuki"},"gamesPlayed":31,"points":35,"goals":14,"assists":21},
			{"firstName":{"default":"Cole"},"lastName":{"default":"Caufield"},"gamesPlayed":37,"points":27,"goals":15,"assists":12}
		],"goalies":[{"firstName":{"default":"Jacob"},"lastName":{"default":"Fowler"},"gamesPlayed":22,"wins":12,"savePercentage":0.909}]}`,
		"/fr/canadiens/news/": `<html><a href="/fr/canadiens/news/preview"><article>
			<h3>Avant-match à Columbus</h3><time datetime="2026-12-22T14:27:00">22 déc.</time>
		</article></a></html>`,
	}
	client := New(nil)
	client.http = &http.Client{Transport: responses}
	team := model.Team{ID: 1, League: "nhl", Name: "Montréal Canadiens", Abbrev: "MTL", ESPNID: "mtl"}
	now := time.Date(2026, 12, 22, 16, 0, 0, 0, time.FixedZone("EST", -5*60*60))
	page, _ := client.TeamDashboard(team, "fr", now)
	if page.Stale || page.Season != 20262027 || page.Standing == nil || page.Standing.Points != 43 || !page.RaceWildcard {
		t.Fatalf("wrong standing or season: %+v", page)
	}
	if page.LiveOrNext == nil || page.LiveOrNext.OpponentAbbr != "CBJ" || page.LiveOrNext.StartAt.Hour() != 19 || strings.Join(page.LiveOrNext.Broadcasts, ",") != "RDS" {
		t.Fatalf("wrong next game: %+v", page.LiveOrNext)
	}
	if page.Last == nil || page.Last.TeamScore != "4" || page.Last.Outcome != "OT" || page.PointStreak != 1 || len(page.Upcoming) != 1 {
		t.Fatalf("wrong final/upcoming games: %+v", page)
	}
	if len(page.Leaders) != 4 || page.Leaders[0].Name != "Nick Suzuki" || page.Leaders[1].Value != "15" || page.Leaders[3].Value != "12" {
		t.Fatalf("wrong leaders: %+v", page.Leaders)
	}
	if len(page.News) != 1 || page.News[0].ArticleID != 0 || page.News[0].Title != "Avant-match à Columbus" {
		t.Fatalf("wrong news: %+v", page.News)
	}
	// A failed refresh preserves successful data from the previous request.
	client.nhl["MTL/fr"].attempted = time.Time{}
	client.http.Transport = nhlTestTransport{}
	page, _ = client.TeamDashboard(team, "fr", now)
	if !page.Stale || page.Standing == nil || page.LiveOrNext == nil || len(page.Leaders) != 4 {
		t.Fatalf("last good data was lost: %+v", page)
	}
}
