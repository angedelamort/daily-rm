// Package extract fetches article pages and keeps a readable body + lead image.
package extract

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"github.com/go-shiori/go-readability"

	"news-reader/model"
	"news-reader/store"
)

// Service extracts articles into the data directory.
type Service struct {
	store    *store.Store
	imageDir string
	client   *http.Client
}

// New creates an extractor.
func New(st *store.Store, dataPath string) *Service {
	dir := filepath.Join(dataPath, "images")
	_ = os.MkdirAll(dir, 0o755)
	return &Service{
		store:    st,
		imageDir: dir,
		client:   &http.Client{Timeout: 25 * time.Second},
	}
}

// RunPending extracts up to limit articles.
func (s *Service) RunPending(ctx context.Context, limit int) {
	arts, err := s.store.PendingExtracts(limit)
	if err != nil {
		return
	}
	for _, a := range arts {
		if ctx.Err() != nil {
			return
		}
		_ = s.Extract(ctx, a)
	}
}

// Extract fetches and stores one article. Failures keep title + summary.
func (s *Service) Extract(ctx context.Context, a model.Article) error {
	if a.URL == "" {
		text := CleanArticleText(a.Summary)
		_ = s.store.SaveExtract(a.ID, "", text, firstSentences(text, 3), "", "", "rss", wordCount(text))
		return nil
	}
	parsed, err := url.Parse(a.URL)
	if err != nil {
		text := CleanArticleText(a.Summary)
		_ = s.store.SaveExtract(a.ID, "", text, firstSentences(text, 3), "", "", "failed", wordCount(text))
		return err
	}
	article, err := readability.FromURL(a.URL, 25*time.Second)
	if err != nil {
		text := CleanArticleText(a.Summary)
		_ = s.store.SaveExtract(a.ID, "", text, firstSentences(text, 3), "", "", "failed", wordCount(text))
		return err
	}
	html := article.Content
	text := CleanArticleText(article.TextContent)
	if text == "" {
		text = CleanArticleText(a.Summary)
	}
	synopsis := firstSentences(text, 3)
	if synopsis == "" {
		synopsis = CleanSynopsis(a.Synopsis)
	}
	imgURL := article.Image
	imgPath := ""
	if imgURL != "" {
		if resolved, err := parsed.Parse(imgURL); err == nil {
			imgURL = resolved.String()
		}
		if path, err := s.downloadImage(ctx, a.ID, imgURL); err == nil {
			imgPath = path
		}
	}
	status := "ok"
	if len(text) < 80 {
		status = "short"
	}
	return s.store.SaveExtract(a.ID, html, text, synopsis, imgPath, imgURL, status, wordCount(text))
}

func (s *Service) downloadImage(ctx context.Context, id int64, raw string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "DailyReader/0.1")
	resp, err := s.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("image HTTP %d", resp.StatusCode)
	}
	ext := ".jpg"
	ct := resp.Header.Get("Content-Type")
	switch {
	case strings.Contains(ct, "png"):
		ext = ".png"
	case strings.Contains(ct, "webp"):
		ext = ".webp"
	case strings.Contains(ct, "gif"):
		ext = ".gif"
	}
	path := filepath.Join(s.imageDir, fmt.Sprintf("%d%s", id, ext))
	f, err := os.Create(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	_, err = io.Copy(f, io.LimitReader(resp.Body, 8<<20))
	return path, err
}

func spaceAfterStops(s string) string {
	var b strings.Builder
	runes := []rune(s)
	for i, r := range runes {
		b.WriteRune(r)
		if (r == '.' || r == '!' || r == '?') && i+1 < len(runes) {
			n := runes[i+1]
			if n != ' ' && n != '"' && n != '\'' && n != '”' {
				b.WriteByte(' ')
			}
		}
	}
	return b.String()
}

func wordCount(s string) int {
	return len(strings.Fields(s))
}

func firstSentences(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	s = spaceAfterStops(s)
	if s == "" {
		return ""
	}
	count := 0
	for i, r := range s {
		if r == '.' || r == '!' || r == '?' {
			count++
			if count >= n {
				return strings.TrimSpace(s[:i+1])
			}
		}
	}
	r := []rune(s)
	if len(r) > 280 {
		cut := 280
		for cut > 40 && !unicode.IsSpace(r[cut]) {
			cut--
		}
		return strings.TrimSpace(string(r[:cut])) + "…"
	}
	return s
}
