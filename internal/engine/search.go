package engine

import (
	_ "embed"
	"strings"
	"unicode"
)

// Alternate labels are only search terms. They never introduce a write target.
//
//go:embed aliases.txt
var labels string
var synonyms = func() map[string]string {
	m := map[string]string{}
	for _, row := range strings.Split(strings.TrimSpace(labels), "\n") {
		ids, s, _ := strings.Cut(row, "|")
		for _, id := range strings.Fields(ids) {
			m[id] += " " + s
		}
	}
	return m
}()

func normalize(s string) string {
	return strings.Join(strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }), " ")
}
func (i Item) Matches(q string) bool {
	if q == "" {
		return true
	}
	hay := normalize(i.Title + " " + i.Group + " " + i.Info + " " + i.ID + " " + synonyms[i.ID])
	for _, word := range strings.Fields(normalize(q)) {
		if !strings.Contains(hay, word) {
			return false
		}
	}
	return true
}
