package oracle

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"wera/internal/sources"
)

func newTestAdapter(t *testing.T) *Adapter {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		finder := r.URL.Query().Get("finder")
		switch r.URL.Path {
		case "/hcmRestApi/resources/latest/recruitingCEJobRequisitions":
			if !strings.HasPrefix(finder, "findReqs;siteNumber=CX_1,") || !strings.Contains(finder, "sortBy=POSTING_DATES_DESC") {
				t.Errorf("bad list finder %q", finder)
			}
			serve(t, w, "testdata/list.json")
		case "/hcmRestApi/resources/latest/recruitingCEJobRequisitionDetails":
			if finder != `ById;Id="400067771",siteNumber=CX_1` {
				w.Write([]byte(`{"items":[],"count":0}`))
				return
			}
			serve(t, w, "testdata/detail.json")
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return NewWithBaseURL(sources.NewHTTP("Wera/test"), srv.URL)
}

func serve(t *testing.T, w http.ResponseWriter, path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(data)
}

func TestListAndDetail(t *testing.T) {
	a := newTestAdapter(t)
	jobs, complete, err := a.ListNew(context.Background(), "acme.fa.us2/CX_1", map[string]bool{})
	if err != nil || !complete {
		t.Fatalf("ListNew: %v (complete %v)", err, complete)
	}
	if len(jobs) != 2 {
		t.Fatalf("want 2 jobs, got %d", len(jobs))
	}
	j := jobs[0]
	if j.ExtID != "acme.fa.us2/CX_1#400067771" || j.Title != "Registered Nurse - Med/Surg" ||
		j.LocationRaw != "Columbus, OH, United States; Dublin, OH, United States" || *j.IsRemote ||
		j.URL != "https://acme.fa.us2.oraclecloud.com/hcmUI/CandidateExperience/en/sites/CX_1/job/400067771" {
		t.Errorf("listed job: %+v", j)
	}
	if !*jobs[1].IsRemote {
		t.Errorf("remote job not remote: %+v", jobs[1])
	}
	if err := a.Detail(context.Background(), "acme.fa.us2/CX_1", &j); err != nil {
		t.Fatalf("Detail: %v", err)
	}
	if j.Title != "Registered Nurse - Med/Surg (Nights)" || !strings.Contains(j.DescriptionText, "32-bed") ||
		!strings.Contains(j.DescriptionText, "Assess and monitor") || !strings.Contains(j.DescriptionText, "Ohio RN license") {
		t.Errorf("detailed job: %q %q", j.Title, j.DescriptionText)
	}
	if j.PostedAt == nil || !j.PostedAt.Equal(time.Date(2026, 10, 20, 13, 7, 44, 0, time.UTC)) {
		t.Errorf("posted: %v", j.PostedAt)
	}
	gone := jobs[1]
	if err := a.Detail(context.Background(), "acme.fa.us2/CX_1", &gone); err == nil {
		t.Error("a posting the site no longer has must fail its detail")
	}
}

func TestParseToken(t *testing.T) {
	if s, err := parseToken("jpmc.fa/CX_1001"); err != nil || s.host != "https://jpmc.fa.oraclecloud.com" || s.number != "CX_1001" {
		t.Errorf("parseToken = %+v, %v", s, err)
	}
	for _, bad := range []string{"jpmc.fa", "/CX", "jpmc.fa/", "https://x/CX"} {
		if _, err := parseToken(bad); err == nil {
			t.Errorf("parseToken(%q) should fail", bad)
		}
	}
}

// Requisition numbers count up in every tenant: the same number on two
// companies' sites is two postings, so their ExtIDs differ, and Detail
// still asks the site for its own number.
func TestExtIDsAreScopedToTheSite(t *testing.T) {
	a, _ := parseToken("acme.fa.us2/CX_1")
	b, _ := parseToken("beta.fa.us6/CX_2001")
	if a.extID("10104") == b.extID("10104") {
		t.Fatalf("two sites share ExtID %q", a.extID("10104"))
	}
	for _, s := range []site{a, b} {
		if got := requisition(s.extID("10104")); got != "10104" {
			t.Errorf("requisition(%q) = %q", s.extID("10104"), got)
		}
	}
	// An ExtID stored before they were scoped still names the requisition.
	if got := requisition("400067771"); got != "400067771" {
		t.Errorf("requisition of a bare number = %q", got)
	}
}

// TestListOfALargeOrBrokenBoardIsNotComplete: neither may close the
// postings it did not list (#432).
func TestListOfALargeOrBrokenBoardIsNotComplete(t *testing.T) {
	total, failFrom := 2500, 1<<30
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var site string
		var limit, offset int
		_, _ = fmt.Sscanf(strings.ReplaceAll(r.URL.Query().Get("finder"), ",", " "), "findReqs;siteNumber=%s limit=%d offset=%d", &site, &limit, &offset)
		if offset >= failFrom {
			http.Error(w, "no", http.StatusBadRequest)
			return
		}
		var reqs []string
		for i := offset; i < min(offset+limit, total); i++ {
			reqs = append(reqs, fmt.Sprintf(`{"Id":"%d","Title":"Nurse"}`, i+1))
		}
		fmt.Fprintf(w, `{"items":[{"TotalJobsCount":%d,"requisitionList":[%s]}]}`, total, strings.Join(reqs, ","))
	}))
	t.Cleanup(srv.Close)
	a := NewWithBaseURL(sources.NewHTTP("Wera/test"), srv.URL)
	ctx := context.Background()
	if jobs, err := a.List(ctx, "acme.fa/CX_1"); !errors.Is(err, sources.ErrTruncatedList) || len(jobs) != maxListed {
		t.Errorf("larger than the cap: %d jobs, %v", len(jobs), err)
	}
	if jobs, complete, err := a.ListNew(ctx, "acme.fa/CX_1", map[string]bool{}); err != nil || complete || len(jobs) != maxListed {
		t.Errorf("ListNew at the cap: %d jobs, complete %v, %v", len(jobs), complete, err)
	}
	total, failFrom = 1000, 400
	if jobs, err := a.List(ctx, "acme.fa/CX_1"); !errors.Is(err, sources.ErrPartialList) || len(jobs) != 400 {
		t.Errorf("page 3 failing: %d jobs, %v", len(jobs), err)
	}
	failFrom = 1 << 30
	if jobs, err := a.List(ctx, "acme.fa/CX_1"); err != nil || len(jobs) != 1000 {
		t.Errorf("whole board: %d jobs, %v", len(jobs), err)
	}
}
