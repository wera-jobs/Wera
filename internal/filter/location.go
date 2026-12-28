package filter

import (
	"regexp"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"

	"wera/internal/places"
)

var (
	// placeSplit separates the places a location lists. A comma does not:
	// it joins a city to its state.
	placeSplit  = regexp.MustCompile(`(?i)[;|/&\n]|\s+(?:or|and)\s+|\s\+\s`)
	notStateRE  = regexp.MustCompile(notStates)
	usStateRE   = regexp.MustCompile(usState)
	stateCodeRE = regexp.MustCompile(`(?i)\b(?:` + places.Codes + `)\b`)
)

// looksNonUS reports whether a location is clearly outside the US: none
// of its places is in the US (states, cities, "United States",
// "Remote - US") and one is known to be elsewhere. Ambiguous locations
// (e.g. plain "Remote") keep the job; the LLM confirms later.
func (e *Engine) looksNonUS(location string) bool {
	abroad := false
	for _, place := range placeSplit.Split(location, -1) {
		switch us, foreign := e.readPlace(strings.TrimSpace(place)); {
		case us:
			return false
		case foreign:
			abroad = true
		}
	}
	return abroad
}

// withoutAccents writes "Zürich" and "São Paulo" as the patterns do.
func withoutAccents(s string) string {
	for i := range len(s) {
		if s[i] >= 0x80 {
			return strings.Map(func(r rune) rune {
				if unicode.Is(unicode.Mn, r) {
					return -1
				}
				return r
			}, norm.NFD.String(s))
		}
	}
	return s
}

// readPlace tells whether one place is in the US or known to be abroad
// (neither when it can't tell). A name settles it; a bare state code does
// unless the place is where the code means a country, or a country is
// named.
func (e *Engine) readPlace(place string) (us, foreign bool) {
	if place == "" {
		return false, false
	}
	place = withoutAccents(place)
	if notStateRE.MatchString(place) {
		return false, true
	}
	for _, re := range e.usPositive {
		if re.MatchString(place) {
			return true, false
		}
	}
	if at := usStateRE.FindStringIndex(place); at != nil {
		for _, c := range stateCodeRE.FindAllString(place, -1) {
			if places.Abroad(c, place) != "" {
				return false, true
			}
		}
		// "Dublin, OH" and "Peru, IN" are in the US; what follows the code settles
		// "Perth, WA, Australia" and "REMOTE IN EUROPE".
		if matchAny(e.nonUSArea, place[at[0]+2:]) {
			return false, true
		}
		return true, false
	}
	return false, matchAny(e.nonUSArea, place) || matchAny(e.nonUS, place)
}

// Tag turns matched text into a short lowercase reason tag:
// "Senior" -> "senior", "U.S. persons" -> "us_persons".
func Tag(s string) string {
	s = strings.ToLower(s)
	var b strings.Builder
	lastUnderscore := false
	for _, r := range s {
		isWord := (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9')
		if isWord {
			b.WriteRune(r)
			lastUnderscore = false
		} else if b.Len() > 0 && !lastUnderscore {
			b.WriteByte('_')
			lastUnderscore = true
		}
	}
	return strings.Trim(b.String(), "_")
}

var sentenceRE = regexp.MustCompile(`(?:\b[A-Z]\.[A-Z]\.|[^.!?\n])+[.!?]*`) // "U.S." ends none

// sentenceFor returns the sentence in text containing the first match of
// re, as evidence stored with the exclude.
func sentenceFor(re *regexp.Regexp, text string) string {
	for _, s := range sentenceRE.FindAllString(text, -1) {
		if re.MatchString(s) {
			return strings.TrimSpace(s)
		}
	}
	// Fallback: 120 chars around the match.
	loc := re.FindStringIndex(text)
	if loc == nil {
		return text
	}
	start, end := loc[0]-60, loc[1]+60
	if start < 0 {
		start = 0
	}
	if end > len(text) {
		end = len(text)
	}
	return text[start:end]
}
