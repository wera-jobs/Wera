// Package places reads the US state out of a location as people and job
// boards write it. Many state codes are also a country's or a region's
// ("Berlin, DE", "Bengaluru, IN"), so a code counts only where the place
// is not known to be abroad.
package places

import (
	"regexp"
	"strings"
)

// Codes are the US states' codes, as a pattern.
const Codes = `AL|AK|AZ|AR|CA|CO|CT|DE|FL|GA|HI|ID|IL|IN|IA|KS|KY|LA|ME|MD|MA|MI|MN|MS|MO|` +
	`MT|NE|NV|NH|NJ|NM|NY|NC|ND|OH|OK|OR|PA|RI|SC|SD|TN|TX|UT|VT|VA|WA|WV|WI|WY|DC`

var stateNames = map[string]string{
	"alabama": "AL", "alaska": "AK", "arizona": "AZ", "arkansas": "AR", "california": "CA", "colorado": "CO", "connecticut": "CT",
	"delaware": "DE", "district of columbia": "DC", "florida": "FL", "georgia": "GA", "hawaii": "HI", "idaho": "ID", "illinois": "IL",
	"indiana": "IN", "iowa": "IA", "kansas": "KS", "kentucky": "KY", "louisiana": "LA", "maine": "ME", "maryland": "MD",
	"massachusetts": "MA", "michigan": "MI", "minnesota": "MN", "mississippi": "MS", "missouri": "MO", "montana": "MT",
	"nebraska": "NE", "nevada": "NV", "new hampshire": "NH", "new jersey": "NJ", "new mexico": "NM", "new york": "NY",
	"north carolina": "NC", "north dakota": "ND", "ohio": "OH", "oklahoma": "OK", "oregon": "OR", "pennsylvania": "PA",
	"rhode island": "RI", "south carolina": "SC", "south dakota": "SD", "tennessee": "TN", "texas": "TX", "utah": "UT",
	"vermont": "VT", "virginia": "VA", "washington": "WA", "west virginia": "WV", "wisconsin": "WI", "wyoming": "WY",
	"washington dc": "DC", "washington d.c": "DC", "d.c": "DC", "new york city": "NY",
}

// abroad pairs codes (and Georgia) that also name a country or a region
// with that country, and the places they stand for there: "Berlin, DE" is
// Germany, "Toronto, ON, CA" Canada, while "Vancouver, WA" and "Dublin,
// OH" are in the US.
var abroad = map[string]struct {
	country string
	re      *regexp.Regexp
}{
	"DE": {"Germany", known(`germany|deutschland|berlin|munich|m[uü]nchen|hamburg|frankfurt|cologne|k[oö]ln|stuttgart|d[uü]sseldorf|leipzig|dresden|nuremberg|n[uü]rnberg|bonn|hannover|karlsruhe`)},
	"IN": {"India", known(`india\b|bangalore|bengaluru|chennai|hyderabad|pune|mumbai|delhi|gurgaon|gurugram|noida|kolkata|ahmedabad|jaipur|kochi|coimbatore|karnataka|telangana|maharashtra|tamil nadu|haryana`)},
	"CA": {"Canada", known(`canada|toronto|vancouver|montr[eé]al|ottawa|calgary|edmonton|winnipeg|qu[eé]bec|waterloo|kitchener|mississauga|halifax|british columbia|alberta|manitoba|saskatchewan|nova scotia|new brunswick|newfoundland|,\s*ontario|,\s*(?:ON|BC|QC|AB|MB|SK|NS|NB)\b`)},
	"IL": {"Israel", known(`israel|tel[ -]aviv|jerusalem|haifa|herzliya|petah tikva|ramat gan|netanya|be'?er sheva|yokneam`)},
	"CO": {"Colombia", known(`colombia|bogot[aá]|medell[ií]n|cali|barranquilla`)},
	"AR": {"Argentina", known(`argentina|buenos aires|c[oó]rdoba|rosario`)},
	"ID": {"Indonesia", known(`indonesia|jakarta|bandung|surabaya|bali`)},
	"MA": {"Morocco", known(`casablanca|rabat|marrakech`)},
	"WA": {"Australia", known(`perth|western australia`)},
	"PA": {"Panama", known(`panama city`)},
	"GA": {"Georgia", known(`tbilisi|batumi|kutaisi|rustavi`)},
}

func known(places string) *regexp.Regexp {
	return regexp.MustCompile(`(?i)(?:^|[^\p{L}])(?:` + places + `)`)
}

// Abroad is the country a state code stands for in this place, "" when it
// is the US state or the place says nothing about it.
func Abroad(code, place string) string {
	if a, ok := abroad[strings.ToUpper(code)]; ok && a.re.MatchString(place) {
		return a.country
	}
	return ""
}

var (
	codePart = regexp.MustCompile(`^(?:(?i:US|USA)[ -])?(` + Codes + `)(?:[ ,.-]+\d{5}(?:-\d{4})?)?(?:\s*[(–-].*|\s+(?i:or|and|hybrid|remote|office|area|metro\w*)\b.*)?$`)
	zip      = regexp.MustCompile(`\s+\d{5}(?:-\d{4})?$`)
	// What may follow a state without moving the place abroad.
	aside = regexp.MustCompile(`(?i)^(?:u\.?s\.?a?\.?|united states(?: of america)?|remote.*|hybrid.*|on-?site.*|\d{5}(?:-\d{4})?|.*\b(?:area|office|only|metro\w*|county)\b.*)$`)
	// "Austin TX" and "US-TX-Austin": a code in capitals away from a comma.
	looseCode = regexp.MustCompile(`\b(` + Codes + `)\b`)
	nameIn    = func() *regexp.Regexp {
		names := make([]string, 0, len(stateNames))
		for n := range stateNames {
			names = append(names, regexp.QuoteMeta(n))
		}
		return regexp.MustCompile(`(?i)\b(?:` + strings.Join(names, "|") + `)\b`)
	}()
	// Cities named after another state.
	namesake = regexp.MustCompile(`(?i)\b(?:kansas city|oklahoma city|iowa city|virginia beach|california city|texas city|michigan city|indiana borough|wyoming valley)\b`)
)

// State is the code of the US state one place names ("Austin, TX",
// "Seattle, Washington, USA"), "" when it names none or is abroad. The
// state is the last part that reads as one: "Kansas City, Missouri" is
// in Missouri.
func State(place string) string {
	parts := strings.Split(place, ",")
	for i := len(parts) - 1; i >= 0; i-- {
		part := strings.Trim(parts[i], " .")
		if part == "" {
			continue
		}
		var code string
		if len(part) == 2 && i > 0 {
			part = strings.ToUpper(part) // "austin, tx"
		}
		if m := codePart.FindStringSubmatch(part); m != nil {
			code = m[1]
		} else {
			code = stateNames[strings.ToLower(zip.ReplaceAllString(part, ""))]
		}
		if code != "" {
			if Abroad(code, place) != "" {
				return ""
			}
			// "Washington, D.C." and "Washington, DC" both end on DC already.
			return code
		}
		if i > 0 && !aside.MatchString(part) {
			return "" // a country, or something unknown: not sure enough
		}
	}
	// No part is a state by itself: "Remote - Texas", "Austin TX".
	if len(parts) > 2 {
		return ""
	}
	rest := namesake.ReplaceAllString(place, "")
	code := ""
	if m := looseCode.FindStringSubmatch(rest); m != nil {
		code = m[1]
	} else if all := nameIn.FindAllString(rest, -1); len(all) > 0 {
		code = stateNames[strings.ToLower(all[len(all)-1])]
	}
	if code == "" || Abroad(code, place) != "" {
		return ""
	}
	return code
}
