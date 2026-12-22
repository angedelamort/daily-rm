package render

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	_ "image/gif"
	"image/jpeg"
	"image/png"
	"os"
	"strings"
	"sync"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goitalic"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"

	"news-reader/model"
)

var (
	black = color.Gray{Y: 0}
	ink   = color.Gray{Y: 20}
	muted = color.Gray{Y: 70}
	soft  = color.Gray{Y: 45}
	line  = color.Gray{Y: 40}
	paper = color.Gray{Y: 255}
	wash  = color.Gray{Y: 242}
	white = color.Gray{Y: 255}

	fontOnce sync.Once
	regular  *opentype.Font
	bold     *opentype.Font
	italic   *opentype.Font
	faces    = map[faceKey]font.Face{}
	faceMu   sync.Mutex
)

type faceKey struct {
	size int
	kind byte // r b i
}

func loadFonts() {
	fontOnce.Do(func() {
		var err error
		regular, err = opentype.Parse(goregular.TTF)
		if err != nil {
			panic(err)
		}
		bold, err = opentype.Parse(gobold.TTF)
		if err != nil {
			panic(err)
		}
		italic, err = opentype.Parse(goitalic.TTF)
		if err != nil {
			panic(err)
		}
	})
}

func face(size int, kind byte) font.Face {
	loadFonts()
	faceMu.Lock()
	defer faceMu.Unlock()
	k := faceKey{size, kind}
	if f, ok := faces[k]; ok {
		return f
	}
	src := regular
	switch kind {
	case 'b':
		src = bold
	case 'i':
		src = italic
	}
	f, err := opentype.NewFace(src, &opentype.FaceOptions{Size: float64(size), DPI: 72, Hinting: font.HintingFull})
	if err != nil {
		panic(err)
	}
	faces[k] = f
	return f
}

func newCanvas() *image.Gray {
	img := image.NewGray(image.Rect(0, 0, model.EinkWidth, model.EinkHeight))
	draw.Draw(img, img.Bounds(), image.NewUniform(paper), image.Point{}, draw.Src)
	return img
}

func fill(img *image.Gray, r image.Rectangle, c color.Color) {
	draw.Draw(img, r, image.NewUniform(c), image.Point{}, draw.Src)
}

func hline(img *image.Gray, x0, x1, y, thick int) {
	fill(img, image.Rect(x0, y, x1, y+thick), line)
}

func vline(img *image.Gray, x, y0, y1, thick int) {
	fill(img, image.Rect(x, y0, x+thick, y1), line)
}

func degC(v float64) string {
	n := int(v + 0.5)
	if v < 0 {
		n = int(v - 0.5)
	}
	if n == 0 {
		return "0°C"
	}
	return fmt.Sprintf("%d°C", n)
}

func textWidth(f font.Face, s string) int {
	return font.MeasureString(f, s).Ceil()
}

func drawText(img *image.Gray, x, y int, s string, size int, kind byte, col color.Color) {
	d := font.Drawer{Dst: img, Src: image.NewUniform(col), Face: face(size, kind)}
	d.Dot = fixed.P(x, y)
	d.DrawString(s)
}

func drawCentered(img *image.Gray, r image.Rectangle, s string, size int, kind byte, col color.Color) {
	f := face(size, kind)
	x := r.Min.X + (r.Dx()-textWidth(f, s))/2
	y := r.Min.Y + (r.Dy()+size)/2 - 4
	drawText(img, x, y, s, size, kind, col)
}

func wrap(s string, size int, kind byte, width, maxLines int) []string {
	f := face(size, kind)
	s = strings.Join(strings.Fields(s), " ")
	var lines []string
	for s != "" && len(lines) < maxLines {
		if textWidth(f, s) <= width {
			lines = append(lines, s)
			break
		}
		runes := []rune(s)
		end := 0
		for end < len(runes) && textWidth(f, string(runes[:end+1])) <= width {
			end++
		}
		if len(lines) == maxLines-1 {
			for end > 0 && textWidth(f, string(runes[:end])+"…") > width {
				end--
			}
			lines = append(lines, strings.TrimSpace(string(runes[:end]))+"…")
			break
		}
		if end < 1 {
			end = 1
		}
		cut := end
		for i := end - 1; i > 0; i-- {
			if runes[i] == ' ' {
				cut = i
				break
			}
		}
		lines = append(lines, string(runes[:cut]))
		s = strings.TrimSpace(string(runes[cut:]))
	}
	return lines
}

func drawWrapped(img *image.Gray, x, y, width, maxLines, size, leading int, kind byte, col color.Color, s string) int {
	lines := wrap(s, size, kind, width, maxLines)
	for i, line := range lines {
		drawText(img, x, y+i*leading, line, size, kind, col)
	}
	return len(lines)
}

func loadImage(path string) image.Image {
	if path == "" {
		return nil
	}
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	img, err := jpeg.Decode(f)
	if err == nil {
		return img
	}
	_, _ = f.Seek(0, 0)
	img, err = png.Decode(f)
	if err == nil {
		return img
	}
	_, _ = f.Seek(0, 0)
	img, _, err = image.Decode(f)
	if err != nil {
		return nil
	}
	return img
}

func drawCover(dst *image.Gray, src image.Image, r image.Rectangle) {
	if src == nil {
		fill(dst, r, wash)
		return
	}
	sb := src.Bounds()
	sw, sh := sb.Dx(), sb.Dy()
	if sw == 0 || sh == 0 {
		fill(dst, r, wash)
		return
	}
	scaleX := float64(r.Dx()) / float64(sw)
	scaleY := float64(r.Dy()) / float64(sh)
	scale := scaleX
	if scaleY > scaleX {
		scale = scaleY
	}
	nw := int(float64(sw) * scale)
	nh := int(float64(sh) * scale)
	offX := r.Min.X - (nw-r.Dx())/2
	offY := r.Min.Y - (nh-r.Dy())/2
	for y := r.Min.Y; y < r.Max.Y; y++ {
		sy := sb.Min.Y + int(float64(y-offY)/scale)
		if sy < sb.Min.Y {
			sy = sb.Min.Y
		}
		if sy >= sb.Max.Y {
			sy = sb.Max.Y - 1
		}
		for x := r.Min.X; x < r.Max.X; x++ {
			sx := sb.Min.X + int(float64(x-offX)/scale)
			if sx < sb.Min.X {
				sx = sb.Min.X
			}
			if sx >= sb.Max.X {
				sx = sb.Max.X - 1
			}
			rr, gg, bb, _ := src.At(sx, sy).RGBA()
			gray := uint8((299*rr + 587*gg + 114*bb) / 1000 >> 8)
			// slight contrast
			if gray < 40 {
				gray = 0
			} else if gray > 230 {
				gray = 255
			}
			dst.SetGray(x, y, color.Gray{Y: gray})
		}
	}
}

func outline(img *image.Gray, r image.Rectangle, thick int) {
	fill(img, image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+thick), ink)
	fill(img, image.Rect(r.Min.X, r.Max.Y-thick, r.Max.X, r.Max.Y), ink)
	fill(img, image.Rect(r.Min.X, r.Min.Y, r.Min.X+thick, r.Max.Y), ink)
	fill(img, image.Rect(r.Max.X-thick, r.Min.Y, r.Max.X, r.Max.Y), ink)
}
