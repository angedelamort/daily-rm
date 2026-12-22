package weather

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

// Place is one Open-Meteo geocoding hit.
type Place struct {
	Name       string  `json:"name"`
	Latitude   float64 `json:"latitude"`
	Longitude  float64 `json:"longitude"`
	Country    string  `json:"country"`
	Admin1     string  `json:"admin1"`
	Timezone   string  `json:"timezone"`
	Population int     `json:"population"`
}

type geoResp struct {
	Results []Place `json:"results"`
}

// Geocode resolves a city name with Open-Meteo. Prefers a Canadian match when
// several places share the same name (Montréal vs smaller namesakes).
func Geocode(name, lang string) (Place, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Place{}, fmt.Errorf("city required")
	}
	name = cityQuery(name)
	if lang == "" {
		lang = "en"
	}
	q := url.Values{}
	q.Set("name", name)
	q.Set("count", "8")
	q.Set("language", lang)
	q.Set("format", "json")
	client := &http.Client{Timeout: 12 * time.Second}
	resp, err := client.Get("https://geocoding-api.open-meteo.com/v1/search?" + q.Encode())
	if err != nil {
		return Place{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Place{}, fmt.Errorf("geocoding HTTP %d", resp.StatusCode)
	}
	var raw geoResp
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return Place{}, err
	}
	if len(raw.Results) == 0 {
		return Place{}, fmt.Errorf("no coordinates found for %q", name)
	}
	return pickPlace(name, raw.Results), nil
}

func pickPlace(query string, results []Place) Place {
	want := fold(query)
	var canada, named *Place
	for i := range results {
		p := &results[i]
		if fold(p.Name) == want || strings.Contains(fold(p.Name), want) {
			if named == nil {
				named = p
			}
			if strings.EqualFold(p.Country, "Canada") || strings.EqualFold(p.Country, "CA") {
				canada = p
				break
			}
		}
	}
	if canada != nil {
		return *canada
	}
	if named != nil {
		return *named
	}
	return results[0]
}

func cityQuery(name string) string {
	for _, sep := range []string{",", "/", "|"} {
		if i := strings.Index(name, sep); i > 0 {
			name = strings.TrimSpace(name[:i])
		}
	}
	return name
}

func fold(s string) string {
	t := transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)
	out, _, err := transform.String(t, strings.ToLower(strings.TrimSpace(s)))
	if err != nil {
		return strings.ToLower(s)
	}
	return out
}
