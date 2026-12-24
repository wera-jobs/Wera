package profile

import "regexp"

// Some questions have an answer only the candidate can give, with legal weight: what they signed,
// whether they were convicted or dismissed, who they are related to. A resume that says nothing
// about them is no "no", so the AI never writes one.

var onlyTheyKnow = regexp.MustCompile(`(?i)\bnon-?\s?(compete|solicit\w*)|restrictive covenant|(post-?employment|contractual|legal) (restriction|obligation|agreement)s?|(bound|subject|party) (by|to) (any|an|a) (\w+ ){0,3}(agreement|contract|covenant|restriction|obligation)|\bconvict(ed|ion)|criminal (record|history|offen[cs]e|charge)|felony|misdemeanou?r|(been )?(terminated|dismissed|fired|asked to resign|discharged) (from|for|by)|conflicts? of interest|related to (anyone|any|a current|an employee)|relatives? (who |that )?(work|employed|currently)|debarred|under investigation|disciplinary action`)

// OnlyTheyKnow reports whether a question is one the AI never answers for the candidate.
// A question about their work with such things ("Describe how you handle conflicts of interest") is not one.
func OnlyTheyKnow(question string) bool {
	return onlyTheyKnow.MatchString(question) && !aboutTheirWork.MatchString(question)
}

var aboutTheirWork = regexp.MustCompile(`(?i)^\W*(tell us|describe|explain|how (do|did|would|have) you|what (is|was|experience)|give an example|walk us)|experience (with|in|drafting|negotiating|reviewing)`)

// TheirsToAnswer is what the panel says about such a question.
const TheirsToAnswer = "only you can state this: agreements, legal history and family ties are not in your Wera details"

// SaidBefore reports whether an earlier answer of theirs already covers such a question.
func SaidBefore(prior []PriorAnswer) bool {
	for _, p := range prior {
		if OnlyTheyKnow(p.Question) {
			return true
		}
	}
	return false
}

// noAnswer is a stand-in for an answer ("Not stated", "N/A"): worse than an empty box.
var noAnswer = regexp.MustCompile(`(?i)^\W*(not (stated|specified|provided|available|mentioned|applicable|known)|unknown|n/?a|none (stated|provided|given))\W*$`)
