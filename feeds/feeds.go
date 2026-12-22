// Package feeds polls RSS/Atom sources.
package feeds

import (
	"context"
	"fmt"
	"html"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/mmcdole/gofeed"

	"news-reader/model"
	"news-reader/store"
)

var tagRE = regexp.MustCompile(`(?s)<[^>]*>`)

// Poller fetches enabled feeds.
type Poller struct {
	store  *store.Store
	client *http.Client
	parser *gofeed.Parser
}

// New creates a feed poller.
func New(st *store.Store) *Poller {
	p := gofeed.NewParser()
	p.UserAgent = "DailyReader/0.1 (+https://github.com/angedelamort/daily-rm)"
	return &Poller{
		store:  st,
		client: &http.Client{Timeout: 25 * time.Second},
		parser: p,
	}
}

// PollAll fetches every enabled feed and returns how many new articles were stored.
func (p *Poller) PollAll(ctx context.Context) (int, error) {
	feeds, err := p.store.EnabledFeeds()
	if err != nil {
		return 0, err
	}
	added := 0
	var first error
	for _, f := range feeds {
		n, err := p.PollOne(ctx, f)
		added += n
		if err != nil && first == nil {
			first = err
		}
	}
	return added, first
}

// PollOne fetches a single feed. Disabled feeds are skipped.
func (p *Poller) PollOne(ctx context.Context, f model.Feed) (int, error) {
	if !f.Enabled {
		return 0, nil
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, f.URL, nil)
	if err != nil {
		return 0, err
	}
	if f.ETag != "" {
		req.Header.Set("If-None-Match", f.ETag)
	}
	if f.LastModified != "" {
		req.Header.Set("If-Modified-Since", f.LastModified)
	}
	req.Header.Set("User-Agent", p.parser.UserAgent)
	resp, err := p.client.Do(req)
	if err != nil {
		_ = p.store.MarkFeedPoll(f.ID, "", f.ETag, f.LastModified, err.Error())
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotModified {
		_ = p.store.MarkFeedPoll(f.ID, "", f.ETag, f.LastModified, "")
		return 0, nil
	}
	if resp.StatusCode != http.StatusOK {
		err := fmt.Errorf("HTTP %d", resp.StatusCode)
		_ = p.store.MarkFeedPoll(f.ID, "", f.ETag, f.LastModified, err.Error())
		return 0, err
	}
	feed, err := p.parser.Parse(resp.Body)
	if err != nil {
		_ = p.store.MarkFeedPoll(f.ID, "", f.ETag, f.LastModified, err.Error())
		return 0, err
	}
	title := f.Title
	if feed.Title != "" {
		title = feed.Title
	}
	added := 0
	for _, item := range feed.Items {
		guid := item.GUID
		if guid == "" {
			guid = item.Link
		}
		if guid == "" {
			continue
		}
		summary := stripHTML(item.Description)
		if summary == "" {
			summary = stripHTML(item.Content)
		}
		art := model.Article{
			FeedID:   f.ID,
			GUID:     guid,
			URL:      item.Link,
			Title:    strings.TrimSpace(item.Title),
			Author:   itemAuthor(item),
			Summary:  summary,
			Synopsis: clip(summary, 280),
		}
		if item.PublishedParsed != nil {
			t := item.PublishedParsed.UTC()
			art.PublishedAt = &t
		} else if item.UpdatedParsed != nil {
			t := item.UpdatedParsed.UTC()
			art.PublishedAt = &t
		}
		_, inserted, err := p.store.UpsertArticle(art)
		if err != nil {
			continue
		}
		if inserted {
			added++
		}
	}
	_ = p.store.MarkFeedPoll(f.ID, title, resp.Header.Get("ETag"), resp.Header.Get("Last-Modified"), "")
	return added, nil
}

func itemAuthor(item *gofeed.Item) string {
	if item.Author != nil && item.Author.Name != "" {
		return item.Author.Name
	}
	if len(item.Authors) > 0 {
		return item.Authors[0].Name
	}
	return ""
}

func stripHTML(s string) string {
	s = tagRE.ReplaceAllString(s, " ")
	s = html.UnescapeString(s)
	return strings.Join(strings.Fields(s), " ")
}

func clip(s string, n int) string {
	s = strings.TrimSpace(s)
	if len([]rune(s)) <= n {
		return s
	}
	r := []rune(s)
	cut := n
	for cut > 40 && !unicode.IsSpace(r[cut]) {
		cut--
	}
	return strings.TrimSpace(string(r[:cut])) + "…"
}
