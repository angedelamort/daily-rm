package dailysuspend

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	_ "time/tzdata"
)

// NextSlot returns the next local refresh time after now.
func NextSlot(now time.Time, timezone, slots string) (time.Time, error) {
	loc, err := time.LoadLocation(timezone)
	if err != nil {
		loc = time.UTC
	}
	local := now.In(loc)
	parsed := parseSlots(slots)
	if len(parsed) == 0 {
		return time.Time{}, fmt.Errorf("no suspend slots")
	}
	for day := 0; day < 2; day++ {
		base := time.Date(local.Year(), local.Month(), local.Day()+day, 0, 0, 0, 0, loc)
		for _, slot := range parsed {
			at := base.Add(time.Duration(slot.hour)*time.Hour + time.Duration(slot.min)*time.Minute)
			if at.After(local) {
				return at, nil
			}
		}
	}
	return time.Time{}, fmt.Errorf("could not compute next suspend slot")
}

type slot struct {
	hour int
	min  int
}

func parseSlots(raw string) []slot {
	var out []slot
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		h, m, ok := strings.Cut(part, ":")
		if !ok {
			continue
		}
		hour, errH := strconv.Atoi(h)
		min, errM := strconv.Atoi(m)
		if errH != nil || errM != nil || hour < 0 || hour > 23 || min < 0 || min > 59 {
			continue
		}
		out = append(out, slot{hour: hour, min: min})
	}
	return out
}

func slotDue(now time.Time, timezone, slots string, window time.Duration) bool {
	loc, err := time.LoadLocation(timezone)
	if err != nil {
		loc = time.UTC
	}
	local := now.In(loc)
	for _, slot := range parseSlots(slots) {
		at := time.Date(local.Year(), local.Month(), local.Day(), slot.hour, slot.min, 0, 0, loc)
		delta := local.Sub(at)
		if delta >= 0 && delta <= window {
			return true
		}
	}
	return false
}
