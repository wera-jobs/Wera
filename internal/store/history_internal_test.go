package store

import "testing"

func TestCompanyAndTitleKeys(t *testing.T) {
	for _, c := range [][2]string{{"Acme, Inc.", "acme"}, {"ACME", "acme"}, {"The Acme Company", "acme"}, {"Globex Corporation", "globex"}} {
		if got := CompanyKey(c[0]); got != c[1] {
			t.Errorf("CompanyKey(%q) = %q, want %q", c[0], got, c[1])
		}
	}
	same := [][2]string{{"Data Analyst - Austin, TX", "Data Analyst (Remote)"}, {"Data Analyst | Remote", "data analyst"}, {"Data Analyst [Hybrid]", "Data Analyst, New York"}}
	for _, c := range same {
		if TitleKey(c[0]) != TitleKey(c[1]) {
			t.Errorf("%q and %q should be the same role: %q vs %q", c[0], c[1], TitleKey(c[0]), TitleKey(c[1]))
		}
	}
	if TitleKey("Senior Data Analyst") == TitleKey("Data Analyst") {
		t.Error("a senior role is another role")
	}
}
