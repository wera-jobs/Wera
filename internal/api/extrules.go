package api

import (
	"encoding/json"
	"net/http"
	"os"
	"sync"
	"time"
)

// ExtRulesPath is the extension's remote site rules (config/ext-rules.json,
// mounted read-only into the container, so an edit needs no deploy).
const ExtRulesPath = "config/ext-rules.json"

// extRules caches the file for a minute and keeps the last good copy when
// an edit breaks the JSON.
type extRules struct {
	mu   sync.Mutex
	at   time.Time
	body []byte
}

func (c *extRules) get(path string) []byte {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.body != nil && time.Since(c.at) < time.Minute {
		return c.body
	}
	raw, err := os.ReadFile(path) //nolint:gosec // a fixed path in the app's own config folder
	if err == nil && json.Valid(raw) {
		c.body, c.at = raw, time.Now()
	} else if c.body == nil {
		c.body, c.at = []byte(`{"version":1}`), time.Now()
	}
	return c.body
}

// extRulesHandler is GET /api/ext/rules: the extension's site rules as data
// (sites, field aliases, Next selectors, feature switches), so a broken
// selector is fixed for every install within an hour, without a store
// release. Public: the rules hold no user data.
func (s *Server) extRulesHandler(w http.ResponseWriter, _ *http.Request) {
	path := s.ExtRulesPath
	if path == "" {
		path = ExtRulesPath
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "public, max-age=300")
	_, _ = w.Write(s.extRules.get(path))
}
