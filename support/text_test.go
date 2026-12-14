package support_test

import (
	"strings"
	"testing"

	"app/support"
)

func TestExcerptSkipsHeadingsTablesAndMarkup(t *testing.T) {
	markdown := "## Judul bagian\n\nIni **tebal**, ini *miring*, dan [tautan](https://x.test).\n\n| a | b |\n| - | - |\n| 1 | 2 |\n\n![gambar](/storage/a.png)\n"

	got := support.Excerpt(markdown, 200)

	if got != "Ini tebal, ini miring, dan tautan." {
		t.Fatalf("Excerpt = %q", got)
	}
}

func TestExcerptCutsAtAWordAndAddsAnEllipsis(t *testing.T) {
	got := support.Excerpt(strings.Repeat("kata ", 100), 40)

	if len([]rune(got)) > 41 || !strings.HasSuffix(got, "…") || strings.Contains(got, "kat…") {
		t.Fatalf("Excerpt = %q", got)
	}
}

func TestReadingMinutesIsAtLeastOneAndGrowsWithLength(t *testing.T) {
	if got := support.ReadingMinutes(""); got != 1 {
		t.Fatalf("empty text = %d minutes", got)
	}
	if got := support.ReadingMinutes(strings.Repeat("kata ", 650)); got != 4 {
		t.Fatalf("650 words = %d minutes, want 4", got)
	}
}

func TestEscapeLikeNeutralisesWildcards(t *testing.T) {
	if got := support.EscapeLike(`50%_\`); got != `50\%\_\\` {
		t.Fatalf("EscapeLike = %q", got)
	}
	if got := support.Contains("a%b"); got != `%a\%b%` {
		t.Fatalf("Contains = %q", got)
	}
}

func TestCleanTrimsAndLimitsSearchTerms(t *testing.T) {
	if got := support.Clean("  halo  ", 80); got != "halo" {
		t.Fatalf("Clean = %q", got)
	}
	if got := support.Clean(strings.Repeat("é", 200), 80); len([]rune(got)) != 80 {
		t.Fatalf("Clean kept %d runes", len([]rune(got)))
	}
}
