package api

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"wera/internal/auth"
	"wera/internal/config"
	"wera/internal/store"
)

// A second factor for admins (#365). An admin's browser session must have
// had a code from their authenticator app entered within adminMFAFor
// before it reaches admin routes. The first time, the console sets the
// app up: POST /api/admin/mfa/setup gives a secret and its otpauth
// address, and POST /api/admin/mfa/enable confirms it with a code. After
// that, POST /api/admin/mfa/verify takes a code. A lost phone is reset
// with `wera users mfa-reset --email ...` on the server.

// adminMFAFor is how long one code keeps a session in.
const adminMFAFor = 12 * time.Hour

// adminSettings is the admin exposure in force; tests leave Server.Admin
// nil and get the routes without a second factor.
func (s *Server) adminSettings() config.Admin {
	if s.Admin != nil {
		return *s.Admin
	}
	return config.Admin{Routes: true}
}

// adminMFAOK reports whether the request's session may use admin routes
// now. When it may not, it has answered: 403 with "mfa" set to "enroll"
// (no authenticator yet) or "verify" (enter a code).
func (s *Server) adminMFAOK(w http.ResponseWriter, r *http.Request) bool {
	if !s.adminSettings().MFA || strings.HasPrefix(r.URL.Path, "/api/admin/mfa") {
		return true
	}
	u := currentUser(r)
	at, err := store.SessionMFAAt(r.Context(), s.Pool, sessionHash(r))
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		s.Log.Error("session mfa lookup failed", "err", err)
		s.writeError(w, http.StatusInternalServerError, "session lookup failed")
		return false
	}
	if at != nil && time.Since(*at) < adminMFAFor {
		return true
	}
	t, err := store.UserTOTP(r.Context(), s.Pool, u.ID)
	if err != nil {
		s.Log.Error("totp lookup failed", "err", err)
		s.writeError(w, http.StatusInternalServerError, "lookup failed")
		return false
	}
	step := "verify"
	msg := "Enter the code from your authenticator app."
	if t.Secret == "" {
		step, msg = "enroll", "Set up an authenticator app to use the admin console."
	}
	s.writeJSON(w, http.StatusForbidden, map[string]string{"error": msg, "mfa": step})
	return false
}

// adminMFAStatus is GET /api/admin/mfa.
func (s *Server) adminMFAStatus(w http.ResponseWriter, r *http.Request) {
	t, err := store.UserTOTP(r.Context(), s.Pool, currentUser(r).ID)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, "lookup failed")
		return
	}
	at, _ := store.SessionMFAAt(r.Context(), s.Pool, sessionHash(r))
	verified := !s.adminSettings().MFA || (at != nil && time.Since(*at) < adminMFAFor)
	s.writeJSON(w, http.StatusOK, map[string]any{"required": s.adminSettings().MFA, "enrolled": t.Secret != "", "verified": verified})
}

// adminMFASetup is POST /api/admin/mfa/setup: a new secret to scan. With
// an authenticator already set up, only a session that entered a code
// may replace it.
func (s *Server) adminMFASetup(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r)
	t, err := store.UserTOTP(r.Context(), s.Pool, u.ID)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, "lookup failed")
		return
	}
	if t.Secret != "" {
		if at, _ := store.SessionMFAAt(r.Context(), s.Pool, sessionHash(r)); at == nil || time.Since(*at) >= adminMFAFor {
			s.writeJSON(w, http.StatusForbidden, map[string]string{"error": "Enter a code from your current authenticator first.", "mfa": "verify"})
			return
		}
	}
	secret, err := auth.NewTOTPSecret()
	if err == nil {
		err = store.SetTOTPPending(r.Context(), s.Pool, u.ID, secret)
	}
	if err != nil {
		s.Log.Error("totp setup failed", "err", err)
		s.writeError(w, http.StatusInternalServerError, "could not start the setup")
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]string{"secret": secret, "uri": auth.TOTPURI(secret, "Wera Admin", u.Email)})
}

// adminMFAEnable is POST /api/admin/mfa/enable {code}: confirms the
// secret being set up, and counts as entering a code.
func (s *Server) adminMFAEnable(w http.ResponseWriter, r *http.Request) { s.adminMFACode(w, r, true) }

// adminMFAVerify is POST /api/admin/mfa/verify {code}.
func (s *Server) adminMFAVerify(w http.ResponseWriter, r *http.Request) { s.adminMFACode(w, r, false) }

func (s *Server) adminMFACode(w http.ResponseWriter, r *http.Request, confirm bool) {
	u := currentUser(r)
	if !s.mfaLimit.Allow(strconv.FormatInt(u.ID, 10)) {
		s.writeError(w, http.StatusTooManyRequests, "too many codes tried; wait 15 minutes")
		return
	}
	var in struct {
		Code string `json:"code"`
	}
	if err := decodeJSON(r, &in); err != nil {
		s.writeError(w, http.StatusBadRequest, "bad JSON body")
		return
	}
	t, err := store.UserTOTP(r.Context(), s.Pool, u.ID)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, "lookup failed")
		return
	}
	secret := t.Secret
	if confirm {
		secret = t.Pending
	}
	if secret == "" {
		s.writeError(w, http.StatusBadRequest, "no authenticator is being set up")
		return
	}
	step, ok := auth.VerifyTOTP(secret, in.Code, time.Now(), t.LastStep)
	if ok {
		ok, err = store.UseTOTPStep(r.Context(), s.Pool, u.ID, step, confirm)
	}
	if err == nil && ok {
		err = store.MarkSessionMFA(r.Context(), s.Pool, sessionHash(r))
	}
	if err != nil {
		s.Log.Error("totp check failed", "err", err)
		s.writeError(w, http.StatusInternalServerError, "could not check the code")
		return
	}
	if !ok {
		s.Log.Warn("admin code refused", "user_id", u.ID, "ip", s.clientIP(r))
		s.writeError(w, http.StatusUnauthorized, "that code is not right; codes change every 30 seconds")
		return
	}
	action := "mfa.verify"
	if confirm {
		action = "mfa.enable"
	}
	s.audit(r, action, "user:"+strconv.FormatInt(u.ID, 10), map[string]string{"ip": s.clientIP(r)})
	s.writeJSON(w, http.StatusOK, map[string]bool{"verified": true})
}
