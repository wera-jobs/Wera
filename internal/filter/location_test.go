package filter

import "testing"

func TestApplyLocationRules(t *testing.T) {
	e := newEngine(t)
	const title = "Site Reliability Engineer"
	const desc = "We build reliable systems."
	tests := []struct {
		location string
		excluded bool
	}{
		{"Chicago, IL", false},
		{"New York, NY", false},
		{"Austin, TX (Hybrid)", false},
		{"United States", false},
		{"Remote - US", false},
		{"US Remote", false},
		{"Remote", false},
		{"", false},
		{"Hybrid - Seattle", false},
		{"London, UK", true},
		{"Bangalore, India", true},
		{"Singapore", true},
		{"Toronto, ON, Canada", true},
		{"Hyderabad, Telangana, India", true},
		{"Paris, France", true},
		{"Dublin, Ireland", true},
		{"Tel Aviv, Israel", true},
		{"Rio de Janeiro, Brazil", true},
		{"Ciudad de Mexico, Mexico", true},
		{"Ile-de-France, France", true},
		{"Berlin, DE", true},
		{"Bangalore, IN", true},
		{"Toronto, ON, CA", true},
		{"Vancouver, British Columbia, CA", true},
		{"Mississauga, Ontario, CA", true},
		{"Jerusalem, IL", true},
		{"Tijuana, Baja California, Mexico", true},
		{"Remote in Europe", true},
		{"REMOTE IN EUROPE", true},
		{"London or Dublin", true},
		{"Remote (EMEA or APAC)", true},
		{"Perth, WA, Australia", true},
		{"Remote - UK", true},
		{"London; New York", false},
		{"Austin, tx", false},
		{"Dublin, OH", false},
		{"Vancouver, WA", false},
		{"Paris, TX", false},
		{"Peru, IN", false},
		{"Remote - New England", false},
		{"Remote, India, IN", true},
		{"Ontario, CA", false},
		{"Indianapolis, IN", false},
		{"Santa Fe, New Mexico", false},
		{"Fort Wayne, Indiana", false},
		{"US-TX-Austin", false},
		{"Portland, OR", false},
		{"New Castle, DE 19720", false},
		{"London or San Francisco", false},
		{"Toronto, ON, CA / Remote - US", false},
		{"Bangalore, IN; Boise, ID", false},
		{"Columbus, OH, United States; Dublin, OH, United States", false},
		{"Remote in Canada or the US", false},
	}
	for _, tc := range tests {
		t.Run(tc.location, func(t *testing.T) {
			res := e.Apply(infraPrefs, title, tc.location, desc)
			if res.Stage == StageExcluded != tc.excluded {
				t.Fatalf("location %q: excluded=%v, want %v (reason=%q)",
					tc.location, res.Stage == StageExcluded, tc.excluded, res.Reason)
			}
			if tc.excluded && res.Reason != "location:non_us" {
				t.Errorf("reason: got %q, want location:non_us", res.Reason)
			}
		})
	}
}

func TestApplyFlags(t *testing.T) {
	e := newEngine(t)
	// A hard sponsorship exclude in the same description still drops the job.
	res := e.Apply(infraPrefs, "Site Reliability Engineer", "Chicago, IL",
		"This position requires access to ITAR-controlled technical data. Only U.S. persons may apply. We do not sponsor visas anyway.")
	if res.Stage != StageExcluded {
		t.Fatalf("expected exclude, got %s", res.Stage)
	}

	res = e.Apply(infraPrefs, "Site Reliability Engineer", "Chicago, IL",
		"This position requires access to ITAR-controlled technical data. Only U.S. persons may apply.")
	if res.Stage != StagePendingScore {
		t.Fatalf("expected keep, got %s (%s)", res.Stage, res.Reason)
	}
	if len(res.Flags) == 0 {
		t.Fatal("expected flags from ITAR patterns")
	}
	for _, f := range res.Flags {
		if f != "itar" && f != "u_s_persons" && f != "export_control" {
			t.Errorf("unexpected flag %q", f)
		}
	}
}

func TestEvidenceIsTheMatchedSentence(t *testing.T) {
	e := newEngine(t)
	desc := "We offer visa sponsorship. IBM will not be providing visa sponsorship for this position now or in the future. Please apply today."
	res := e.Apply(infraPrefs, "Site Reliability Engineer", "Chicago, IL", desc)
	if res.Stage != StageExcluded {
		t.Fatalf("expected exclude, got %s", res.Stage)
	}
	want := "IBM will not be providing visa sponsorship for this position now or in the future."
	if res.Evidence != want {
		t.Errorf("evidence: got %q, want %q", res.Evidence, want)
	}
}

func TestTag(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"Senior", "senior"},
		{"Sr.", "sr"},
		{"Staff", "staff"},
		{"Intern", "intern"},
		{"ITAR", "itar"},
		{"U.S. persons", "u_s_persons"},
		{"export control", "export_control"},
	}
	for _, tc := range tests {
		if got := Tag(tc.in); got != tc.want {
			t.Errorf("Tag(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

// Accents are how these cities are spelled, and a city's name inside another word is not that city (#472).
func TestPlacesAbroadWithAccents(t *testing.T) {
	for _, place := range []string{"Zürich", "São Paulo", "Montréal", "Québec", "Kraków", "München", "Tbilisi, Georgia"} {
		if _, non := newEngine(t).readPlace(place); !non {
			t.Errorf("%s is not read as abroad", place)
		}
	}
	for _, place := range []string{"Jerome, ID", "Cañon City, CO", "Atlanta, Georgia"} {
		if us, non := newEngine(t).readPlace(place); !us || non {
			t.Errorf("%s: us %v, abroad %v", place, us, non)
		}
	}
}
