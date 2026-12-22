package dailysuspend

import (
	"strings"
	"testing"
)

func TestSetSleepScreenPathRoundTrip(t *testing.T) {
	original := "[General]\nfoo=1\n\n[Other]\nSleepScreenPath=/old.png\n"
	got := rewriteSleepPath(original, "/home/root/.local/share/daily-reader/suspended.png")
	if !strings.Contains(got, "[General]\nSleepScreenPath=/home/root/.local/share/daily-reader/suspended.png\n") {
		t.Fatalf("missing inserted path:\n%s", got)
	}
	if strings.Contains(got, "/old.png") {
		t.Fatalf("old path remained:\n%s", got)
	}
	cleared := rewriteSleepPath(got, "")
	if strings.Contains(cleared, "SleepScreenPath=") {
		t.Fatalf("path should be removed:\n%s", cleared)
	}
}
