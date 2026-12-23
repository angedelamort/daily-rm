package dailysuspend

import (
	"encoding/json"
	"testing"
	"time"

	"news-reader/model"
)

func TestHookIgnoresMissingConfig(t *testing.T) {
	if err := Hook("pre"); err != nil {
		t.Fatalf("pre hook should skip failures: %v", err)
	}
	if err := Hook("post"); err != nil {
		t.Fatalf("post hook should skip failures: %v", err)
	}
}

func TestRefreshReportMatchesServerFields(t *testing.T) {
	payload := reportPayload("06:00", "success", "download", "", "test-hash", time.Now().Add(-time.Second))
	b, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	var report model.DeviceLog
	if err := json.Unmarshal(b, &report); err != nil {
		t.Fatal(err)
	}
	if report.ImageHash != "test-hash" || report.DurationMs < 1000 {
		t.Fatalf("server would receive the wrong refresh details: %+v", report)
	}
}
