package api

import (
	"net/http"
	"slices"
	"strings"

	"wera/internal/alerts"
	"wera/internal/normalize"
)

// adminAlerts is GET /api/admin/alerts: open problems and the week's closed ones.
func (s *Server) adminAlerts(w http.ResponseWriter, r *http.Request) {
	open, recent, err := alerts.List(r.Context(), s.Pool)
	if err != nil {
		s.Log.Error("alerts failed", "err", err)
		s.writeError(w, http.StatusInternalServerError, "query failed")
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"open": open, "recent": recent})
}

// adminPush is GET /api/admin/push: how alerts go out, and this admin's devices.
func (s *Server) adminPush(w http.ResponseWriter, r *http.Request) {
	subs, err := alerts.Subscriptions(r.Context(), s.Pool, currentUser(r).ID)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, "query failed")
		return
	}
	key := ""
	if s.Alerts != nil && s.Alerts.VAPID != nil {
		key = s.Alerts.VAPID.Public
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"vapid_public_key": key, "channels": s.Alerts.Channels(), "subscriptions": subs})
}

var alertLevels = []string{alerts.Urgent, alerts.Normal, "summary"}

// adminPushSubscribe is POST /api/admin/push/subscribe with a browser's
// PushSubscription JSON plus the levels wanted and a device name.
func (s *Server) adminPushSubscribe(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Endpoint string `json:"endpoint"`
		Keys     struct {
			P256dh string `json:"p256dh"`
			Auth   string `json:"auth"`
		} `json:"keys"`
		Levels []string `json:"levels"`
		Device string   `json:"device"`
	}
	if err := decodeJSON(r, &in); err != nil {
		s.writeError(w, http.StatusBadRequest, "bad JSON body")
		return
	}
	if !strings.HasPrefix(in.Endpoint, "https://") || len(in.Endpoint) > 2000 || in.Keys.P256dh == "" || in.Keys.Auth == "" {
		s.writeError(w, http.StatusBadRequest, "not a push subscription")
		return
	}
	if in.Levels == nil {
		in.Levels = alertLevels
	}
	for _, l := range in.Levels {
		if !slices.Contains(alertLevels, l) {
			s.writeError(w, http.StatusBadRequest, "levels are urgent, normal and summary")
			return
		}
	}
	in.Device = normalize.Clip(in.Device, 80)
	sub := alerts.Subscription{Endpoint: in.Endpoint, P256dh: in.Keys.P256dh, Auth: in.Keys.Auth, Levels: in.Levels, Device: in.Device}
	if err := alerts.Subscribe(r.Context(), s.Pool, currentUser(r).ID, sub); err != nil {
		s.Log.Error("push subscribe failed", "err", err)
		s.writeError(w, http.StatusInternalServerError, "could not save the subscription")
		return
	}
	s.audit(r, "push.subscribe", in.Device, map[string]any{"levels": in.Levels})
	w.WriteHeader(http.StatusNoContent)
}

// adminPushUnsubscribe is DELETE /api/admin/push/subscribe {endpoint}.
func (s *Server) adminPushUnsubscribe(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Endpoint string `json:"endpoint"`
	}
	if err := decodeJSON(r, &in); err != nil || in.Endpoint == "" {
		s.writeError(w, http.StatusBadRequest, "bad JSON body")
		return
	}
	if err := alerts.Unsubscribe(r.Context(), s.Pool, currentUser(r).ID, in.Endpoint); err != nil {
		s.writeError(w, http.StatusInternalServerError, "could not remove the subscription")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// adminPushTest is POST /api/admin/push/test: a test message to this
// admin's devices (and the ntfy topic).
func (s *Server) adminPushTest(w http.ResponseWriter, r *http.Request) {
	if len(s.Alerts.Channels()) == 0 {
		s.writeError(w, http.StatusConflict, "no alert channel is set up on the server (VAPID keys or NTFY_URL)")
		return
	}
	n, err := s.Alerts.Send(r.Context(), alerts.Message{Level: alerts.Normal, Title: "Test alert from Wera", Body: "Alerts reach this device.", Link: "/alerts", Tag: "test"}, currentUser(r).ID)
	if err != nil {
		s.Log.Warn("test alert failed", "err", err)
	}
	if n == 0 {
		msg := "no device took the test"
		if err != nil {
			msg += ": " + err.Error()
		}
		s.writeError(w, http.StatusBadGateway, msg)
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]int{"sent": n})
}
