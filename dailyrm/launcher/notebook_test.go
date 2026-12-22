package launcher

import "testing"

func TestNotebookReopensImmediatelyAfterClosing(t *testing.T) {
	n := Notebook{id: "daily-document"}
	closed := "LastOpen=\n"
	opened := "LastOpen=daily-document\n"
	if n.observe(opened) || n.observe(closed) || !n.observe(opened) || n.observe(opened) {
		t.Fatal("launcher should trigger once per document opening")
	}
	if n.observe(closed) || !n.observe(opened) {
		t.Fatal("closing and reopening the launcher document should trigger immediately")
	}
}

func TestReturnHomeOnlyClearsDailyDocument(t *testing.T) {
	settings := "[General]\r\nLastOpen=daily-document\r\nOtherSetting=preserved\r\n"
	got, changed := closeDocument(settings, "daily-document")
	if !changed || got != "[General]\r\nLastOpen=\r\nOtherSetting=preserved\r\n" {
		t.Fatalf("unexpected state after closing Daily Reader: %q", got)
	}
	if got, changed := closeDocument(settings, "other-document"); changed || got != settings {
		t.Fatal("another document must remain open")
	}
}

func TestShortcutPDFLooksValid(t *testing.T) {
	pdf := shortcutPDF()
	if len(pdf) < 100 || string(pdf[:8]) != "%PDF-1.4" {
		t.Fatalf("invalid pdf header: %q", pdf[:min(20, len(pdf))])
	}
}
