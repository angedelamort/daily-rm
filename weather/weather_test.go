package weather

import "testing"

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
