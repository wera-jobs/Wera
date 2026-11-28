package api

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"
)

func TestExtRules(t *testing.T) {
	path := filepath.Join(t.TempDir(), "rules.json")
	if err := os.WriteFile(path, []byte(`{"version":1,"sites":[{"name":"Acme ATS","hosts":"acmeats\\.com$"}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	ts, _ := testServerWith(t, nil, func(s *Server) { s.ExtRulesPath = path })
	resp, err := http.Get(ts.URL + "/api/ext/rules")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var body [256]byte
	n, _ := resp.Body.Read(body[:])
	if resp.StatusCode != 200 || string(body[:n]) != `{"version":1,"sites":[{"name":"Acme ATS","hosts":"acmeats\\.com$"}]}` || resp.Header.Get("Cache-Control") == "" {
		t.Errorf("rules: %d %s", resp.StatusCode, body[:n])
	}
	// The repo's own file is valid JSON.
	raw, err := os.ReadFile("../../config/ext-rules.json")
	if err != nil {
		t.Fatal(err)
	}
	var c extRules
	if got := c.get("../../config/ext-rules.json"); string(got) != string(raw) {
		t.Errorf("config/ext-rules.json is not valid JSON")
	}
}
