// Package calendar fetches iCal URLs and expands today/tomorrow events.
package calendar

import (
	"bufio"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"news-reader/model"
)

// Client caches calendar fetches.
type Client struct {
	http *http.Client
	mu   sync.Mutex
	last model.Agenda
	at   time.Time
	key  string
}

// New creates a calendar client.
func New() *Client {
	return &Client{http: &http.Client{Timeout: 20 * time.Second}}
}

// Get returns today and tomorrow events for the configured URLs.
func (c *Client) Get(urls []string, tz string) model.Agenda {
	if len(urls) == 0 {
		return model.Agenda{}
	}
	key := tz + "|" + strings.Join(urls, ",")
	c.mu.Lock()
	if c.key == key && time.Since(c.at) < 15*time.Minute && c.last.Error == "" {
		a := c.last
		c.mu.Unlock()
		return a
	}
	prev := c.last
	c.mu.Unlock()

	a, err := c.fetch(urls, tz)
	c.mu.Lock()
	defer c.mu.Unlock()
	if err != nil {
		if prev.Today == nil && prev.Tomorrow == nil {
			return model.Agenda{Error: err.Error(), Stale: true}
		}
		prev.Stale = true
		prev.Error = err.Error()
		return prev
	}
	c.last = a
	c.at = time.Now()
	c.key = key
	return a
}

func (c *Client) fetch(urls []string, tz string) (model.Agenda, error) {
	loc, err := time.LoadLocation(tz)
	if err != nil {
		loc = time.Local
	}
	now := time.Now().In(loc)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	tomorrow := today.Add(24 * time.Hour)
	dayAfter := tomorrow.Add(24 * time.Hour)

	var events []model.Event
	var first error
	for _, u := range urls {
		got, err := c.fetchOne(u, loc)
		if err != nil {
			if first == nil {
				first = err
			}
			continue
		}
		events = append(events, got...)
	}
	if len(events) == 0 && first != nil {
		return model.Agenda{}, first
	}
	var agenda model.Agenda
	for _, e := range events {
		start := e.Start.In(loc)
		switch {
		case !start.Before(today) && start.Before(tomorrow):
			agenda.Today = appendEvent(agenda.Today, e)
		case !start.Before(tomorrow) && start.Before(dayAfter):
			agenda.Tomorrow = appendEvent(agenda.Tomorrow, e)
		}
	}
	return agenda, nil
}

func appendEvent(list []model.Event, e model.Event) []model.Event {
	if len(list) >= 8 {
		return list
	}
	return append(list, e)
}

func (c *Client) fetchOne(raw string, loc *time.Location) ([]model.Event, error) {
	resp, err := c.http.Get(raw)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("calendar HTTP %d", resp.StatusCode)
	}
	return parseICS(resp.Body, loc)
}

type rawEvent struct {
	start, end time.Time
	title      string
	allDay     bool
	rrule      string
}

func parseICS(r io.Reader, loc *time.Location) ([]model.Event, error) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 2<<20)
	var lines []string
	for sc.Scan() {
		line := sc.Text()
		if len(lines) > 0 && (strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t")) {
			lines[len(lines)-1] += strings.TrimSpace(line)
			continue
		}
		lines = append(lines, line)
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	var events []rawEvent
	var cur *rawEvent
	for _, line := range lines {
		switch {
		case line == "BEGIN:VEVENT":
			cur = &rawEvent{}
		case line == "END:VEVENT":
			if cur != nil && !cur.start.IsZero() {
				events = append(events, *cur)
			}
			cur = nil
		case cur == nil:
			continue
		case strings.HasPrefix(line, "SUMMARY"):
			cur.title = unescapeICS(propValue(line))
		case strings.HasPrefix(line, "DTSTART"):
			cur.start, cur.allDay = parseICSTime(line, loc)
		case strings.HasPrefix(line, "DTEND"):
			cur.end, _ = parseICSTime(line, loc)
		case strings.HasPrefix(line, "RRULE"):
			cur.rrule = propValue(line)
		}
	}
	now := time.Now().In(loc)
	windowStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	windowEnd := windowStart.Add(48 * time.Hour)
	var out []model.Event
	for _, e := range events {
		for _, occ := range expand(e, windowStart, windowEnd, loc) {
			out = append(out, occ)
		}
	}
	return out, nil
}

func expand(e rawEvent, from, to time.Time, loc *time.Location) []model.Event {
	base := model.Event{Start: e.start, End: e.end, Title: e.title, AllDay: e.allDay}
	if e.rrule == "" {
		if !e.start.Before(to) || (!e.end.IsZero() && e.end.Before(from)) || (e.end.IsZero() && e.start.Before(from)) {
			if e.start.Before(from) || !e.start.Before(to) {
				return nil
			}
		}
		if e.start.Before(from) || !e.start.Before(to) {
			return nil
		}
		return []model.Event{base}
	}
	freq := rruleField(e.rrule, "FREQ")
	var out []model.Event
	cur := e.start
	dur := e.end.Sub(e.start)
	for i := 0; i < 400 && cur.Before(to); i++ {
		if !cur.Before(from) && cur.Before(to) {
			item := base
			item.Start = cur
			if !e.end.IsZero() {
				item.End = cur.Add(dur)
			}
			out = append(out, item)
		}
		switch freq {
		case "DAILY":
			cur = cur.Add(24 * time.Hour)
		case "WEEKLY":
			cur = cur.Add(7 * 24 * time.Hour)
		case "MONTHLY":
			cur = cur.AddDate(0, 1, 0)
		default:
			if i == 0 && !e.start.Before(from) && e.start.Before(to) {
				return []model.Event{base}
			}
			return out
		}
	}
	_ = loc
	return out
}

func rruleField(rule, key string) string {
	for _, part := range strings.Split(rule, ";") {
		k, v, ok := strings.Cut(part, "=")
		if ok && strings.EqualFold(k, key) {
			return strings.ToUpper(v)
		}
	}
	return ""
}

func propValue(line string) string {
	_, v, ok := strings.Cut(line, ":")
	if !ok {
		return ""
	}
	return v
}

func parseICSTime(line string, loc *time.Location) (time.Time, bool) {
	val := propValue(line)
	allDay := strings.Contains(line, "VALUE=DATE") || (len(val) == 8 && !strings.Contains(val, "T"))
	if allDay && len(val) >= 8 {
		t, err := time.ParseInLocation("20060102", val[:8], loc)
		return t, err == nil
	}
	if strings.HasSuffix(val, "Z") {
		t, err := time.Parse("20060102T150405Z", val)
		if err == nil {
			return t.In(loc), false
		}
	}
	if i := strings.Index(line, "TZID="); i >= 0 {
		rest := line[i+5:]
		tzid, _, _ := strings.Cut(rest, ":")
		tzid = strings.TrimSuffix(tzid, ";VALUE=DATE-TIME")
		if loc2, err := time.LoadLocation(tzid); err == nil {
			loc = loc2
		}
	}
	t, err := time.ParseInLocation("20060102T150405", strings.TrimSuffix(val, "Z"), loc)
	if err != nil {
		return time.Time{}, false
	}
	return t, false
}

func unescapeICS(s string) string {
	s = strings.ReplaceAll(s, `\,`, ",")
	s = strings.ReplaceAll(s, `\;`, ";")
	s = strings.ReplaceAll(s, `\n`, " ")
	s = strings.ReplaceAll(s, `\\`, `\`)
	return s
}
