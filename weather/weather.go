// Package weather fetches Open-Meteo forecasts.
package weather

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"sync"
	"time"

	"news-reader/model"
)

// Client caches the last successful forecast.
type Client struct {
	historyMu  sync.Mutex
	historyKey string
	history    map[string]float64
	historyAt  time.Time
	http       *http.Client
	mu         sync.Mutex
	last       model.Weather
	at         time.Time
	key        string
}

// New creates a weather client.
func New() *Client {
	return &Client{http: &http.Client{Timeout: 20 * time.Second}}
}

// Invalidate drops the cached forecast so the next Get fetches immediately.
func (c *Client) Invalidate() {
	c.mu.Lock()
	c.at = time.Time{}
	c.mu.Unlock()
}

type omResp struct {
	Current struct {
		Temp     float64 `json:"temperature_2m"`
		Feels    float64 `json:"apparent_temperature"`
		Humidity int     `json:"relative_humidity_2m"`
		Precip   int     `json:"precipitation_probability"`
		PrecipMm float64 `json:"precipitation"`
		Code     int     `json:"weather_code"`
		Wind     float64 `json:"wind_speed_10m"`
		Gust     float64 `json:"wind_gusts_10m"`
		WindDir  float64 `json:"wind_direction_10m"`
		Pressure float64 `json:"surface_pressure"`
		Cloud    int     `json:"cloud_cover"`
		UV       float64 `json:"uv_index"`
		IsDay    *int    `json:"is_day"`
	} `json:"current"`
	Hourly struct {
		Time   []string  `json:"time"`
		Temp   []float64 `json:"temperature_2m"`
		Precip []int     `json:"precipitation_probability"`
		Wind   []float64 `json:"wind_speed_10m"`
		Code   []int     `json:"weather_code"`
		IsDay  []int     `json:"is_day"`
	} `json:"hourly"`
	Daily struct {
		Time     []string  `json:"time"`
		Code     []int     `json:"weather_code"`
		High     []float64 `json:"temperature_2m_max"`
		Low      []float64 `json:"temperature_2m_min"`
		Precip   []int     `json:"precipitation_probability_max"`
		PrecipMm []float64 `json:"precipitation_sum"`
		UV       []float64 `json:"uv_index_max"`
		Wind     []float64 `json:"wind_speed_10m_max"`
		Sunrise  []string  `json:"sunrise"`
		Sunset   []string  `json:"sunset"`
	} `json:"daily"`
}

// Get returns a cached or fresh forecast for the location.
func (c *Client) Get(lat, lon float64, label, tz string) model.Weather {
	key := fmt.Sprintf("%.3f,%.3f,%s", lat, lon, tz)
	c.mu.Lock()
	if c.key == key && time.Since(c.at) < 30*time.Minute && c.last.Error == "" {
		w := c.last
		c.mu.Unlock()
		return w
	}
	var prev model.Weather
	if c.key == key {
		prev = c.last
	}
	c.mu.Unlock()

	w, err := c.fetch(lat, lon, label, tz)
	c.mu.Lock()
	defer c.mu.Unlock()
	if err != nil {
		if prev.UpdatedAt.IsZero() {
			return model.Weather{Label: label, Error: err.Error(), Stale: true}
		}
		prev.Stale = true
		prev.Error = err.Error()
		return prev
	}
	go c.historicalHighs(lat, lon, tz, w.Daily)
	c.last = w
	c.at = time.Now()
	c.key = key
	return w
}

func (c *Client) fetch(lat, lon float64, label, tz string) (model.Weather, error) {
	if tz == "" {
		tz = "America/Toronto"
	}
	q := url.Values{}
	q.Set("latitude", fmt.Sprintf("%g", lat))
	q.Set("longitude", fmt.Sprintf("%g", lon))
	q.Set("current", "temperature_2m,apparent_temperature,relative_humidity_2m,precipitation_probability,precipitation,weather_code,wind_speed_10m,wind_gusts_10m,wind_direction_10m,surface_pressure,cloud_cover,uv_index,is_day")
	q.Set("hourly", "temperature_2m,precipitation_probability,weather_code,wind_speed_10m,is_day")
	q.Set("daily", "weather_code,temperature_2m_max,temperature_2m_min,precipitation_probability_max,precipitation_sum,uv_index_max,wind_speed_10m_max,sunrise,sunset")
	q.Set("timezone", tz)
	q.Set("forecast_days", "16")
	q.Set("wind_speed_unit", "kmh")
	resp, err := c.http.Get("https://api.open-meteo.com/v1/forecast?" + q.Encode())
	if err != nil {
		return model.Weather{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return model.Weather{}, fmt.Errorf("open-meteo HTTP %d", resp.StatusCode)
	}
	var raw omResp
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return model.Weather{}, err
	}
	loc, err := time.LoadLocation(tz)
	if err != nil {
		loc = time.Local
	}
	now := time.Now().In(loc)
	w := model.Weather{
		Label:     label,
		UpdatedAt: time.Now().UTC(),
		Current: model.CurrentWX{
			TempC:        raw.Current.Temp,
			FeelsC:       raw.Current.Feels,
			Humidity:     raw.Current.Humidity,
			PrecipChance: raw.Current.Precip,
			PrecipMm:     raw.Current.PrecipMm,
			WindKmh:      raw.Current.Wind,
			GustKmh:      raw.Current.Gust,
			WindDir:      compass(raw.Current.WindDir),
			PressureHPa:  raw.Current.Pressure,
			CloudCover:   raw.Current.Cloud,
			UVIndex:      raw.Current.UV,
			Code:         raw.Current.Code,
			Icon:         IconNameAt(raw.Current.Code, currentIsDay(raw.Current.IsDay)),
		},
	}
	w.Morning = bucket(raw, now, 8)
	w.Afternoon = bucket(raw, now, 14)
	w.Evening = bucket(raw, now, 19)
	if len(raw.Daily.Sunrise) > 0 {
		w.Sunrise = clock(raw.Daily.Sunrise[0])
	}
	if len(raw.Daily.Sunset) > 0 {
		w.Sunset = clock(raw.Daily.Sunset[0])
	}
	w.Hourly = upcomingHours(raw, now, 12)
	for i := 0; i < len(raw.Daily.Time) && len(w.Daily) < 14; i++ {
		day, _ := time.ParseInLocation("2006-01-02", raw.Daily.Time[i], loc)
		item := model.DailyWX{Date: raw.Daily.Time[i], Weekday: day.Format("Mon")}
		if i < len(raw.Daily.High) {
			item.HighC = raw.Daily.High[i]
		}
		if i < len(raw.Daily.Low) {
			item.LowC = raw.Daily.Low[i]
		}
		if i < len(raw.Daily.Precip) {
			item.PrecipChance = raw.Daily.Precip[i]
		}
		if i < len(raw.Daily.PrecipMm) {
			item.PrecipMm = raw.Daily.PrecipMm[i]
		}
		if i < len(raw.Daily.UV) {
			item.UVIndex = raw.Daily.UV[i]
		}
		if i < len(raw.Daily.Wind) {
			item.WindKmh = raw.Daily.Wind[i]
		}
		if i < len(raw.Daily.Sunrise) {
			item.Sunrise = clock(raw.Daily.Sunrise[i])
		}
		if i < len(raw.Daily.Sunset) {
			item.Sunset = clock(raw.Daily.Sunset[i])
		}
		if i < len(raw.Daily.Code) {
			item.Code = raw.Daily.Code[i]
			item.Icon = IconName(raw.Daily.Code[i])
		}
		w.Daily = append(w.Daily, item)
	}
	w.Air = c.airQuality(lat, lon, tz)
	return w, nil
}

func upcomingHours(raw omResp, now time.Time, n int) []model.HourWX {
	var out []model.HourWX
	start := now.Truncate(time.Hour)
	for i, t := range raw.Hourly.Time {
		ts, err := time.ParseInLocation("2006-01-02T15:04", t, now.Location())
		if err != nil {
			continue
		}
		if ts.Before(start) {
			continue
		}
		h := model.HourWX{Time: ts.Format("15:04")}
		if i < len(raw.Hourly.Temp) {
			h.TempC = raw.Hourly.Temp[i]
		}
		if i < len(raw.Hourly.Precip) {
			h.PrecipChance = raw.Hourly.Precip[i]
		}
		if i < len(raw.Hourly.Wind) {
			h.WindKmh = raw.Hourly.Wind[i]
		}
		day := ts.Hour() >= 7 && ts.Hour() < 19
		if i < len(raw.Hourly.IsDay) {
			day = raw.Hourly.IsDay[i] != 0
		}
		if i < len(raw.Hourly.Code) {
			h.Icon = IconNameAt(raw.Hourly.Code[i], day)
		}
		out = append(out, h)
		if len(out) >= n {
			break
		}
	}
	return out
}

func (c *Client) airQuality(lat, lon float64, tz string) model.AirWX {
	q := url.Values{}
	q.Set("latitude", fmt.Sprintf("%g", lat))
	q.Set("longitude", fmt.Sprintf("%g", lon))
	q.Set("current", "european_aqi,pm2_5,pm10")
	q.Set("timezone", tz)
	resp, err := c.http.Get("https://air-quality-api.open-meteo.com/v1/air-quality?" + q.Encode())
	if err != nil {
		return model.AirWX{}
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return model.AirWX{}
	}
	var raw struct {
		Current struct {
			AQI  float64 `json:"european_aqi"`
			PM25 float64 `json:"pm2_5"`
			PM10 float64 `json:"pm10"`
		} `json:"current"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return model.AirWX{}
	}
	aqi := int(raw.Current.AQI + 0.5)
	return model.AirWX{AQI: aqi, PM25: raw.Current.PM25, PM10: raw.Current.PM10, Label: aqiLabel(aqi)}
}

func aqiLabel(aqi int) string {
	switch {
	case aqi <= 0:
		return ""
	case aqi <= 20:
		return "good"
	case aqi <= 40:
		return "fair"
	case aqi <= 60:
		return "moderate"
	case aqi <= 80:
		return "poor"
	case aqi <= 100:
		return "very_poor"
	default:
		return "extreme"
	}
}

func bucket(raw omResp, now time.Time, hour int) model.DayPart {
	want := time.Date(now.Year(), now.Month(), now.Day(), hour, 0, 0, 0, now.Location()).Format("2006-01-02T15:04")
	for i, t := range raw.Hourly.Time {
		if t == want || (len(t) >= 13 && t[:13] == want[:13]) {
			p := model.DayPart{}
			if i < len(raw.Hourly.Temp) {
				p.TempC = raw.Hourly.Temp[i]
			}
			if i < len(raw.Hourly.Precip) {
				p.PrecipChance = raw.Hourly.Precip[i]
			}
			if i < len(raw.Hourly.Code) {
				p.Code = raw.Hourly.Code[i]
				p.Icon = IconNameAt(raw.Hourly.Code[i], hour >= 7 && hour < 19)
			}
			return p
		}
	}
	return model.DayPart{TempC: raw.Current.Temp, Code: raw.Current.Code, Icon: IconNameAt(raw.Current.Code, hour >= 7 && hour < 19)}
}

func clock(iso string) string {
	if len(iso) >= 16 {
		return iso[11:16]
	}
	return iso
}

func compass(deg float64) string {
	dirs := []string{"N", "NE", "E", "SE", "S", "SW", "W", "NW"}
	i := int(math.Mod(deg+22.5, 360) / 45)
	if i < 0 || i >= len(dirs) {
		return "N"
	}
	return dirs[i]
}

// IconName maps WMO weather codes to a daytime illustration id.
func IconName(code int) string {
	return IconNameAt(code, true)
}

// IconNameAt maps a WMO code to a weather illustration, with night variants.
func IconNameAt(code int, day bool) string {
	name := wmoIcon(code)
	if day {
		return name
	}
	switch name {
	case "sun":
		return "night_clear"
	case "mostly_sunny":
		return "night_mostly_clear"
	case "partly":
		return "night_partly"
	case "fog", "freezing_fog":
		return "night_fog"
	case "rain_light", "rain", "rain_heavy", "rain_shower_light", "rain_shower", "rain_shower_heavy", "drizzle", "drizzle_light", "drizzle_heavy":
		return "night_rain"
	case "snow_light", "snow", "snow_heavy", "snow_grains", "snow_shower_light", "snow_shower_heavy":
		return "night_snow"
	case "storm", "storm_hail_light", "storm_hail_heavy", "storm_heavy":
		return "night_storm"
	default:
		return name
	}
}

func currentIsDay(v *int) bool {
	if v == nil {
		return true
	}
	return *v != 0
}

func wmoIcon(code int) string {
	switch code {
	case 0:
		return "sun"
	case 1:
		return "mostly_sunny"
	case 2:
		return "partly"
	case 3:
		return "overcast"
	case 45:
		return "fog"
	case 48:
		return "freezing_fog"
	case 51:
		return "drizzle_light"
	case 53:
		return "drizzle"
	case 55:
		return "drizzle_heavy"
	case 56:
		return "freezing_drizzle_light"
	case 57:
		return "freezing_drizzle_heavy"
	case 61:
		return "rain_light"
	case 63:
		return "rain"
	case 65:
		return "rain_heavy"
	case 66:
		return "freezing_rain_light"
	case 67:
		return "freezing_rain_heavy"
	case 71:
		return "snow_light"
	case 73:
		return "snow"
	case 75:
		return "snow_heavy"
	case 77:
		return "snow_grains"
	case 80:
		return "rain_shower_light"
	case 81:
		return "rain_shower"
	case 82:
		return "rain_shower_heavy"
	case 85:
		return "snow_shower_light"
	case 86:
		return "snow_shower_heavy"
	case 95:
		return "storm"
	case 96:
		return "storm_hail_light"
	case 99:
		return "storm_hail_heavy"
	default:
		if code >= 1 && code <= 3 {
			return "partly"
		}
		if code >= 51 && code <= 67 {
			return "rain"
		}
		if code >= 71 && code <= 77 {
			return "snow"
		}
		if code >= 80 && code <= 82 {
			return "rain"
		}
		if code >= 85 && code <= 86 {
			return "snow"
		}
		if code >= 95 {
			return "storm"
		}
		return "cloud"
	}
}
