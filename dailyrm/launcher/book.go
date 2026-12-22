package launcher

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const (
	bookID   = "da11eade-0001-4ead-8ead-da11eade0001"
	pageID   = "da11eade-0002-4ead-8ead-da11eade0002"
	bookName = "Daily Reader"
)

// EnsureBook creates or repairs the fake Daily Reader document in My Files.
func EnsureBook() error {
	if err := os.MkdirAll(documentDir, 0o755); err != nil {
		return err
	}
	id := existingBookID()
	if id == "" {
		id = bookID
	}
	if err := writeBook(id); err != nil {
		return err
	}
	meta := filepath.Join(documentDir, id+".metadata")
	if err := os.MkdirAll(filepath.Dir(notebookConfig), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(notebookConfig, []byte(meta+"\n"), 0o644); err != nil {
		return err
	}
	restartXochitlIfRunning()
	return nil
}

func existingBookID() string {
	matches, _ := filepath.Glob(filepath.Join(documentDir, "*.metadata"))
	for _, path := range matches {
		var meta struct {
			VisibleName string `json:"visibleName"`
			Deleted     bool   `json:"deleted"`
		}
		b, err := os.ReadFile(path)
		if err != nil || json.Unmarshal(b, &meta) != nil {
			continue
		}
		if !meta.Deleted && meta.VisibleName == bookName {
			return strings.TrimSuffix(filepath.Base(path), ".metadata")
		}
	}
	return ""
}

func writeBook(id string) error {
	now := fmt.Sprintf("%d", time.Now().UnixMilli())
	pdf := shortcutPDF()
	metadata := map[string]any{
		"createdTime":      now,
		"deleted":          false,
		"lastModified":     now,
		"lastOpened":       "0",
		"lastOpenedPage":   0,
		"metadatamodified": false,
		"modified":         false,
		"new":              false,
		"parent":           "",
		"pinned":           true,
		"source":           "",
		"synced":           false,
		"type":             "DocumentType",
		"version":          1,
		"visibleName":      bookName,
	}
	content := map[string]any{
		"coverPageNumber":       -1,
		"extraMetadata":         map[string]any{},
		"fileType":              "pdf",
		"formatVersion":         1,
		"lastOpenedPage":        0,
		"orientation":           "portrait",
		"originalPageCount":     1,
		"pageCount":             1,
		"pages":                 []string{pageID},
		"redirectionPageMap":    []int{0},
		"sizeInBytes":           fmt.Sprintf("%d", len(pdf)),
		"tags":                  []any{},
		"textAlignment":         "justify",
		"textScale":             1,
		"zoomMode":              "bestFit",
		"customZoomCenterX":     0,
		"customZoomCenterY":     936,
		"customZoomOrientation": "portrait",
		"customZoomPageHeight":  1872,
		"customZoomPageWidth":   1404,
		"customZoomScale":       1,
		"documentMetadata":      map[string]any{},
		"pageTags":              []any{},
		"margins":               100,
		"lineHeight":            -1,
		"fontName":              "",
		"transform":             map[string]int{"m11": 1, "m12": 0, "m13": 0, "m21": 0, "m22": 1, "m23": 0, "m31": 0, "m32": 0, "m33": 1},
	}
	if err := writeJSON(filepath.Join(documentDir, id+".metadata"), metadata); err != nil {
		return err
	}
	if err := writeJSON(filepath.Join(documentDir, id+".content"), content); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(documentDir, id+".pdf"), pdf, 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(documentDir, id+".pagedata"), []byte("Blank\n"), 0o644); err != nil {
		return err
	}
	if err := writeJSON(filepath.Join(documentDir, id+".local"), map[string]int{"contentFormatVersion": 1}); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(documentDir, id), 0o755); err != nil {
		return err
	}
	thumbDir := filepath.Join(documentDir, id+".thumbnails")
	if err := os.MkdirAll(thumbDir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(thumbDir, pageID+".png"), shortcutThumb(), 0o644)
}

func writeJSON(path string, v any) error {
	b, err := json.MarshalIndent(v, "", "    ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o644)
}

func restartXochitlIfRunning() {
	if err := exec.Command("systemctl", "is-active", "--quiet", "xochitl.service").Run(); err != nil {
		return
	}
	_ = exec.Command("systemctl", "restart", "xochitl.service").Run()
}
