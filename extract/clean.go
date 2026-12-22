package extract

import (
	"html"
	"strings"
	"unicode"
)

// CleanArticleText normalizes extracted copy and drops photo-credit lines that
// RSS/HTML extraction often repeats above and below the lead image.
func CleanArticleText(s string) string {
	s = html.UnescapeString(s)
	s = strings.ReplaceAll(s, "\u00a0", " ")
	s = strings.ReplaceAll(s, "\u202f", " ")
	var paras []string
	seen := map[string]bool{}
	for _, raw := range strings.Split(s, "\n") {
		p := strings.Join(strings.Fields(raw), " ")
		if p == "" {
			continue
		}
		p = stripPhotoPrefix(p)
		if p == "" || isPhotoCredit(p) {
			continue
		}
		key := strings.ToLower(p)
		if seen[key] {
			continue
		}
		seen[key] = true
		paras = append(paras, p)
	}
	return strings.Join(paras, "\n")
}

// CleanSynopsis prepares the short homepage / article lead.
func CleanSynopsis(s string) string {
	s = CleanArticleText(s)
	s = strings.ReplaceAll(s, "\n", " ")
	return strings.Join(strings.Fields(s), " ")
}

func isPhotoCredit(p string) bool {
	up := strings.ToUpper(strings.TrimSpace(p))
	if up == "" {
		return false
	}
	if strings.HasPrefix(up, "PHOTO ") || strings.HasPrefix(up, "PHOTO:") || strings.HasPrefix(up, "PHOTOGRAPH:") || strings.HasPrefix(up, "PHOTOGRAPH ") {
		rest := strings.TrimSpace(stripPhotoPrefix(p))
		return rest == "" || isPhotoCredit(rest)
	}
	if strings.Contains(up, "GETTY IMAGES") && len([]rune(p)) < 80 && !hasSentenceCase(p) {
		return true
	}
	return false
}

func stripPhotoPrefix(p string) string {
	up := strings.ToUpper(p)
	prefixes := []string{"PHOTOGRAPH:", "PHOTOGRAPH ", "PHOTO:", "PHOTO "}
	matched := ""
	for _, pre := range prefixes {
		if strings.HasPrefix(up, pre) {
			matched = pre
			break
		}
	}
	if matched == "" {
		// Guardian often glues the credit to the next sentence: "Getty ImagesEdi Rama"
		if i := gluedCreditIndex(p); i > 0 {
			return strings.TrimSpace(p[i:])
		}
		return p
	}
	rest := strings.TrimSpace(p[len(matched):])
	if rest == "" {
		return ""
	}
	// Drop ALL-CAPS credit tokens, agency names, then keep the caption sentence.
	fields := strings.Fields(rest)
	i := 0
	for i < len(fields) {
		tok := strings.Trim(fields[i], ",.;:()[]")
		if tok == "" {
			i++
			continue
		}
		if isCreditToken(tok) {
			i++
			continue
		}
		break
	}
	if i >= len(fields) {
		return ""
	}
	out := strings.Join(fields[i:], " ")
	if j := gluedCreditIndex(out); j > 0 {
		out = strings.TrimSpace(out[j:])
	}
	return out
}

func isCreditToken(tok string) bool {
	up := strings.ToUpper(tok)
	switch up {
	case "LA", "PRESSE", "ARCHIVES", "ASSOCIATED", "PRESS", "AP", "AFP", "REUTERS",
		"GETTY", "IMAGES", "IMAGE", "ANADOLU", "ABACAPRESS", "VI", "CP", "PC",
		"CANADIAN", "THE", "OF", "AND", "DU", "DE", "DES", "LE",
		"LINKEDIN", "COMPTE", "TIRÉE", "TIREE", "FROM", "COURTESY":
		return true
	}
	letters := 0
	upper := 0
	for _, r := range tok {
		if unicode.IsLetter(r) {
			letters++
			if unicode.IsUpper(r) {
				upper++
			}
		}
	}
	if letters == 0 {
		return true
	}
	// Photographer names and agencies are stored in capitals in La Presse credits.
	return upper == letters && letters >= 2
}

func hasSentenceCase(p string) bool {
	for _, f := range strings.Fields(p) {
		r := []rune(strings.Trim(f, "«»\"'()"))
		if len(r) >= 2 && unicode.IsUpper(r[0]) && unicode.IsLower(r[1]) {
			return true
		}
	}
	return false
}

func gluedCreditIndex(p string) int {
	markers := []string{"Getty Images", "Associated Press", "La Presse", "Archives La Presse"}
	low := strings.ToLower(p)
	for _, m := range markers {
		i := strings.Index(low, strings.ToLower(m))
		if i < 0 {
			continue
		}
		end := i + len(m)
		if end < len(p) {
			r := []rune(p[end:])
			if len(r) > 0 && unicode.IsUpper(r[0]) {
				return end
			}
		}
	}
	return -1
}
