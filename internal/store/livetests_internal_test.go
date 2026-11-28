package store

import "testing"

func TestLiveTestDrops(t *testing.T) {
	rows := []LiveTestResult{
		{RanOn: "2026-11-28", System: "Workday", Score: 70},
		{RanOn: "2026-11-28", System: "Lever", Score: 91},
		{RanOn: "2026-11-27", System: "Workday", Score: 85},
		{RanOn: "2026-11-27", System: "Lever", Score: 95},
		{RanOn: "2026-11-26", System: "Workday", Score: 81},
		{RanOn: "2026-11-28", System: "Ashby", Score: 40}, // one night: nothing to compare
	}
	got := liveTestDrops(rows)
	if len(got) != 1 || got[0].System != "Workday" || got[0].Latest != 70 || got[0].Before != 83 {
		t.Fatalf("drops: %+v", got)
	}
}
