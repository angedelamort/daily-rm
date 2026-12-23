package render

import (
	"embed"
	"image"
	"image/color"
	"image/png"
	"io/fs"
	"sync"

	"golang.org/x/image/draw"
)

//go:embed assets/ui/*.png assets/weather/*.png assets/teams/*.png assets/banner-mountains.png
var assetFS embed.FS

var (
	assetCache = map[string]image.Image{}
	assetMu    sync.Mutex
)

// Assets is the embedded illustration tree, rooted at the assets folder.
func Assets() fs.FS {
	sub, err := fs.Sub(assetFS, "assets")
	if err != nil {
		return assetFS
	}
	return sub
}

func loadAsset(path string) image.Image {
	assetMu.Lock()
	defer assetMu.Unlock()
	if img, ok := assetCache[path]; ok {
		return img
	}
	f, err := assetFS.Open(path)
	if err != nil {
		assetCache[path] = nil
		return nil
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		assetCache[path] = nil
		return nil
	}
	assetCache[path] = img
	return img
}

func uiAsset(name string) image.Image {
	return loadAsset("assets/ui/" + name + ".png")
}

func weatherAsset(name string) image.Image {
	if name == "" {
		name = "cloud"
	}
	if img := loadAsset("assets/weather/" + name + ".png"); img != nil {
		return img
	}
	switch name {
	case "partly":
		return loadAsset("assets/weather/partly.png")
	case "cloud":
		return loadAsset("assets/weather/cloud.png")
	default:
		return loadAsset("assets/weather/cloud.png")
	}
}

// DrawAsset stamps a PNG illustration into r, preserving aspect ratio.
func DrawAsset(dst *image.Gray, src image.Image, r image.Rectangle) bool {
	if dst == nil || src == nil || r.Dx() <= 0 || r.Dy() <= 0 {
		return false
	}
	sb := src.Bounds()
	if sb.Dx() == 0 || sb.Dy() == 0 {
		return false
	}
	scale := float64(r.Dx()) / float64(sb.Dx())
	if sy := float64(r.Dy()) / float64(sb.Dy()); sy < scale {
		scale = sy
	}
	nw := int(float64(sb.Dx())*scale + 0.5)
	nh := int(float64(sb.Dy())*scale + 0.5)
	if nw < 1 {
		nw = 1
	}
	if nh < 1 {
		nh = 1
	}
	fitted := image.Rect(0, 0, nw, nh)
	tmp := image.NewRGBA(fitted)
	draw.ApproxBiLinear.Scale(tmp, fitted, src, sb, draw.Src, nil)
	ox := r.Min.X + (r.Dx()-nw)/2
	oy := r.Min.Y + (r.Dy()-nh)/2
	for y := 0; y < nh; y++ {
		for x := 0; x < nw; x++ {
			pr, pg, pb, pa := tmp.At(x, y).RGBA()
			if pa == 0 {
				continue
			}
			lum := (299*pr + 587*pg + 114*pb) / 1000
			inkAmt := ((0xffff - lum) * pa) / 0xffff
			if inkAmt == 0 {
				continue
			}
			px, py := ox+x, oy+y
			if !image.Pt(px, py).In(dst.Bounds()) {
				continue
			}
			cur := dst.GrayAt(px, py).Y
			blend := uint8((uint32(cur)*(0xffff-inkAmt) + 0*inkAmt) / 0xffff)
			dst.SetGray(px, py, color.Gray{Y: blend})
		}
	}
	return true
}

// DrawUIIcon paints a named interface pictogram.
func DrawUIIcon(img *image.Gray, name string, r image.Rectangle) bool {
	return DrawAsset(img, uiAsset(name), r)
}

func drawCategoryIcon(img *image.Gray, icon, slug string, r image.Rectangle) {
	if icon == "" {
		icon = slug
	}
	if !DrawUIIcon(img, icon, r) {
		DrawUIIcon(img, "rss", r)
	}
}

func drawWeatherAsset(img *image.Gray, x, y, size int, name string) bool {
	return DrawAsset(img, weatherAsset(name), image.Rect(x, y, x+size, y+size))
}

func drawBanner(img *image.Gray, r image.Rectangle) bool {
	return DrawAsset(img, loadAsset("assets/banner-mountains.png"), r)
}

func batteryIcon(pct int) string {
	switch {
	case pct < 0:
		return "battery_empty"
	case pct <= 8:
		return "battery_empty"
	case pct <= 30:
		return "battery_low"
	case pct <= 60:
		return "battery_half"
	case pct <= 85:
		return "battery_high"
	default:
		return "battery_full"
	}
}
