package sources

import (
	"slices"
	"strings"
	"unicode"
)

// corporateSuffixes are trailing words dropped when deriving extra slug
// candidates ("Fireworks AI" -> also try "fireworks").
var corporateSuffixes = map[string]bool{
	"ai": true, "labs": true, "lab": true, "inc": true, "co": true,
	"corp": true, "llc": true, "technologies": true, "systems": true,
	"trading": true, "capital": true, "hq": true, "group": true,
}

// CandidateSlugs derives board-slug candidates from a company name:
// concatenated ("fireworksai"), hyphenated ("fireworks-ai"), and the same
// with common corporate suffixes dropped ("fireworks"). An explicitly
// provided slug is tried first.
func CandidateSlugs(name string, provided ...string) []string {
	var slugs []string
	add := func(s string) {
		if s == "" {
			return
		}
		for _, existing := range slugs {
			if existing == s {
				return
			}
		}
		slugs = append(slugs, s)
	}
	for _, p := range provided {
		if p != "" {
			add(strings.ToLower(strings.TrimSpace(p)))
		}
	}

	words := strings.FieldsFunc(strings.ToLower(name), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	add(strings.Join(words, ""))
	add(strings.Join(words, "-"))
	trimmed := slices.Clone(words)
	for len(trimmed) > 1 && corporateSuffixes[trimmed[len(trimmed)-1]] {
		trimmed = trimmed[:len(trimmed)-1]
		add(strings.Join(trimmed, ""))
		add(strings.Join(trimmed, "-"))
	}
	return slugs
}
