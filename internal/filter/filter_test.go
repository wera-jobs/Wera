package filter

import (
	"path/filepath"
	"strings"
	"testing"

	"wera/internal/config"
)

func newEngine(t *testing.T) *Engine {
	t.Helper()
	r, err := config.LoadRoles(filepath.Join("..", "..", "config", "roles.yaml"))
	if err != nil {
		t.Fatalf("load roles.yaml: %v", err)
	}
	e, err := New(r)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return e
}

// infraPrefs reproduces the original single-user rules: entry/junior
// infrastructure roles in the US, sponsorship required.
var infraPrefs = &config.Preferences{
	RoleFamilies: []string{"sre", "platform", "devops", "infrastructure", "swe_infra",
		"production", "trading_ops", "ml_infra", "early_career"},
	Levels:           []string{"entry", "mid"},
	MaxYearsRequired: 3,
	USOnly:           true,
	NeedsSponsorship: true,
}

func TestApplyTitleRules(t *testing.T) {
	e := newEngine(t)
	const neutralDesc = "We build reliable systems and welcome new graduates."
	tests := []struct {
		title    string
		excluded bool
		reason   string
		category string // must be among matched categories (if kept)
	}{
		{"Site Reliability Engineer", false, "", "sre"},
		{"SRE Monitoring Platform Software Engineer (Entry Level)", false, "", "sre"},
		{"Infrastructure Software Engineer", false, "", "infrastructure"},
		{"Software Engineer - Dedicated Inference", false, "", "ml_infra"},
		{"Software Engineer, Infrastructure", false, "", "swe_infra"},
		{"Trade Systems Engineer", false, "", "trading_ops"},
		{"Junior Cloud Platform Engineer", false, "", "platform"},
		{"Member of Technical Staff - Systems", false, "", "mts_infra"},
		{"Senior Site Reliability Engineer", true, "title:senior", ""},
		{"Staff Software Engineer, Infrastructure", true, "title:staff", ""},
		{"Member of Technical Staff - Product Design", true, "title:staff", ""},
		{"Software Engineer Intern, Infrastructure", true, "title:intern", ""},
		{"Software Engineer, Frontend", true, "title:no_category", ""},
		{"Account Executive - AI Native", true, "title:no_category", ""},
	}
	for _, tc := range tests {
		t.Run(tc.title, func(t *testing.T) {
			res := e.Apply(infraPrefs, tc.title, "Chicago, IL", neutralDesc)
			if res.Stage == StageExcluded && !tc.excluded {
				t.Fatalf("kept expected, got exclude %q (%q)", res.Reason, res.Evidence)
			}
			if res.Stage != StageExcluded && tc.excluded {
				t.Fatalf("exclude %q expected, got stage %s", tc.reason, res.Stage)
			}
			if tc.excluded && res.Reason != tc.reason {
				t.Fatalf("reason: got %q, want %q", res.Reason, tc.reason)
			}
			if !tc.excluded {
				found := false
				for _, c := range res.Categories {
					if c == tc.category {
						found = true
					}
				}
				if !found {
					t.Fatalf("categories %v missing %q", res.Categories, tc.category)
				}
			}
		})
	}
}

func TestApplySponsorshipRules(t *testing.T) {
	e := newEngine(t)
	const title = "Site Reliability Engineer"
	const location = "Chicago, IL"
	tests := []struct {
		name     string
		desc     string
		excluded bool
	}{
		{"ibm explicit no", "IBM will not be providing visa sponsorship for this position now or in the future.", true},
		{"swing unable to provide", "Swing Education is unable to provide employment visa sponsorship, including H-1B sponsorship, for this position.", true},
		{"authorized without sponsorship", "Applicants must be currently authorized to work in the United States on a full-time basis without current or future sponsorship.", true},
		{"not able to sponsor", "We are not able to sponsor visas for this role.", true},
		{"sponsorship not available", "Sponsorship is not available for this position.", true},
		{"without need for sponsorship", "Candidates must have the ability to work without a need for current or future visa sponsorship.", true},
		{"do not sponsor", "We do not sponsor visas.", true},
		{"cannot sponsor", "The company cannot sponsor employment visas at this time.", true},
		{"no visa sponsorship", "No visa sponsorship is available.", true},
		// Missed until #467.
		{"curly can't", "We can\u2019t sponsor visas.", true},
		{"curly won't", "We won\u2019t sponsor visas for this role.", true},
		{"not eligible", "This role is not eligible for immigration sponsorship.", true},
		{"not considered", "Candidates requiring sponsorship will not be considered.", true},
		{"citizens", "Applicants must be U.S. citizens and need no sponsorship.", true},
		{"asked, not refused", "Let us know if you will require sponsorship; it does not affect our decision.", false},
		{"no harm in asking", "Requiring sponsorship will not affect your application.", false},
		{"considered", "Candidates requiring sponsorship will be considered.", false},
		{"available", "Sponsorship is available for this role.", false},
		{"may be available", "Visa sponsorship (including H-1B) may be available for this position.", false},
		{"we offer", "We offer visa sponsorship.", false},
		{"opt cpt", "Eligible for visa sponsorship and open to candidates with OPT/CPT.", false},
		{"no relocation requirement", "There is no requirement to relocate.", false},
		{"sponsorship without exception", "We provide sponsorship for qualified candidates without exception.", false},
		{"not required to apply", "Sponsorship is not required to apply; we sponsor visas.", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			res := e.Apply(infraPrefs, title, location, tc.desc)
			if res.Stage == StageExcluded != tc.excluded {
				t.Fatalf("excluded=%v, want %v (reason=%q evidence=%q)",
					res.Stage == StageExcluded, tc.excluded, res.Reason, res.Evidence)
			}
			if tc.excluded {
				if res.Reason != "sponsorship:explicit_no" {
					t.Errorf("reason: got %q, want sponsorship:explicit_no", res.Reason)
				}
				if res.Evidence != strings.ReplaceAll(tc.desc, "\u2019", "'") {
					t.Errorf("evidence: got %q, want the matched sentence %q", res.Evidence, tc.desc)
				}
			}
		})
	}
}

func TestApplyOtherUsers(t *testing.T) {
	e := newEngine(t)
	const desc = "We do not sponsor visas."
	dataSWE := &config.Preferences{
		RoleFamilies: []string{"software_engineering", "data_science", "ml_engineering"},
		Levels:       []string{"entry", "mid", "senior"},
		USOnly:       true,
	}
	anywhere := &config.Preferences{
		RoleFamilies: []string{"data_science"},
		Levels:       []string{"internship", "entry"},
	}
	tests := []struct {
		name     string
		prefs    *config.Preferences
		title    string
		location string
		reason   string // "" = kept
		category string
	}{
		{"swe kept", dataSWE, "Software Engineer, Frontend", "Seattle, WA", "", "software_engineering"},
		{"senior accepted", dataSWE, "Senior Data Scientist, Flight Operations", "Dallas, TX", "", "data_science"},
		{"no sponsorship needed", dataSWE, "Machine Learning Engineer", "Remote - US", "", "ml_engineering"},
		{"mts generic", dataSWE, "Member of Technical Staff", "San Francisco, CA", "", "mts_software"},
		{"management not accepted", dataSWE, "Director of Data Science", "Austin, TX", "title:director", ""},
		{"family not selected", dataSWE, "Site Reliability Engineer", "Austin, TX", "title:no_category", ""},
		{"non-US dropped", dataSWE, "Data Scientist", "London, UK", "location:non_us", ""},
		{"non-US allowed", anywhere, "Data Scientist", "London, UK", "", "data_science"},
		{"internship accepted", anywhere, "Data Science Intern", "Chicago, IL", "", "data_science"},
		{"mid-level marker free", anywhere, "Data Scientist II", "Chicago, IL", "", "data_science"},
		{"senior not accepted", anywhere, "Staff Data Scientist", "Chicago, IL", "title:staff", ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			res := e.Apply(tc.prefs, tc.title, tc.location, desc)
			if tc.reason != "" {
				if res.Stage != StageExcluded || res.Reason != tc.reason {
					t.Fatalf("want excluded %q, got stage %s reason %q", tc.reason, res.Stage, res.Reason)
				}
				return
			}
			if res.Stage != StagePendingScore {
				t.Fatalf("want kept, got %s %q (%q)", res.Stage, res.Reason, res.Evidence)
			}
			found := false
			for _, c := range res.Categories {
				found = found || c == tc.category
			}
			if !found {
				t.Fatalf("categories %v missing %q", res.Categories, tc.category)
			}
		})
	}
}

// TestApplyCareers covers families outside tech: a nurse and a teacher
// see their jobs, and words that mean seniority in tech ("Staff", "IV")
// do not drop ordinary clinical titles.
func TestApplyCareers(t *testing.T) {
	e := newEngine(t)
	nurse := &config.Preferences{RoleFamilies: []string{"registered_nursing"}, Levels: []string{"entry", "mid"}, USOnly: true}
	experienced := &config.Preferences{RoleFamilies: []string{"registered_nursing"}, Levels: []string{"mid"}, USOnly: true}
	teacher := &config.Preferences{RoleFamilies: []string{"teaching", "childcare"}, Levels: []string{"entry", "mid"}, USOnly: true}
	tests := []struct {
		name   string
		prefs  *config.Preferences
		title  string
		reason string // "" = kept
	}{
		{"rn", nurse, "Registered Nurse II, Emergency Department", ""},
		{"staff nurse is not senior", nurse, "Staff Nurse II, Neonatal ICU", ""},
		{"iv therapy is not level IV", nurse, "IV Therapy Nurse - Infusion Center", ""},
		{"charge nurse", nurse, "Charge Nurse, Surgery", ""},
		{"specialty suffix", nurse, "Stepdown Medicine Nurse BWH", ""},
		{"rn abbreviation", nurse, "Per Diem RN - Oncology Practice - MGH", ""},
		{"new grad residency", nurse, "RN Residency Program - Med/Surg", ""},
		{"residency is entry level", experienced, "RN Residency Program - Med/Surg", "title:rn_residency"},
		{"senior staff nurse is senior", nurse, "Senior Staff Nurse, Cardiology", "title:senior"},
		{"nurse manager is management", nurse, "Clinical Nurse Manager, Telemetry", "title:nurse_manager"},
		{"nursing supervisor", nurse, "Nursing Supervisor, Nights", "title:supervisor"},
		{"np is its own family", nurse, "Nurse Practitioner, Family Medicine", "title:no_category"},
		{"cna is its own family", nurse, "Certified Nursing Assistant", "title:no_category"},
		{"lpn is its own family", nurse, "LPN - Long Term Care", "title:no_category"},
		{"tech roles hidden", nurse, "Software Engineer", "title:no_category"},
		{"teacher", teacher, "High School Chemistry Teacher (2026-27)", ""},
		{"preschool", teacher, "Preschool Lead Teacher", "title:lead"},
		{"assistant principal is management", teacher, "Assistant Principal, Middle School", "title:assistant_principal"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			res := e.Apply(tc.prefs, tc.title, "Boston, MA", "")
			if tc.reason != "" {
				if res.Stage != StageExcluded || res.Reason != tc.reason {
					t.Fatalf("want excluded %q, got stage %s reason %q", tc.reason, res.Stage, res.Reason)
				}
				return
			}
			if res.Stage != StagePendingScore {
				t.Fatalf("want kept, got %s %q (%q)", res.Stage, res.Reason, res.Evidence)
			}
		})
	}
}

func TestKeySentences(t *testing.T) {
	text := "We love Go.\nUnfortunately we will not provide\nvisa sponsorship for this role. Perks include snacks."
	got := keySentences(text, strings.ToLower(text), sponsorWords)
	if !strings.Contains(got, "will not provide\nvisa sponsorship") {
		t.Errorf("a refusal wrapped across lines must stay intact: %q", got)
	}
	if keySentences("No mention here.", "no mention here.", sponsorWords) != "" {
		t.Error("text without keywords should give nothing to scan")
	}
	odd := "İstanbul office. We do not sponsor visas."
	if got := keySentences(odd, strings.ToLower(odd), sponsorWords); got != odd {
		t.Errorf("byte-length change must fall back to the whole text, got %q", got)
	}
}
