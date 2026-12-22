package weather

import "testing"

func TestPickPlacePrefersCanada(t *testing.T) {
	got := pickPlace("Montréal", []Place{
		{Name: "Montréal", Country: "France", Latitude: 43.2, Longitude: 2.1, Population: 1932},
		{Name: "Montréal", Country: "Canada", Latitude: 45.5, Longitude: -73.6, Population: 1762949},
	})
	if got.Country != "Canada" {
		t.Fatalf("%+v", got)
	}
}

func TestCityQueryStripsRegion(t *testing.T) {
	if cityQuery("Montréal/Québec/Canada") != "Montréal" {
		t.Fatal(cityQuery("Montréal/Québec/Canada"))
	}
	if cityQuery("Québec, Canada") != "Québec" {
		t.Fatal(cityQuery("Québec, Canada"))
	}
}

func TestFoldAccents(t *testing.T) {
	if fold("Montréal") != fold("Montreal") {
		t.Fatalf("%q %q", fold("Montréal"), fold("Montreal"))
	}
}
