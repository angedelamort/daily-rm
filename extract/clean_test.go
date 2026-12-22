package extract

import (
	"strings"
	"testing"
)

func TestCleanArticleTextDropsLaPresseCredits(t *testing.T) {
	in := "PHOTO EDOUARD PLANTE-FRÉCHETTE, ARCHIVES LA PRESSE\n\nLe premier ministre du Québec, Paul St-Pierre Plamondon\n\n(Québec) Le premier ministre Paul St-Pierre Plamondon se rendra en France."
	got := CleanArticleText(in)
	if strings.Contains(got, "PHOTO") || strings.Contains(got, "PLANTE-FRÉCHETTE") {
		t.Fatalf("credit remained: %q", got)
	}
	if !strings.Contains(got, "se rendra en France") {
		t.Fatalf("body lost: %q", got)
	}
}

func TestCleanSynopsisStripsInlineCredit(t *testing.T) {
	in := "PHOTO JOSIE DESMARAIS, LA PRESSE Les paramédics ont voté dans une proportion de 55 %."
	got := CleanSynopsis(in)
	if strings.Contains(got, "PHOTO") || strings.Contains(got, "DESMARAIS") {
		t.Fatalf("credit remained: %q", got)
	}
	if !strings.Contains(got, "paramédics") {
		t.Fatalf("synopsis lost: %q", got)
	}
}

func TestCleanGuardianGluedCredit(t *testing.T) {
	in := "Edi Rama said Farage should show gratitude. Photograph: Dursun Aydemir/Anadolu/Getty ImagesEdi Rama, prime minister of Albania, said Farage should show gratitude."
	got := CleanArticleText(in)
	if strings.Contains(got, "Photograph:") {
		t.Fatalf("credit remained: %q", got)
	}
}
