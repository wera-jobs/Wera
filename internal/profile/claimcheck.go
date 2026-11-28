package profile

import (
	"fmt"
	"regexp"
	"strings"
)

// A question can presuppose what the candidate lacks ("your experience
// building software in AWS (with Terraform)"), and a model drafting the
// answer tends to play along. These checks find the named things a
// question asks about (tools, platforms, certifications) that the
// candidate's own data never mentions, so a draft that claims one is
// reworked and the panel can say what the question assumes.

// nameToken is a word that can name a tool or credential: Terraform, AWS, C++, Node.js, CI/CD, SOC2.
var nameToken = regexp.MustCompile(`[A-Za-z][A-Za-z0-9.+#/-]*[A-Za-z0-9+#]|[A-Z]`)

// questionWords start or fill questions with a capital and are never names.
var questionWords = map[string]bool{}

func init() {
	for _, w := range strings.Fields(`a about an and any are as at be briefly by can could describe did do does example examples explain for give has have how i if in include is it list me more no of on or our outline please provide share talk tell that the this to us walk we what when where which who why will with would yes you your`) {
		questionWords[w] = true
	}
}

// namedTerms lists the words in text that name something: capitalized past a
// sentence's first word, all caps, or with digits or symbols inside.
func namedTerms(text string) []string {
	var out []string
	seen := map[string]bool{}
	for _, loc := range nameToken.FindAllStringIndex(text, -1) {
		w := strings.TrimRight(text[loc[0]:loc[1]], ".-/")
		lower := strings.ToLower(w)
		if len(w) < 2 || questionWords[lower] || seen[lower] {
			continue
		}
		before := strings.TrimRight(text[:loc[0]], " \t(\"'“")
		sentenceStart := before == "" || strings.HasSuffix(before, ".") || strings.HasSuffix(before, "?") || strings.HasSuffix(before, "!") || strings.HasSuffix(before, ":") || strings.HasSuffix(before, "\n")
		inner := w[1:]
		named := strings.ContainsAny(w, "0123456789+#./") || strings.ToLower(inner) != inner || (w[0] >= 'A' && w[0] <= 'Z' && !sentenceStart)
		if !named {
			continue
		}
		seen[lower] = true
		out = append(out, w)
	}
	return out
}

// mentions reports whether text names term as a word of its own (any case).
func mentions(text, term string) bool {
	re, err := regexp.Compile(`(?i)(^|[^A-Za-z0-9])` + regexp.QuoteMeta(term) + `($|[^A-Za-z0-9+#])`)
	return err == nil && re.MatchString(text)
}

// UnsupportedTerms lists the named things the question asks about that the
// candidate's data (profile, resume, details, earlier answers) never
// mentions. Words of the company's name and the role's title are left out.
func UnsupportedTerms(question, data string, skip ...string) []string {
	var out []string
	for _, t := range namedTerms(question) {
		if mentions(data, t) || mentions(strings.Join(skip, " "), t) {
			continue
		}
		out = append(out, t)
	}
	return out
}

// sentenceEnd splits a draft into sentences.
var sentenceEnd = regexp.MustCompile(`[.!?;]\s+|\n+`)

// notAClaim marks a sentence that names a term without claiming it: "I have
// not used Terraform yet", "I'm eager to learn Kubernetes".
var notAClaim = regexp.MustCompile(`(?i)\b(not|never|no|haven'?t|hasn'?t|didn'?t|don'?t|yet|new to|learn(ing)?|pick(ing)? up|ramp(ing)? up|eager|keen|excited to|look(ing)? forward|carr(y|ies) over|transfer(s|able)?|translates?|appl(y|ies) (directly )?to|would|could|closest|rather than|instead of|similar|same ones|ready to|plan to)\b`)

// ClaimedTerms are the unsupported terms the draft claims: named in a
// sentence that does not say the candidate lacks them or would learn them.
func ClaimedTerms(answer string, unsupported []string) []string {
	var out []string
	sentences := sentenceEnd.Split(answer, -1)
	for _, t := range unsupported {
		for _, s := range sentences {
			if mentions(s, t) && !notAClaim.MatchString(s) {
				out = append(out, t)
				break
			}
		}
	}
	return out
}

// ClaimFix is the rework steer for a draft that used terms the data lacks.
func ClaimFix(terms []string) string {
	list := strings.Join(terms, ", ")
	return fmt.Sprintf("The candidate's data never mentions %s: do not say or imply they have used it. Lead with the closest real experience from the data, then say plainly, in one short sentence, that they have not used %s yet.", list, list)
}

// AnswerData is everything the candidate's answer may draw facts from, for UnsupportedTerms.
func AnswerData(in AnswerInput) string {
	var b strings.Builder
	b.WriteString(in.Profile)
	b.WriteByte('\n')
	b.WriteString(in.Resume)
	for k, v := range in.Details {
		b.WriteString("\n" + k + ": " + v)
	}
	for _, p := range in.Prior {
		b.WriteString("\n" + p.Answer)
	}
	return b.String()
}
