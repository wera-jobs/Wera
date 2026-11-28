package profile

import (
	"reflect"
	"testing"
)

func TestUnsupportedTerms(t *testing.T) {
	data := "Data engineer. Built pipelines on AWS (S3, Lambda) with Python and PostgreSQL. CI/CD with GitHub Actions."
	cases := []struct {
		q    string
		want []string
	}{
		{"Please elaborate on your experience building software in AWS (with Terraform).", []string{"Terraform"}},
		{"Describe a project where you used Kubernetes and Node.js in production.", []string{"Kubernetes", "Node.js"}},
		{"Do you hold a SOC2 or CISSP certification?", []string{"SOC2", "CISSP"}},
		{"Tell us about your experience with Python and PostgreSQL.", nil},
		{"Why do you want to work at Ramp as a Data Engineer?", nil},
		{"What excites you about this role?", nil},
		{"How have you used CI/CD?", nil},
	}
	for _, c := range cases {
		if got := UnsupportedTerms(c.q, data, "Ramp", "Data Engineer"); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%q: got %v, want %v", c.q, got, c.want)
		}
	}
}

func TestClaimedTerms(t *testing.T) {
	un := []string{"Terraform", "Kubernetes"}
	if got := ClaimedTerms("I provision the supporting resources with Terraform on AWS.", un); !reflect.DeepEqual(got, []string{"Terraform"}) {
		t.Errorf("claimed: %v", got)
	}
	if got := ClaimedTerms("I built pipelines on AWS with Python and Lambda.", un); got != nil {
		t.Errorf("nothing claimed: %v", got)
	}
	// Saying the skills carry over is not a claim.
	if got := ClaimedTerms("My cloud work is on AWS. The underlying skills carry over directly to Kubernetes.", un); got != nil {
		t.Errorf("carries over: %v", got)
	}
	// Naming the gap is not a claim.
	if got := ClaimedTerms("I deploy pipelines on AWS with Lambda and S3. I have not used Terraform yet, and I'm keen to learn Kubernetes.", un); got != nil {
		t.Errorf("gap named: %v", got)
	}
}
