package launcher

import (
	"bytes"
	"fmt"
	"strings"
)

// Cover page matches the Yomi shortcut: half of the reMarkable 1 screen,
// with type large enough to read in the My Files thumbnail.
const (
	coverW = 702
	coverH = 936
)

type coverLine struct {
	text string
	size float64
	bold bool
	y    float64
}

func shortcutPDF() []byte {
	var stream strings.Builder
	stream.WriteString("q\n30 30 642 876 re\n6 w\n0 0 0 RG S\nQ\n")
	for _, line := range coverLines() {
		font := "/F1"
		if line.bold {
			font = "/F2"
		}
		x := (float64(coverW) - helveticaWidth(line.text, line.size, line.bold)) / 2
		fmt.Fprintf(&stream, "BT\n%s %.0f Tf\n1 0 0 1 %.2f %.2f Tm\n(%s) Tj\nET\n", font, line.size, x, line.y, pdfString(line.text))
	}
	stream.WriteString("q\n180 501 m\n522 501 l\n4 w\n0 0 0 RG S\nQ\n")
	content := stream.String()

	objects := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %d %d] /Contents 4 0 R /Resources << /Font << /F1 5 0 R /F2 6 0 R >> >> >>", coverW, coverH),
		"",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica-Bold /Encoding /WinAnsiEncoding >>",
	}
	var buf bytes.Buffer
	buf.WriteString("%PDF-1.4\n")
	offsets := make([]int, len(objects)+1)
	for i, obj := range objects {
		offsets[i+1] = buf.Len()
		fmt.Fprintf(&buf, "%d 0 obj\n", i+1)
		if i == 3 {
			fmt.Fprintf(&buf, "<< /Length %d >>\nstream\n%s\nendstream\n", len(content), content)
		} else {
			buf.WriteString(obj)
			buf.WriteByte('\n')
		}
		buf.WriteString("endobj\n")
	}
	xref := buf.Len()
	fmt.Fprintf(&buf, "xref\n0 %d\n0000000000 65535 f \n", len(objects)+1)
	for i := 1; i <= len(objects); i++ {
		fmt.Fprintf(&buf, "%010d 00000 n \n", offsets[i])
	}
	fmt.Fprintf(&buf, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objects)+1, xref)
	return buf.Bytes()
}

func coverLines() []coverLine {
	return []coverLine{
		{text: "DAILY", size: 104, bold: true, y: 636},
		{text: "READER", size: 64, bold: true, y: 541},
		{text: "News & weather", size: 34, y: 426},
		{text: "Tap this book in My Files", size: 24, y: 206},
		{text: "to open Daily Reader.", size: 24, y: 174},
	}
}

func pdfString(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch c {
		case '(', ')', '\\':
			b.WriteByte('\\')
			b.WriteByte(c)
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}

func helveticaWidth(s string, size float64, bold bool) float64 {
	widths := helvetica
	if bold {
		widths = helveticaBold
	}
	var units int
	for i := 0; i < len(s); i++ {
		c := s[i]
		if int(c) < len(widths) && widths[c] > 0 {
			units += widths[c]
			continue
		}
		units += 556
	}
	return float64(units) * size / 1000
}

// Adobe Helvetica / Helvetica-Bold widths for WinAnsi 32..126.
var helvetica = [128]int{
	32: 278, 33: 278, 34: 355, 35: 556, 36: 556, 37: 889, 38: 667, 39: 191,
	40: 333, 41: 333, 42: 389, 43: 584, 44: 278, 45: 333, 46: 278, 47: 278,
	48: 556, 49: 556, 50: 556, 51: 556, 52: 556, 53: 556, 54: 556, 55: 556,
	56: 556, 57: 556, 58: 278, 59: 278, 60: 584, 61: 584, 62: 584, 63: 556,
	64: 1015, 65: 667, 66: 667, 67: 722, 68: 722, 69: 667, 70: 611, 71: 778,
	72: 722, 73: 278, 74: 500, 75: 667, 76: 556, 77: 833, 78: 722, 79: 778,
	80: 667, 81: 778, 82: 722, 83: 667, 84: 611, 85: 722, 86: 667, 87: 944,
	88: 667, 89: 667, 90: 611, 91: 278, 92: 278, 93: 278, 94: 469, 95: 556,
	96: 333, 97: 556, 98: 556, 99: 500, 100: 556, 101: 556, 102: 278, 103: 556,
	104: 556, 105: 222, 106: 222, 107: 500, 108: 222, 109: 833, 110: 556, 111: 556,
	112: 556, 113: 556, 114: 333, 115: 500, 116: 278, 117: 556, 118: 500, 119: 722,
	120: 500, 121: 500, 122: 500, 123: 334, 124: 260, 125: 334, 126: 584,
}

var helveticaBold = [128]int{
	32: 278, 33: 333, 34: 474, 35: 556, 36: 556, 37: 889, 38: 722, 39: 238,
	40: 333, 41: 333, 42: 389, 43: 584, 44: 278, 45: 333, 46: 278, 47: 278,
	48: 556, 49: 556, 50: 556, 51: 556, 52: 556, 53: 556, 54: 556, 55: 556,
	56: 556, 57: 556, 58: 333, 59: 333, 60: 584, 61: 584, 62: 584, 63: 611,
	64: 975, 65: 722, 66: 722, 67: 722, 68: 722, 69: 667, 70: 611, 71: 778,
	72: 722, 73: 278, 74: 556, 75: 722, 76: 611, 77: 833, 78: 722, 79: 778,
	80: 667, 81: 778, 82: 722, 83: 667, 84: 611, 85: 722, 86: 667, 87: 944,
	88: 667, 89: 667, 90: 611, 91: 333, 92: 278, 93: 333, 94: 584, 95: 556,
	96: 333, 97: 556, 98: 611, 99: 556, 100: 611, 101: 556, 102: 333, 103: 611,
	104: 611, 105: 278, 106: 278, 107: 556, 108: 278, 109: 889, 110: 611, 111: 611,
	112: 611, 113: 611, 114: 389, 115: 556, 116: 333, 117: 611, 118: 556, 119: 778,
	120: 556, 121: 556, 122: 500, 123: 389, 124: 280, 125: 389, 126: 584,
}
