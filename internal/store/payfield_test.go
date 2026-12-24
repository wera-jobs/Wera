package store

import "testing"

// A salary field holds nothing but pay, so it needs no pay word (#442).
func TestPayFromTheSalaryField(t *testing.T) {
	for in, want := range map[string][3]any{
		"$120,000 - $150,000":          {120000.0, 150000.0, "year"},
		"$120k-$150k":                  {120000.0, 150000.0, "year"},
		"$45 - $60/hr":                 {45.0, 60.0, "hour"},
		"$120,000 - $150,000 per year": {120000.0, 150000.0, "year"},
	} {
		v := payValuesFor(in, "")
		lo, _ := v[0].(*float64)
		hi, _ := v[1].(*float64)
		per, _ := v[3].(*string)
		if lo == nil || hi == nil || per == nil || *lo != want[0] || *hi != want[1] || *per != want[2] {
			t.Errorf("%q: %v", in, v)
		}
	}
	if v := payValuesFor("Competitive", ""); v[0].(*float64) != nil {
		t.Errorf("no figure: %v", v)
	}
}
