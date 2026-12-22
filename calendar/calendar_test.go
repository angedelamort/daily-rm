package calendar

import (
	"strings"
	"testing"
	"time"
)

func TestParseICSToday(t *testing.T) {
	loc := time.FixedZone("EST", -5*3600)
	now := time.Now().In(loc)
	day := now.Format("20060102")
	ics := "BEGIN:VCALENDAR\nBEGIN:VEVENT\nDTSTART:" + day + "T100000\nDTEND:" + day + "T110000\nSUMMARY:Team sync\nEND:VEVENT\nEND:VCALENDAR\n"
	events, err := parseICS(strings.NewReader(ics), loc)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 || events[0].Title != "Team sync" {
		t.Fatalf("%+v", events)
	}
}
