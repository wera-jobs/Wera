package api

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"wera/internal/store"
)

type autofillCounts struct {
	JobID     int64  `json:"job_id"`
	Host      string `json:"host"`
	Filled    int    `json:"filled"`
	Suggested int    `json:"suggested"`
	// What was attached, when the extension says (older versions don't).
	Resume *struct {
		Kind string `json:"kind"`
		Name string `json:"name"`
	} `json:"resume"`
	Letter bool `json:"letter"`
}

func (c *autofillCounts) valid() bool {
	if c.Resume != nil && (!store.ResumeKinds[c.Resume.Kind] || len(c.Resume.Name) > 200) {
		return false
	}
	return c.Filled >= 0 && c.Filled <= 500 && c.Suggested >= 0 && c.Suggested <= 500
}

func (c *autofillCounts) files() store.RunFiles {
	f := store.RunFiles{Letter: c.Letter}
	if c.Resume != nil {
		f.ResumeKind, f.ResumeName = c.Resume.Kind, strings.TrimSpace(c.Resume.Name)
	}
	return f
}

// startAutofillRun is POST /api/ext/autofill-runs: the extension filled
// the first page of an application.
func (s *Server) startAutofillRun(w http.ResponseWriter, r *http.Request) {
	var in autofillCounts
	if err := decodeJSON(r, &in); err != nil || !in.valid() {
		s.writeError(w, http.StatusBadRequest, "bad JSON body")
		return
	}
	in.Host = strings.ToLower(strings.TrimSpace(in.Host))
	if in.Host == "" || len(in.Host) > 255 || strings.ContainsAny(in.Host, "/ ") {
		s.writeError(w, http.StatusBadRequest, "host must be a site name")
		return
	}
	var job *int64
	if in.JobID > 0 {
		job = &in.JobID
	}
	run, err := store.StartAutofillRun(r.Context(), s.Pool, currentUser(r).ID, job, in.Host, in.Filled, in.Suggested, in.files())
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, "save failed")
		return
	}
	s.writeJSON(w, http.StatusCreated, run)
}

// addAutofillPage is POST /api/ext/autofill-runs/{id}/pages: one more page filled.
func (s *Server) addAutofillPage(w http.ResponseWriter, r *http.Request) {
	id, ok := s.pathID(w, r, "id", "run")
	if !ok {
		return
	}
	var in autofillCounts
	if err := decodeJSON(r, &in); err != nil || !in.valid() {
		s.writeError(w, http.StatusBadRequest, "bad JSON body")
		return
	}
	run, err := store.AddAutofillPage(r.Context(), s.Pool, currentUser(r).ID, id, in.Filled, in.Suggested, in.files())
	if errors.Is(err, pgx.ErrNoRows) {
		s.writeError(w, http.StatusNotFound, "no such run")
		return
	} else if err != nil {
		s.writeError(w, http.StatusInternalServerError, "save failed")
		return
	}
	s.writeJSON(w, http.StatusOK, run)
}

// listAutofillRuns is GET /api/autofill-runs[?job_id=]: what the extension filled.
func (s *Server) listAutofillRuns(w http.ResponseWriter, r *http.Request) {
	var job *int64
	if v := r.URL.Query().Get("job_id"); v != "" {
		id, err := strconv.ParseInt(v, 10, 64)
		if err != nil || id <= 0 {
			s.writeError(w, http.StatusBadRequest, "bad job id")
			return
		}
		job = &id
	}
	runs, err := store.ListAutofillRuns(r.Context(), s.Pool, currentUser(r).ID, job)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, "query failed")
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"runs": runs})
}

// maxFieldStats bounds one page's report.
const maxFieldStats = 200

// addAutofillFields is POST /api/ext/autofill-runs/{id}/fields
// {"system": "Workday", "fields": [{"purpose", "kind", "filled", "changed"}]}:
// how a page's fields fared, for the admin app's autofill quality. Purposes
// only; no value is sent.
func (s *Server) addAutofillFields(w http.ResponseWriter, r *http.Request) {
	id, ok := s.pathID(w, r, "id", "run")
	if !ok {
		return
	}
	var in struct {
		System string            `json:"system"`
		Fields []store.FieldStat `json:"fields"`
	}
	if err := decodeJSON(r, &in); err != nil || len(in.Fields) > maxFieldStats {
		s.writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	system := strings.TrimSpace(in.System)
	if system == "" || len(system) > 40 {
		system = "other"
	}
	fields := in.Fields[:0]
	for _, f := range in.Fields {
		if f.Purpose != "" && len(f.Purpose) <= 40 && len(f.Kind) <= 20 {
			fields = append(fields, f)
		}
	}
	found, err := store.AddAutofillFieldStats(r.Context(), s.Pool, currentUser(r).ID, id, system, fields)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, "save failed")
		return
	}
	if !found {
		s.writeError(w, http.StatusNotFound, "run not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// adminAutofillQuality is GET /api/admin/autofill-quality?days=30: accuracy
// (filled fields the person left as Wera filled them) and coverage by
// system and purpose, worst first.
func (s *Server) adminAutofillQuality(w http.ResponseWriter, r *http.Request) {
	days, _ := strconv.Atoi(r.URL.Query().Get("days"))
	if days <= 0 || days > 365 {
		days = 30
	}
	rows, err := store.AutofillQuality(r.Context(), s.Pool, time.Now().AddDate(0, 0, -days))
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, "query failed")
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"days": days, "rows": rows})
}

// adminLiveTests is GET /api/admin/live-tests?days=14: the extension's
// nightly live test by system, and the systems that dropped 10 points.
func (s *Server) adminLiveTests(w http.ResponseWriter, r *http.Request) {
	days, _ := strconv.Atoi(r.URL.Query().Get("days"))
	if days <= 0 || days > 90 {
		days = 14
	}
	rows, drops, err := store.LiveTests(r.Context(), s.Pool, days)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, "query failed")
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"days": days, "results": rows, "drops": drops})
}
