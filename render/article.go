package render

import (
	"fmt"
	"image"
	"strings"

	"news-reader/extract"
	"news-reader/i18n"
	"news-reader/model"
)

const (
	articleHeaderH = 96
	articlePagerY  = 1818
	articleBottom  = 1788
)

// FontPx maps the reader font setting to body size.
func FontPx(name string) int {
	switch strings.ToLower(name) {
	case "small":
		return 24
	case "large":
		return 34
	default:
		return 28
	}
}

// TitlePx is the article headline size for a font setting.
func TitlePx(name string) int {
	switch strings.ToLower(name) {
	case "small":
		return 34
	case "large":
		return 46
	default:
		return 40
	}
}

// ArticleBackHit is the tappable Back control on article screens.
func ArticleBackHit() model.HitBox {
	return model.HitBox{ID: "back", X: 36, Y: 16, W: 220, H: 64}
}

// ArticleHits returns tappable regions for an article page.
func ArticleHits() []model.HitBox {
	return []model.HitBox{ArticleBackHit()}
}

func articleHasLead(a model.Article, lead image.Image) bool {
	return lead != nil || a.ImagePath != ""
}

// articleTitleStart is the first headline baseline, below the header rule.
func articleTitleStart(titleSize int) int {
	return articleHeaderH + 16 + titleSize
}

// articleLaterBodyTop is the first body baseline on continuation pages.
func articleLaterBodyTop(fontName string) int {
	return articleHeaderH + 20 + FontPx(fontName)
}

type articleLayout struct {
	hasImage   bool
	titleSize  int
	titleLead  int
	synSize    int
	titleLines []string
	synLines   []string
	imageTop   int
	imageBot   int
	bodyTop    int
}

func layoutArticle(a model.Article, lead image.Image, fontName string) articleLayout {
	titleSize := TitlePx(fontName)
	synSize := 22
	if FontPx(fontName) <= 24 {
		synSize = 20
	}
	lay := articleLayout{
		hasImage:  articleHasLead(a, lead),
		titleSize: titleSize,
		titleLead: titleSize + 8,
		synSize:   synSize,
	}
	lay.titleLines = wrap(a.Title, titleSize, 'b', 1300, 4)
	if syn := extract.CleanSynopsis(a.Synopsis); syn != "" {
		lay.synLines = wrap(syn, synSize, 'i', 1300, 3)
	}
	y := articleTitleStart(titleSize) + len(lay.titleLines)*lay.titleLead
	if len(lay.synLines) > 0 {
		y += 8 + len(lay.synLines)*(synSize+6)
	}
	y += 36 // read time
	if lay.hasImage {
		lay.imageTop = y + 8
		lay.imageBot = lay.imageTop + 400
		lay.bodyTop = lay.imageBot + FontPx(fontName) + 8
	} else {
		lay.bodyTop = y + 12
	}
	if lay.bodyTop > 1500 {
		lay.bodyTop = 1500
	}
	return lay
}

func articlePageLines(fontName string, page int, lay articleLayout) int {
	size := FontPx(fontName)
	leading := size + 12
	top := articleLaterBodyTop(fontName)
	if page <= 0 {
		top = lay.bodyTop
	}
	maxLines := (articleBottom - top) / leading
	if maxLines < 6 {
		maxLines = 6
	}
	return maxLines
}

func articleSource(a model.Article) string {
	text := extract.CleanArticleText(a.ContentText)
	if text == "" {
		text = extract.CleanArticleText(a.Summary)
	}
	if text == "" {
		text = a.Title
	}
	return text
}

func articleLines(a model.Article, fontName string) []string {
	size := FontPx(fontName)
	width := model.EinkWidth - 120
	text := articleSource(a)
	var lines []string
	blank := false
	for _, p := range strings.Split(text, "\n") {
		p = strings.Join(strings.Fields(p), " ")
		if p == "" {
			if len(lines) > 0 && !blank {
				lines = append(lines, "")
				blank = true
			}
			continue
		}
		blank = false
		lines = append(lines, wrap(p, size, 'r', width, 400)...)
	}
	for len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

// ArticlePages splits article text into e-ink pages.
func ArticlePages(a model.Article, fontName string) []string {
	return articlePages(a, nil, fontName)
}

func articlePages(a model.Article, lead image.Image, fontName string) []string {
	lay := layoutArticle(a, lead, fontName)
	lines := articleLines(a, fontName)
	var pages []string
	page := 0
	for len(lines) > 0 {
		for len(lines) > 0 && lines[0] == "" {
			lines = lines[1:]
		}
		if len(lines) == 0 {
			break
		}
		n := articlePageLines(fontName, page, lay)
		if n > len(lines) {
			n = len(lines)
		}
		pages = append(pages, strings.Join(lines[:n], "\n"))
		lines = lines[n:]
		page++
	}
	if len(pages) == 0 {
		pages = []string{""}
	}
	return pages
}

// DrawArticle renders one article page.
func DrawArticle(a model.Article, page, pages int, fontName, body string, lead image.Image, lang string) *image.Gray {
	lang = i18n.Norm(lang)
	img := newCanvas()
	back := ArticleBackHit()
	br := image.Rect(back.X, back.Y, back.X+back.W, back.Y+back.H)
	outline(img, br, 2)
	DrawUIIcon(img, "arrow_left", image.Rect(back.X+10, back.Y+12, back.X+50, back.Y+52))
	drawText(img, back.X+56, back.Y+42, i18n.T(lang, "back"), 22, 'b', ink)
	drawCentered(img, image.Rect(280, 16, 1124, 80), strings.ToUpper(a.Category), 22, 'b', muted)
	hline(img, 36, 1368, 92, 2)

	lay := layoutArticle(a, lead, fontName)
	if page == 0 {
		y := articleTitleStart(lay.titleSize)
		for i, line := range lay.titleLines {
			drawText(img, 48, y+i*lay.titleLead, line, lay.titleSize, 'b', ink)
		}
		y += len(lay.titleLines) * lay.titleLead
		if len(lay.synLines) > 0 {
			y += 8
			for i, line := range lay.synLines {
				drawText(img, 48, y+i*(lay.synSize+6), line, lay.synSize, 'i', muted)
			}
			y += len(lay.synLines) * (lay.synSize + 6)
		}
		DrawUIIcon(img, "clock", image.Rect(48, y+8, 76, y+36))
		drawText(img, 84, y+30, fmt.Sprintf(i18n.T(lang, "min_read"), a.ReadMinutes), 18, 'r', muted)
		if lay.hasImage {
			drawCover(img, lead, image.Rect(48, lay.imageTop, 1356, lay.imageBot))
		}
		drawBody(img, body, fontName, lay.bodyTop)
	} else {
		drawBody(img, body, fontName, articleLaterBodyTop(fontName))
	}
	drawPagerDots(img, page, pages, articlePagerY)
	return img
}

func drawBody(img *image.Gray, body, fontName string, top int) {
	size := FontPx(fontName)
	leading := size + 12
	for i, line := range strings.Split(body, "\n") {
		y := top + i*leading
		if y > articleBottom {
			break
		}
		drawText(img, 60, y, line, size, 'r', ink)
	}
}
