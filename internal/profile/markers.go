package profile

import (
	"regexp"
	"strings"
)

// needsInput finds the marker the AI uses to ask the candidate for a fact,
// wherever it lands in a reply ("NEEDS_INPUT:", "Needs input:").
var needsInput = regexp.MustCompile(`(?i)\bneeds[_ ]input\s*:`)

// SplitNeedsInput separates what the AI wrote for the form from what it
// asks the candidate for. The marker never reaches a form.
func SplitNeedsInput(s string) (text, needs string) {
	loc := needsInput.FindStringIndex(s)
	if loc == nil {
		return s, ""
	}
	return strings.TrimSpace(s[:loc[0]]), toTheReader(strings.TrimSpace(s[loc[1]:]))
}

// aboutThem is how a model talks about the person who is reading: "The candidate has no...".
var aboutThem = []struct {
	re *regexp.Regexp
	to string
}{
	{regexp.MustCompile(`(?i)\bthe (candidate|applicant)['’]s\b`), "your"},
	{regexp.MustCompile(`(?i)\bthe (candidate|applicant) (has|does|is|was)\b`), ""},
	{regexp.MustCompile(`(?i)\bthe (candidate|applicant)\b`), "you"},
}

var youForm = map[string]string{"has": "have", "does": "do", "is": "are", "was": "were"}

// toTheReader puts what the AI needs in the second person: the candidate is the one reading it.
func toTheReader(s string) string {
	for _, a := range aboutThem {
		s = a.re.ReplaceAllStringFunc(s, func(m string) string {
			to := a.to
			if to == "" {
				w := strings.Fields(m)
				to = "you " + youForm[strings.ToLower(w[len(w)-1])]
			}
			if m[0] == 'T' {
				to = strings.ToUpper(to[:1]) + to[1:]
			}
			return to
		})
	}
	return s
}
