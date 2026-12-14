// Package support holds small helpers shared by handlers.
package support

import (
	"context"
	"fmt"
	"math"
	"regexp"
	"strings"
	"unicode/utf8"

	"go.laravel.com/db"
	"go.laravel.com/str"
)

var (
	reFence      = regexp.MustCompile("(?s)```.*?```")
	reInlineCode = regexp.MustCompile("`([^`]*)`")
	reImage      = regexp.MustCompile(`!\[[^\]]*\]\([^)]*\)`)
	reLink       = regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`)
	reHTML       = regexp.MustCompile(`<[^>]*>`)
	reHeading    = regexp.MustCompile(`(?m)^\s{0,3}#{1,6}\s.*$`)
	reTable      = regexp.MustCompile(`(?m)^\s*\|.*$`)
	reQuote      = regexp.MustCompile(`(?m)^\s*>\s?`)
	reList       = regexp.MustCompile(`(?m)^\s*([-*+]|\d+\.)\s+`)
	reRule       = regexp.MustCompile(`(?m)^\s*([-*_]\s*){3,}$`)
	reEmphasis   = regexp.MustCompile(`(\*{1,3}|~{2})`)
	reSpace      = regexp.MustCompile(`\s+`)
)

// PlainText strips Markdown syntax so the text can be measured or excerpted.
func PlainText(markdown string) string {
	text := reFence.ReplaceAllString(markdown, " ")
	text = reImage.ReplaceAllString(text, " ")
	text = reLink.ReplaceAllString(text, "$1")
	text = reInlineCode.ReplaceAllString(text, "$1")
	text = reHTML.ReplaceAllString(text, " ")
	text = reHeading.ReplaceAllString(text, " ")
	text = reTable.ReplaceAllString(text, " ")
	text = reQuote.ReplaceAllString(text, "")
	text = reRule.ReplaceAllString(text, " ")
	text = reList.ReplaceAllString(text, "")
	text = reEmphasis.ReplaceAllString(text, "")

	return strings.TrimSpace(reSpace.ReplaceAllString(text, " "))
}

// Excerpt returns plain text of at most limit characters, cut at a word.
func Excerpt(markdown string, limit int) string {
	text := PlainText(markdown)
	if utf8.RuneCountInString(text) <= limit {
		return text
	}
	runes := []rune(text)[:limit]
	cut := string(runes)
	if i := strings.LastIndex(cut, " "); i > limit/2 {
		cut = cut[:i]
	}

	return strings.TrimRight(cut, " .,;:–-") + "…"
}

// ReadingMinutes estimates reading time at 200 words per minute, at least 1.
func ReadingMinutes(markdown string) int {
	words := len(strings.Fields(PlainText(markdown)))
	minutes := int(math.Ceil(float64(words) / 200))
	if minutes < 1 {
		return 1
	}
	if minutes > 999 {
		return 999
	}

	return minutes
}

// WordCount counts the words of Markdown text.
func WordCount(markdown string) int {
	return len(strings.Fields(PlainText(markdown)))
}

// EscapeLike escapes the wildcard characters of a LIKE pattern, so a search for
// "50%" finds the text "50%" and not everything that starts with "50".
func EscapeLike(s string) string {
	replacer := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

	return replacer.Replace(s)
}

// Contains returns a LIKE pattern that matches text containing s.
func Contains(s string) string {
	return "%" + EscapeLike(s) + "%"
}

// Clean trims a search term and limits its length.
func Clean(s string, limit int) string {
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) > limit {
		s = string([]rune(s)[:limit])
	}

	return s
}

// UniqueSlug turns source into a slug that no other row of table uses. The
// table name must be a constant of the application, never user input.
func UniqueSlug(ctx context.Context, table, source string, ignoreID int64) (string, error) {
	base := str.Slug(source)
	if base == "" {
		base = "item"
	}
	if len(base) > 90 {
		base = strings.Trim(base[:90], "-")
	}

	candidate := base
	for i := 2; i < 500; i++ {
		query := db.Table(table).WhereEq("slug", candidate)
		if ignoreID != 0 {
			query = query.WhereNe("id", ignoreID)
		}
		exists, err := query.Exists(ctx)
		if err != nil {
			return "", err
		}
		if !exists {
			return candidate, nil
		}
		candidate = fmt.Sprintf("%s-%d", base, i)
	}

	return base + "-" + strings.ToLower(str.Random(8)), nil
}
