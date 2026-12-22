package launcher

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"sync"

	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

const (
	thumbW = 384
	thumbH = 512
)

var (
	coverFontOnce sync.Once
	coverRegular  *opentype.Font
	coverBold     *opentype.Font
)

func shortcutThumb() []byte {
	page := drawCover(coverW, coverH)
	thumb := image.NewRGBA(image.Rect(0, 0, thumbW, thumbH))
	xdraw.ApproxBiLinear.Scale(thumb, thumb.Bounds(), page, page.Bounds(), draw.Src, nil)
	var buf bytes.Buffer
	_ = png.Encode(&buf, thumb)
	return buf.Bytes()
}

func drawCover(w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(img, img.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	ink := color.RGBA{0, 0, 0, 255}
	strokeRect(img, 30, 30, w-60, h-60, 6, ink)
	hline(img, 180, 522, h-501-4, 4, ink)
	for _, line := range coverLines() {
		face := coverFace(int(line.size+0.5), line.bold)
		width := font.MeasureString(face, line.text).Ceil()
		x := (w - width) / 2
		y := h - int(line.y)
		d := font.Drawer{Dst: img, Src: image.NewUniform(ink), Face: face, Dot: fixed.P(x, y)}
		d.DrawString(line.text)
	}
	return img
}

func coverFace(size int, bold bool) font.Face {
	coverFontOnce.Do(func() {
		var err error
		coverRegular, err = opentype.Parse(goregular.TTF)
		if err != nil {
			panic(err)
		}
		coverBold, err = opentype.Parse(gobold.TTF)
		if err != nil {
			panic(err)
		}
	})
	src := coverRegular
	if bold {
		src = coverBold
	}
	face, err := opentype.NewFace(src, &opentype.FaceOptions{Size: float64(size), DPI: 72, Hinting: font.HintingFull})
	if err != nil {
		panic(err)
	}
	return face
}

func strokeRect(img *image.RGBA, x, y, w, h, thick int, c color.Color) {
	fillRect(img, x, y, w, thick, c)
	fillRect(img, x, y+h-thick, w, thick, c)
	fillRect(img, x, y, thick, h, c)
	fillRect(img, x+w-thick, y, thick, h, c)
}

func hline(img *image.RGBA, x0, x1, y, thick int, c color.Color) {
	fillRect(img, x0, y, x1-x0, thick, c)
}

func fillRect(img *image.RGBA, x, y, w, h int, c color.Color) {
	draw.Draw(img, image.Rect(x, y, x+w, y+h), image.NewUniform(c), image.Point{}, draw.Src)
}
