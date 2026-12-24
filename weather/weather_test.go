package weather

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"news-reader/model"
)

func TestIconName(t *testing.T) {
	if IconName(0) != "sun" {
		t.Fatal(IconName(0))
	}
	if IconName(61) != "rain_light" {
		t.Fatal(IconName(61))
	}
	if IconNameAt(0, false) != "night_clear" {
		t.Fatal(IconNameAt(0, false))
	}
}

func TestCompass(t *testing.T) {
	if compass(0) != "N" || compass(90) != "E" {
		t.Fatalf("%s %s", compass(0), compass(90))
	}
}

func TestHistoricalHighs(t *testing.T) {
	a, b := 2.0, 7.0
	means := meanHighs([]string{"2021-01-01", "2022-01-01", "2023-01-01", "2024-01-01", "2025-01-01", "2024-02-29", "2025-01-02"}, []*float64{&a, &a, &b, &b, &b, &a, nil})
	if len(means) != 1 || means["01-01"] != 5 {
		t.Fatalf("means %v", means)
	}
	client := &Client{historyKey: "1,2,UTC,2026", history: means}
	days := []model.DailyWX{{Date: "2026-01-01"}, {Date: "2026-01-02"}}
	w := model.Weather{Daily: days}
	client.CompareHighs(&w, 1, 2, "UTC")
	if w.Daily[0].HistoricalHigh == nil || *w.Daily[0].HistoricalHigh != 5 || w.Daily[1].HistoricalHigh != nil || days[0].HistoricalHigh != nil {
		t.Fatal("missing or shared comparison")
	}
}

type archiveTransport func(*http.Request) (*http.Response, error)

func (f archiveTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestArchiveRequestAndCache(t *testing.T) {
	calls := 0
	c := New()
	c.http.Transport = archiveTransport(func(r *http.Request) (*http.Response, error) {
		calls++
		q := r.URL.Query()
		if q.Get("daily") != "temperature_2m_max" || q.Get("start_date") != "2021-01-01" || q.Get("end_date") != "2025-12-31" || q.Get("timezone") != "America/Toronto" {
			t.Fatalf("unexpected request %s", r.URL)
		}
		data := `{"daily":{"time":["2021-12-24","2022-12-24","2023-12-24","2024-12-24","2025-12-24"],"temperature_2m_max":[-5,-1,0,2,4]}}`
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(data))}, nil
	})
	w := model.Weather{Daily: []model.DailyWX{{Date: "2026-12-24"}}}
	c.CompareHighs(&w, 45, -73, "America/Toronto")
	c.CompareHighs(&w, 45, -73, "America/Toronto")
	if calls != 1 || w.Daily[0].HistoricalHigh == nil || *w.Daily[0].HistoricalHigh != 0 {
		t.Fatal("archive comparison not cached")
	}
}
