package profile

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"wera/internal/normalize"
	"wera/internal/scoring"
)

const applicantInstructions = `You read a resume and pull out contact and education details for job application forms. ` + scoring.Untrusted + `

Return ONLY a JSON object with these string fields, "" when the resume does not say:
{"phone": "", "city": "", "state": "", "country": "", "linkedin": "", "github": "", "portfolio": "", "current_company": "", "current_title": "", "years_experience": "", "school": "", "degree": "", "major": "", "graduation_year": "", "gpa": ""}
Copy values as written; never guess. School, degree and major are for the most recent degree.`

// ApplicantMessages builds the request.
func ApplicantMessages(resume string) []scoring.Message {
	if r := []rune(resume); len(r) > 12000 {
		resume = string(r[:12000])
	}
	return []scoring.Message{
		{Role: "system", Content: applicantInstructions},
		{Role: "user", Content: "<resume>\n" + scoring.Fence(resume) + "\n</resume>"},
	}
}

var (
	linkedInRE = regexp.MustCompile(`(?i)(?:https?://)?(?:[a-z]{2,3}\.)?linkedin\.com/in/[A-Za-z0-9_-]+/?`)
	gitHubRE   = regexp.MustCompile(`(?i)(?:https?://)?github\.com/[A-Za-z0-9_-]+/?`)
	phoneRE    = regexp.MustCompile(`(?:\+?\d{1,2}[\s.-]?)?\(?\d{3}\)?[\s.-]?\d{3}[\s.-]?\d{4}`)
)

// ParseApplicantSuggestions merges the AI reply with what plain patterns
// find in the resume (links and phone numbers are taken from the resume
// text itself, so they are never made up).
func ParseApplicantSuggestions(reply, resume string) (map[string]string, error) {
	var raw map[string]any
	if err := scoring.DecodeJSON(reply, &raw); err != nil {
		return nil, fmt.Errorf("unreadable details: %w", err)
	}
	// Models sometimes answer numbers (a GPA, a year) as numbers.
	out := map[string]string{}
	for k, v := range raw {
		var s string
		switch t := v.(type) {
		case string:
			s = t
		case float64:
			s = strconv.FormatFloat(t, 'f', -1, 64)
		default:
			continue
		}
		out[k] = normalize.Clip(strings.TrimSpace(s), 200)
	}
	// Contact details must appear in the resume verbatim.
	read := out["phone"]
	out["linkedin"], out["github"] = "", ""
	if m := linkedInRE.FindString(resume); m != "" {
		out["linkedin"] = withScheme(m)
	}
	if m := gitHubRE.FindString(resume); m != "" {
		out["github"] = withScheme(m)
	}
	out["phone"] = phoneIn(read, resume)
	if p := out["portfolio"]; p != "" && !strings.Contains(resume, strings.TrimPrefix(strings.TrimPrefix(p, "https://"), "http://")) {
		out["portfolio"] = ""
	}
	return out, nil
}

// phoneIn is the resume's phone number: the one the AI read when its
// digits are in the resume (any country's), else the first that looks
// like a North American number.
func phoneIn(read, resume string) string {
	digits := notDigit.ReplaceAllString(read, "")
	if len(digits) >= 7 && len(digits) <= 15 {
		re := regexp.MustCompile(strings.Join(strings.Split(digits, ""), `[\s().\-/]*`))
		if at := re.FindStringIndex(resume); at != nil && wholeNumber(resume, at) {
			return read
		}
	}
	for from := 0; from < len(resume); {
		at := phoneRE.FindStringIndex(resume[from:])
		if at == nil {
			return ""
		}
		at[0], at[1] = at[0]+from, at[1]+from
		if wholeNumber(resume, at) {
			return strings.TrimSpace(resume[at[0]:at[1]])
		}
		from = at[0] + 1
	}
	return ""
}

var notDigit = regexp.MustCompile(`\D`)

// wholeNumber reports whether s[at] is not cut out of a longer number.
func wholeNumber(s string, at []int) bool {
	digit := func(i int) bool { return i >= 0 && i < len(s) && s[i] >= '0' && s[i] <= '9' }
	return !digit(at[0]-1) && !digit(at[1])
}

func withScheme(u string) string {
	u = strings.TrimSuffix(u, "/")
	if !strings.HasPrefix(strings.ToLower(u), "http") {
		return "https://" + u
	}
	return u
}
