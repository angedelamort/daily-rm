package i18n

import (
	"testing"
	"time"
)

func TestNormAndDates(t *testing.T) {
	if Norm("") != FR {
		t.Fatalf("default %s", Norm(""))
	}
	if Norm("en-CA") != EN {
		t.Fatal(Norm("en-CA"))
	}
	if Norm("fr-CA") != FR {
		t.Fatal(Norm("fr-CA"))
	}
	tm := time.Date(2026, 12, 22, 8, 0, 0, 0, time.UTC)
	if WeekdayLong(tm, FR) != "mardi" {
		t.Fatal(WeekdayLong(tm, FR))
	}
	if FormatLongDate(tm, FR) != "22 décembre 2026" {
		t.Fatal(FormatLongDate(tm, FR))
	}
	if FormatHomeDate(tm, EN) != "Tue, Dec 22, 2026" {
		t.Fatal(FormatHomeDate(tm, EN))
	}
	clock := time.Date(2026, 12, 22, 15, 2, 0, 0, time.UTC)
	if FormatHomeClock(clock, FR) != "15h02" {
		t.Fatal(FormatHomeClock(clock, FR))
	}
	if Category(FR, "technology") != "Technologie" {
		t.Fatal(Category(FR, "technology"))
	}
	if Compass(FR, "NW") != "NO" {
		t.Fatal(Compass(FR, "NW"))
	}
}
