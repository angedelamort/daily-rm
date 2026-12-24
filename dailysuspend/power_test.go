package dailysuspend

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAutomaticPowerOffRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "xochitl.conf")
	original := "[General]\r\nLightSleepEnabled=false\r\nSleepScreenPath=/dashboard.png\r\n\r\n[Other]\r\nSuspendPowerOffDelay=123\r\n"
	if err := os.WriteFile(path, []byte(original), 0o600); err != nil {
		t.Fatal(err)
	}
	if on, err := automaticPowerOffEnabled(original); err != nil || !on {
		t.Fatalf("missing General setting should use firmware defaults: %v, %v", on, err)
	}
	if err := setAutomaticPowerOff(path, false); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if on, err := automaticPowerOffEnabled(string(b)); err != nil || on {
		t.Fatalf("power-off should be disabled: %v, %v", on, err)
	}
	want := "[General]\r\nSuspendPowerOffDelay=0\r\nLightSleepEnabled=false\r\nSleepScreenPath=/dashboard.png\r\n\r\n[Other]\r\nSuspendPowerOffDelay=123\r\n"
	if string(b) != want {
		t.Fatalf("altered other firmware settings: %q", b)
	}
	if err := setAutomaticPowerOff(path, true); err != nil {
		t.Fatal(err)
	}
	b, err = os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != original {
		t.Fatalf("did not restore the default power-off configuration: %q", b)
	}
}

func TestAutomaticPowerOffExistingSettings(t *testing.T) {
	for _, tc := range []struct {
		text string
		want bool
	}{
		{"[General]\nSuspendPowerOffDelay=43200000\n", true},
		{"[General]\nSuspendPowerOffDelay=0\n", false},
		{"[Other]\nSuspendPowerOffDelay=0\n", true},
	} {
		if on, err := automaticPowerOffEnabled(tc.text); err != nil || on != tc.want {
			t.Fatalf("setting %q: got %v, %v; want %v", tc.text, on, err, tc.want)
		}
	}
	if _, err := automaticPowerOffEnabled("[General]\nSuspendPowerOffDelay=invalid\n"); err == nil {
		t.Fatal("invalid firmware setting should be reported")
	}
}
