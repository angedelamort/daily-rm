package launcher

import (
	"bytes"
	"image/png"
	"strings"
	"testing"
)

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
	body := string(pdf)
	if !strings.Contains(body, "/MediaBox [0 0 702 936]") {
		t.Fatal("shortcut cover should use the same page size as Yomi")
	}
	if !strings.Contains(body, "/F2 104 Tf") || !strings.Contains(body, "(DAILY) Tj") {
		t.Fatal("shortcut cover should use large title type")
	}
}

func TestShortcutThumbIsLibrarySized(t *testing.T) {
	img, err := png.Decode(bytes.NewReader(shortcutThumb()))
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Dx() != thumbW || img.Bounds().Dy() != thumbH {
		t.Fatalf("thumbnail size %v", img.Bounds())
	}
	dark := 0
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, _ := img.At(x, y).RGBA()
			if r+g+bl < 0x8000*3 {
				dark++
			}
		}
	}
	if dark < 800 {
		t.Fatalf("cover thumbnail looks empty: %d dark pixels", dark)
	}
}
