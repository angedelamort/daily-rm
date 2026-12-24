package model

import "testing"

func TestPublisher(t *testing.T) {
	for _, tc := range []struct{ title, link, want string }{
		{"Radio-Canada | \u00c0 la une", "https://ici.radio-canada.ca/nouvelle/123", "Radio-Canada"},
		{"World news | The Guardian", "https://www.theguardian.com/world/story", "The Guardian"},
		{"BBC News", "https://www.bbc.com/news", "BBC News"},
		{"La Presse / Affaires", "https://www.lapresse.ca/affaires", "La Presse"},
		{"Science - Le Devoir", "https://www.ledevoir.com/science", "Le Devoir"},
		{"Radio-Canada", "", "Radio-Canada"},
	} {
		a := Article{FeedTitle: tc.title, URL: tc.link}
		if got := a.Publisher(); got != tc.want {
			t.Errorf("%q: got %q, want %q", tc.title, got, tc.want)
		}
	}
}
