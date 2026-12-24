package model

import (
	"net/url"
	"strings"
	"unicode"
)

var feedSeparators = strings.NewReplacer(
	" / ", "|", " - ", "|", " \u2013 ", "|", " \u2014 ", "|", " \u00bb ", "|",
)

// Publisher returns the display name without changing the original RSS title.
func (a Article) Publisher() string {
	title := strings.TrimSpace(a.FeedTitle)
	if u, err := url.Parse(title); err == nil && u.Hostname() != "" {
		return strings.TrimPrefix(u.Hostname(), "www.")
	}
	parts := strings.Split(feedSeparators.Replace(title), "|")
	if len(parts) == 1 {
		return title
	}

	// Publishers can appear on either side of the section, e.g.
	// "Radio-Canada | Actualites" and "World news | The Guardian".
	var host string
	if link, err := url.Parse(a.URL); err == nil {
		host = publisherKey(link.Hostname())
	}
	var best string
	score := 0
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if best == "" {
			best = part
		}
		match := publisherKey(strings.TrimPrefix(strings.ToLower(part), "the "))
		if len(match) >= 3 && len(match) > score && strings.Contains(host, match) {
			best, score = part, len(match)
		}
	}
	if best == "" {
		return title
	}
	return best
}

func publisherKey(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, s)
}
