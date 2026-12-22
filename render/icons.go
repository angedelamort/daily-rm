package render

import (
	"image"
	"image/color"
	"math"
)

func set(img *image.Gray, x, y int, c color.Gray) {
	if image.Pt(x, y).In(img.Bounds()) {
		img.SetGray(x, y, c)
	}
}

func circle(img *image.Gray, cx, cy, r int, c color.Gray, fillCirc bool) {
	for y := -r; y <= r; y++ {
		for x := -r; x <= r; x++ {
			d := x*x + y*y
			if fillCirc {
				if d <= r*r {
					set(img, cx+x, cy+y, c)
				}
			} else if d <= r*r && d >= (r-2)*(r-2) {
				set(img, cx+x, cy+y, c)
			}
		}
	}
}

func lineBres(img *image.Gray, x0, y0, x1, y1 int, c color.Gray) {
	dx := abs(x1 - x0)
	dy := -abs(y1 - y0)
	sx, sy := 1, 1
	if x0 > x1 {
		sx = -1
	}
	if y0 > y1 {
		sy = -1
	}
	err := dx + dy
	for {
		set(img, x0, y0, c)
		set(img, x0+1, y0, c)
		set(img, x0, y0+1, c)
		if x0 == x1 && y0 == y1 {
			break
		}
		e2 := 2 * err
		if e2 >= dy {
			err += dy
			x0 += sx
		}
		if e2 <= dx {
			err += dx
			y0 += sy
		}
	}
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// DrawWeatherIcon paints a weather glyph. Generated PNGs are used when present.
func DrawWeatherIcon(img *image.Gray, x, y, size int, name string) {
	if drawWeatherAsset(img, x, y, size, name) {
		return
	}
	c := color.Gray{Y: 0}
	cx, cy := x+size/2, y+size/2
	switch name {
	case "sun":
		circle(img, cx, cy, size/5, c, false)
		for i := 0; i < 8; i++ {
			a := float64(i) * math.Pi / 4
			x0 := cx + int(math.Cos(a)*float64(size/5+4))
			y0 := cy + int(math.Sin(a)*float64(size/5+4))
			x1 := cx + int(math.Cos(a)*float64(size/2-2))
			y1 := cy + int(math.Sin(a)*float64(size/2-2))
			lineBres(img, x0, y0, x1, y1, c)
		}
	case "partly":
		circle(img, cx-size/8, cy-size/8, size/6, c, false)
		cloud(img, cx+size/12, cy+size/10, size*2/3, c)
	case "rain":
		cloud(img, cx, cy-size/10, size*3/4, c)
		for i := -1; i <= 1; i++ {
			lineBres(img, cx+i*size/6, cy+size/5, cx+i*size/6-3, cy+size/2-2, c)
		}
	case "snow":
		cloud(img, cx, cy-size/10, size*3/4, c)
		for i := -1; i <= 1; i++ {
			circle(img, cx+i*size/6, cy+size/3, 2, c, true)
		}
	case "storm":
		cloud(img, cx, cy-size/10, size*3/4, c)
		lineBres(img, cx+2, cy+size/8, cx-6, cy+size/3, c)
		lineBres(img, cx-6, cy+size/3, cx+4, cy+size/3, c)
		lineBres(img, cx+4, cy+size/3, cx-4, cy+size/2, c)
	default:
		cloud(img, cx, cy, size*3/4, c)
	}
}

func cloud(img *image.Gray, cx, cy, size int, c color.Gray) {
	r := size / 4
	circle(img, cx-r, cy, r, c, false)
	circle(img, cx+r/2, cy-r/3, r+2, c, false)
	circle(img, cx+r, cy+2, r-1, c, false)
	lineBres(img, cx-r-r/2, cy+r/2, cx+r+r/2, cy+r/2, c)
}

func drawMountains(img *image.Gray, r image.Rectangle) {
	if drawBanner(img, r) {
		return
	}
	c := color.Gray{Y: 30}
	base := r.Max.Y - 8
	// layered ridgelines
	peaks := [][]image.Point{
		{{r.Min.X, base}, {r.Min.X + 80, base - 70}, {r.Min.X + 150, base - 30}, {r.Min.X + 240, base - 120}, {r.Min.X + 340, base - 40}, {r.Min.X + 430, base - 150}, {r.Min.X + 540, base - 50}, {r.Max.X, base - 20}},
		{{r.Min.X, base}, {r.Min.X + 60, base - 30}, {r.Min.X + 180, base - 90}, {r.Min.X + 300, base - 25}, {r.Min.X + 420, base - 80}, {r.Max.X, base}},
	}
	for _, pts := range peaks {
		for i := 0; i < len(pts)-1; i++ {
			lineBres(img, pts[i].X, pts[i].Y, pts[i+1].X, pts[i+1].Y, c)
		}
	}
	// pines on the right
	for i, x := range []int{r.Max.X - 90, r.Max.X - 55, r.Max.X - 25} {
		h := 70 + i*8
		pine(img, x, base, h, c)
	}
}

func pine(img *image.Gray, x, base, h int, c color.Gray) {
	lineBres(img, x, base, x, base-h/3, c)
	for i := 0; i < 3; i++ {
		top := base - h + i*(h/4)
		w := 10 + i*8
		mid := top + h/5
		lineBres(img, x, top, x-w, mid, c)
		lineBres(img, x, top, x+w, mid, c)
		lineBres(img, x-w, mid, x+w, mid, c)
	}
}

func drawBattery(img *image.Gray, x, y, pct int) {
	if DrawUIIcon(img, batteryIcon(pct), image.Rect(x, y-8, x+48, y+28)) {
		return
	}
	outline(img, image.Rect(x, y, x+42, y+20), 2)
	fill(img, image.Rect(x+42, y+6, x+46, y+14), ink)
	if pct < 0 {
		pct = 0
	}
	if pct > 100 {
		pct = 100
	}
	w := 36 * pct / 100
	if w > 0 {
		fill(img, image.Rect(x+3, y+3, x+3+w, y+17), ink)
	}
}

func drawWifi(img *image.Gray, x, y int, up bool) {
	name := "wifi"
	if !up {
		name = "wifi_off"
	}
	if DrawUIIcon(img, name, image.Rect(x-22, y-4, x+22, y+40)) {
		return
	}
	c := color.Gray{Y: 0}
	if !up {
		c = color.Gray{Y: 140}
	}
	circle(img, x, y+18, 3, c, true)
	for i, r := range []int{10, 18, 26} {
		_ = i
		for a := -50; a <= 50; a++ {
			rad := float64(a-90) * math.Pi / 180
			px := x + int(math.Cos(rad)*float64(r))
			py := y + 18 + int(math.Sin(rad)*float64(r))
			set(img, px, py, c)
			set(img, px, py+1, c)
		}
	}
}
