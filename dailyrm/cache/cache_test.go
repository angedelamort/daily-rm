package cache

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestGetExpiresOldScreens(t *testing.T) {
	dir := t.TempDir()
	s, err := New(dir)
	if err != nil {
		t.Fatal(err)
	}
	s.Put("home", []byte("png"))
	if got := s.Get("home"); string(got) != "png" {
		t.Fatalf("fresh cache miss: %q", got)
	}
	old := time.Now().Add(-time.Hour)
	if err := os.Chtimes(filepath.Join(dir, "home.png"), old, old); err != nil {
		t.Fatal(err)
	}
	if got := s.Get("home"); got != nil {
		t.Fatalf("expired cache still returned %q", got)
	}
}
