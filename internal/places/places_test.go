package places

import "testing"

func TestState(t *testing.T) {
	for in, want := range map[string]string{
		"Austin, TX": "TX", "austin, tx": "TX", "Seattle, WA 98101": "WA", "Seattle, Washington": "WA", "Austin, Texas, USA": "TX",
		"Kansas City, Missouri": "MO", "Kansas City": "", "Kansas City, KS": "KS", "Washington, D.C.": "DC", "Washington, DC": "DC",
		"Charleston, West Virginia": "WV", "New York City": "NY", "New York, NY, Remote": "NY", "Remote - Texas": "TX", "Austin TX": "TX",
		"US-TX-Austin": "TX", "Atlanta, Georgia": "GA", "Dublin, OH": "OH", "Vancouver, WA": "WA", "Peru, IN": "IN", "Wilmington, DE": "DE",
		"San Francisco, CA (Hybrid)": "CA", "Dallas, Dallas County, TX": "TX",
		"Bengaluru, IN": "", "Berlin, DE": "", "Bogota, CO": "", "Tel Aviv, IL": "", "Casablanca, MA": "", "Tbilisi, Georgia": "",
		"Toronto, ON, CA": "", "Morelia, MI, Mexico": "", "Perth, WA, Australia": "", "London, UK": "", "Remote": "", "Remote, US": "",
		"Remote in Europe": "", "": "",
	} {
		if got := State(in); got != want {
			t.Errorf("State(%q) = %q, want %q", in, got, want)
		}
	}
}
