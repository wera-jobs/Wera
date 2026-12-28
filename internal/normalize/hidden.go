package normalize

import (
	"regexp"
	"strconv"
	"strings"
)

// A posting can hold text nobody sees on the page: lines meant only for AI
// tools. What a style hides is read property by property, so a normal
// "font-size: 1em" or "background-color: transparent" hides nothing.

var (
	// styled matches the opening tag of an element with a style.
	styled = regexp.MustCompile(`(?is)<(span|div|p|font|small|li|td|section|b|i|em|strong)\b[^>]*?\sstyle\s*=\s*(?:"([^"]*)"|'([^']*)')[^>]*>`)

	cssSize   = regexp.MustCompile(`^(\d*\.?\d+)\s*(px|pt|em|rem|%)?$`)
	cssWhite  = regexp.MustCompile(`^(?:#fff(?:fff)?|white|rgba?\(\s*255\s*,\s*255\s*,\s*255\s*(?:,\s*[\d.]+\s*)?\))$`)
	cssOffset = regexp.MustCompile(`^-\d{3,}(?:\.\d+)?px$`)
	// coloredBack finds a background that white text can be read on.
	coloredBack = regexp.MustCompile(`(?i)background(?:-color)?\s*:\s*([^;"']+)`)
)

// hidesText reports whether an element with this style shows nothing. dark
// is whether the page has a background white text can be read on.
func hidesText(style string, dark bool) bool {
	for _, decl := range strings.Split(style, ";") {
		name, value, ok := strings.Cut(decl, ":")
		if !ok {
			continue
		}
		value = strings.TrimSpace(strings.ToLower(value))
		value = strings.TrimSpace(strings.TrimSuffix(value, "!important"))
		switch strings.TrimSpace(strings.ToLower(name)) {
		case "display":
			if value == "none" {
				return true
			}
		case "visibility":
			if value == "hidden" {
				return true
			}
		case "opacity":
			if n, err := strconv.ParseFloat(value, 64); err == nil && n < 0.1 {
				return true
			}
		case "font-size":
			if tiny(value) {
				return true
			}
		case "color":
			if value == "transparent" || (!dark && cssWhite.MatchString(value)) {
				return true
			}
		case "left", "top", "text-indent":
			if cssOffset.MatchString(value) {
				return true
			}
		}
	}
	return false
}

// tiny reports whether a font size is too small to read.
func tiny(size string) bool {
	m := cssSize.FindStringSubmatch(size)
	if m == nil {
		return false
	}
	n, err := strconv.ParseFloat(m[1], 64)
	if err != nil {
		return false
	}
	switch m[2] {
	case "em", "rem":
		return n <= 0.2
	case "%":
		return n <= 20
	case "":
		return n == 0
	}
	return n < 3
}

// darkBackground reports whether any element sets a background that is not
// white or see-through: white text may then be meant to be read.
func darkBackground(s string) bool {
	for _, m := range coloredBack.FindAllStringSubmatch(s, -1) {
		v := strings.ToLower(strings.TrimSpace(m[1]))
		switch v {
		case "transparent", "none", "inherit", "initial", "unset":
			continue
		}
		if !cssWhite.MatchString(v) {
			return true
		}
	}
	return false
}

// dropHidden takes out the elements a style hides, with what is in them.
func dropHidden(s string) string {
	if !strings.Contains(s, "style") && !strings.Contains(s, "STYLE") {
		return s
	}
	dark := darkBackground(s)
	var b strings.Builder
	at := 0
	for at < len(s) {
		m := styled.FindStringSubmatchIndex(s[at:])
		if m == nil {
			break
		}
		var style string
		if m[4] >= 0 {
			style = s[at+m[4] : at+m[5]]
		} else {
			style = s[at+m[6] : at+m[7]]
		}
		start, inside := at+m[0], at+m[1]
		if !hidesText(style, dark) {
			b.WriteString(s[at:inside])
			at = inside
			continue
		}
		b.WriteString(s[at:start])
		b.WriteByte(' ')
		at = closing(s, inside, strings.ToLower(s[at+m[2]:at+m[3]]))
	}
	b.WriteString(s[at:])
	return b.String()
}

var closers = map[string]*regexp.Regexp{}

func init() {
	for _, t := range []string{"span", "div", "p", "font", "small", "li", "td", "section", "b", "i", "em", "strong"} {
		closers[t] = regexp.MustCompile(`(?i)<(/?)\s*` + t + `(?:\s[^>]*)?>`)
	}
}

// closing is where the element whose inside starts at from ends, elements
// of the same name within it counted. One that is never closed is left as
// it is: only its opening tag goes.
func closing(s string, from int, tag string) int {
	depth := 1
	for _, m := range closers[tag].FindAllStringSubmatchIndex(s[from:], -1) {
		if m[3] > m[2] {
			depth--
		} else {
			depth++
		}
		if depth == 0 {
			return from + m[1]
		}
	}
	return from
}
