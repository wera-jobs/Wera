package store

import "testing"

func TestNormalizeJobURL(t *testing.T) {
	for in, want := range map[string]string{
		"https://Boards.Greenhouse.io/acme/jobs/123/?utm_source=x&gh_src=y#apply":                          "https://boards.greenhouse.io/acme/jobs/123",
		"https://jobs.lever.co/acme/abc?lever-source=LinkedIn":                                             "https://jobs.lever.co/acme/abc",
		"https://www.linkedin.com/jobs/search/?currentJobId=4123456789&keywords=software&origin=JOBS_HOME": "https://www.linkedin.com/jobs/view/4123456789",
		"https://www.linkedin.com/jobs/collections/recommended/?currentJobId=4123456789":                   "https://www.linkedin.com/jobs/view/4123456789",
		"https://linkedin.com/jobs/view/software-engineer-4123456789/?refId=abc&trackingId=xyz":            "https://www.linkedin.com/jobs/view/4123456789",
		"https://www.indeed.com/viewjob?jk=dc4cc572cdce2815&from=serp&vjs=3":                               "https://www.indeed.com/viewjob?jk=dc4cc572cdce2815",
		"https://www.indeed.com/jobs?q=data+analyst&l=Dallas&vjk=DC4CC572CDCE2815":                         "https://www.indeed.com/viewjob?jk=dc4cc572cdce2815",
		"https://uk.indeed.com/viewjob?jk=dc4cc572cdce2815&tk=abc":                                         "https://uk.indeed.com/viewjob?jk=dc4cc572cdce2815",
		"https://www.indeed.com/jobs?q=data+analyst":                                                       "https://www.indeed.com/jobs?q=data+analyst",
		"https://example.com/careers?id=42":                                                                "https://example.com/careers?id=42",
		"  not a url ":                                                                                     "not a url", //nolint:gocritic // surrounding spaces are what is tested
	} {
		if got := NormalizeJobURL(in); got != want {
			t.Errorf("NormalizeJobURL(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestApplicantValidate(t *testing.T) {
	if err := (&Applicant{NeedsSponsorship: "maybe"}).Validate(); err == nil {
		t.Error("yes/no answers must be yes or no")
	}
	if err := (&Applicant{Phone: string(make([]byte, 301))}).Validate(); err == nil {
		t.Error("long values must be refused")
	}
	if err := (&Applicant{NeedsSponsorship: "yes", City: "Austin"}).Validate(); err != nil {
		t.Error(err)
	}
	for _, bad := range []Applicant{{Over18: "sure"}, {WillingToTravel: "often"}, {WorkPreference: "beach"}, {Transgender: "maybe"}} {
		if err := bad.Validate(); err == nil {
			t.Errorf("%+v: want an error", bad)
		}
	}
	if err := (&Applicant{Over18: "yes", WorkPreference: "hybrid", Transgender: "decline", SexualOrientation: "Heterosexual"}).Validate(); err != nil {
		t.Error(err)
	}
}
