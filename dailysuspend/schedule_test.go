package dailysuspend

import (
	"testing"
	"time"
)

func TestNextSlotToronto(t *testing.T) {
	loc, err := time.LoadLocation("America/Toronto")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 22, 17, 30, 0, 0, loc)
	got, err := NextSlot(now, "America/Toronto", "06:00,12:00,17:00")
	if err != nil {
		t.Fatal(err)
	}
	want := time.Date(2026, 12, 23, 6, 0, 0, 0, loc)
	if !got.Equal(want) {
		t.Fatalf("got %s want %s", got, want)
	}

	now = time.Date(2026, 12, 22, 11, 0, 0, 0, loc)
	got, err = NextSlot(now, "America/Toronto", "06:00,12:00,17:00")
	if err != nil {
		t.Fatal(err)
	}
	want = time.Date(2026, 12, 22, 12, 0, 0, 0, loc)
	if !got.Equal(want) {
		t.Fatalf("got %s want %s", got, want)
	}
}

func TestSlotDue(t *testing.T) {
	loc, err := time.LoadLocation("America/Toronto")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 22, 12, 4, 0, 0, loc)
	if !slotDue(now, "America/Toronto", "06:00,12:00,17:00", 10*time.Minute) {
		t.Fatal("expected 12:00 slot to still be due")
	}
	now = time.Date(2026, 12, 22, 12, 20, 0, 0, loc)
	if slotDue(now, "America/Toronto", "06:00,12:00,17:00", 10*time.Minute) {
		t.Fatal("slot window should have closed")
	}
}
