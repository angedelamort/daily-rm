package app

import (
	"database/sql"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"time"

	"news-reader/i18n"
	"news-reader/model"
	"news-reader/render"
)

// TeamScreen renders the selected favorite club and its matching local controls.
func (a *App) TeamScreen(id int64) (model.TeamScreen, error) {
	teams, err := a.Store.ListTeams()
	if err != nil {
		return model.TeamScreen{}, err
	}
	var team *model.Team
	for i := range teams {
		if teams[i].ID == id {
			team = &teams[i]
			break
		}
	}
	if team == nil {
		return model.TeamScreen{}, sql.ErrNoRows
	}
	settings := a.Store.LoadSettings()
	lang := i18n.Norm(settings.Language)
	page, logo := a.Sports.TeamDashboard(*team, lang, time.Now().In(a.loc()))
	articles, err := a.Store.HomepageArticles("sports", 150)
	if err == nil {
		page.News = mergeTeamNews(page, articles)
	}
	img, hits := render.DrawTeam(page, logo)
	b := encodePNG(img)
	if len(b) == 0 {
		return model.TeamScreen{}, fmt.Errorf("could not encode team screen")
	}
	return model.TeamScreen{PNG: b, Hits: hits, Language: lang}, nil
}

func newsURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" {
		return ""
	}
	return strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.") + strings.TrimRight(u.Path, "/")
}

func mergeTeamNews(page model.TeamPage, articles []model.Article) []model.TeamNews {
	news := append([]model.TeamNews(nil), page.News...)
	for _, art := range articles {
		matched := false
		for i := range news {
			sameURL := newsURL(art.URL) != "" && newsURL(art.URL) == newsURL(news[i].URL)
			sameTitle := strings.EqualFold(strings.TrimSpace(art.Title), strings.TrimSpace(news[i].Title))
			if sameURL || sameTitle {
				news[i].ArticleID = art.ID
				matched = true
				break
			}
		}
		if matched || !teamArticle(page, art) {
			continue
		}
		item := model.TeamNews{Title: art.Title, Summary: art.Synopsis, Source: art.Publisher(), URL: art.URL, ArticleID: art.ID}
		if item.Source == "" {
			item.Source = "Daily Reader"
		}
		if art.PublishedAt != nil {
			item.PublishedAt = art.PublishedAt.In(page.Now.Location())
		}
		news = append(news, item)
	}
	sort.SliceStable(news, func(i, j int) bool { return news[i].PublishedAt.After(news[j].PublishedAt) })
	return news[:min(3, len(news))]
}

func teamArticle(page model.TeamPage, art model.Article) bool {
	text := strings.ToLower(art.Title + " " + art.Synopsis)
	names := []string{page.Name, page.Team.Name}
	if page.Abbrev == "MTL" {
		names = append(names, "Canadiens", "Tricolore", "Habs")
	} else {
		// The nickname is helpful for headlines that omit the city. Avoid
		// ambiguous short abbreviations, which often match unrelated stories.
		words := strings.Fields(page.Team.Name)
		if len(words) > 1 && len(words[len(words)-1]) >= 5 {
			names = append(names, words[len(words)-1])
		}
	}
	for _, name := range names {
		if name != "" && strings.Contains(text, strings.ToLower(name)) {
			return true
		}
	}
	return false
}
