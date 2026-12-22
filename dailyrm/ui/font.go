package ui

import (
	"image"
	"image/color"
	"sync"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

var (
	uiFontOnce sync.Once
	uiRegular  *opentype.Font
	uiBold     *opentype.Font
	uiFaces    = map[uiFaceKey]font.Face{}
	uiFaceMu   sync.Mutex
)

type uiFaceKey struct {
	size int
	bold bool
}

func uiLoadFonts() {
	uiFontOnce.Do(func() {
		var err error
		uiRegular, err = opentype.Parse(goregular.TTF)
		if err != nil {
			panic(err)
		}
		uiBold, err = opentype.Parse(gobold.TTF)
		if err != nil {
			panic(err)
		}
	})
}

func uiFace(size int, bold bool) font.Face {
	uiLoadFonts()
	uiFaceMu.Lock()
	defer uiFaceMu.Unlock()
	k := uiFaceKey{size, bold}
	if f, ok := uiFaces[k]; ok {
		return f
	}
	src := uiRegular
	if bold {
		src = uiBold
	}
	f, err := opentype.NewFace(src, &opentype.FaceOptions{Size: float64(size), DPI: 72, Hinting: font.HintingFull})
	if err != nil {
		panic(err)
	}
	uiFaces[k] = f
	return f
}

func drawUIText(img *image.Gray, x, y int, s string, size int, bold bool) {
	drawUITextColor(img, x, y, s, size, bold, color.Gray{Y: 0})
}

func drawUITextColor(img *image.Gray, x, y int, s string, size int, bold bool, col color.Gray) {
	d := font.Drawer{Dst: img, Src: image.NewUniform(col), Face: uiFace(size, bold)}
	d.Dot = fixed.P(x, y)
	d.DrawString(s)
}

func uiTextWidth(s string, size int, bold bool) int {
	return font.MeasureString(uiFace(size, bold), s).Ceil()
}

func drawUICentered(img *image.Gray, r image.Rectangle, s string, size int, bold bool, col color.Gray) {
	x := r.Min.X + (r.Dx()-uiTextWidth(s, size, bold))/2
	y := r.Min.Y + (r.Dy()+size)/2 - 4
	drawUITextColor(img, x, y, s, size, bold, col)
}
