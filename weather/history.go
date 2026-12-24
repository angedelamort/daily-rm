package weather

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"news-reader/model"
)

// CompareHighs attaches the average maximum for the same calendar day.
// Clone the slice because other views can still be reading the forecast.
func (c *Client) CompareHighs(w *model.Weather, lat, lon float64, tz string) {
	means := c.historicalHighs(lat, lon, tz, w.Daily)
	w.Daily = append([]model.DailyWX(nil), w.Daily...)
	for i, d := range w.Daily {
		if len(d.Date) == 10 {
			if value, ok := means[d.Date[5:]]; ok {
				w.Daily[i].HistoricalHigh = &value
			}
		}
	}
}

func (c *Client) historicalHighs(lat, lon float64, tz string, days []model.DailyWX) map[string]float64 {
	if len(days) == 0 {
		return nil
	}
	first, err := time.Parse(time.DateOnly, days[0].Date)
	if err != nil {
		return nil
	}
	if tz == "" {
		tz = "America/Toronto"
	}
	year := first.Year()
	key := fmt.Sprintf("%g,%g,%s,%d", lat, lon, tz, year)
	c.historyMu.Lock()
	defer c.historyMu.Unlock()
	if c.historyKey == key && (c.history != nil || time.Since(c.historyAt) < time.Hour) {
		return c.history
	}
	c.historyKey, c.historyAt, c.history = key, time.Now(), nil
	q := url.Values{
		"latitude":   {fmt.Sprint(lat)},
		"longitude":  {fmt.Sprint(lon)},
		"timezone":   {tz},
		"start_date": {fmt.Sprintf("%d-01-01", year-5)},
		"end_date":   {fmt.Sprintf("%d-12-31", year-1)},
		"daily":      {"temperature_2m_max"},
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://archive-api.open-meteo.com/v1/archive?"+q.Encode(), nil)
	if err != nil {
		return nil
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	var raw struct {
		Daily struct {
			Dates []string   `json:"time"`
			Highs []*float64 `json:"temperature_2m_max"`
		}
	}
	if resp.StatusCode != http.StatusOK || json.NewDecoder(resp.Body).Decode(&raw) != nil {
		return nil
	}
	if values := meanHighs(raw.Daily.Dates, raw.Daily.Highs); len(values) > 0 {
		c.history = values
	}
	return c.history
}

func meanHighs(dates []string, highs []*float64) map[string]float64 {
	sums := map[string]float64{}
	counts := map[string]int{}
	for i, date := range dates {
		if len(date) != 10 || i >= len(highs) || highs[i] == nil {
			continue
		}
		key := date[5:]
		sums[key] += *highs[i]
		counts[key]++
	}
	for key, sum := range sums {
		if counts[key] < 5 {
			delete(sums, key)
			continue
		}
		sums[key] = sum / 5
	}
	return sums
}
