package api

import "testing"

func TestPublicJobURL(t *testing.T) {
	for raw, want := range map[string]bool{
		"https://boards.greenhouse.io/acme/jobs/1": true,
		"http://careers.example.com/job/2":         true,
		"https://careers.example.com:443/job/2":    true,
		"https://8.8.8.8/jobs/1":                   true,
		"http://127.0.0.1:8765/careers/job/101":    false,
		"http://127.0.0.1/job":                     false,
		"http://localhost/job":                     false,
		"http://jobs.localhost/job":                false,
		"http://10.0.0.5/hr/form":                  false,
		"http://192.168.1.10/jobs":                 false,
		"http://172.16.4.4/jobs":                   false,
		"http://169.254.169.254/latest":            false,
		"http://100.100.1.1/jobs":                  false,
		"http://[::1]/jobs":                        false,
		"http://[fd00::1]/jobs":                    false,
		"http://[::ffff:127.0.0.1]/jobs":           false,
		"http://0.0.0.0/jobs":                      false,
		"http://intranet/jobs":                     false,
		"http://hr.corp.local/jobs":                false,
		"https://wiki.example.internal/jobs":       false,
		"https://careers.example.com:8443/job":     false,
		"https://user:pw@careers.example.com/job":  false,
		"ftp://careers.example.com/job":            false,
		"https:///job":                             false,
	} {
		if got := publicJobURL(raw); got != want {
			t.Errorf("publicJobURL(%q) = %v, want %v", raw, got, want)
		}
	}
}

func TestPrivateJobURLsAllowedForTestServers(t *testing.T) {
	t.Setenv("WERA_ALLOW_PRIVATE_JOB_URLS", "1")
	if !publicJobURL("http://127.0.0.1:41234/posting") {
		t.Fatal("a test server should take jobs from 127.0.0.1")
	}
	if publicJobURL("file:///etc/passwd") || publicJobURL("http://user:pw@127.0.0.1/") {
		t.Fatal("only plain http(s) addresses even then")
	}
}
