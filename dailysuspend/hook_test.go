package dailysuspend

import "testing"

func TestHookIgnoresMissingConfig(t *testing.T) {
	if err := Hook("pre"); err != nil {
		t.Fatalf("pre hook should skip failures: %v", err)
	}
	if err := Hook("post"); err != nil {
		t.Fatalf("post hook should skip failures: %v", err)
	}
}
