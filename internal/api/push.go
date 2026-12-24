package api

import (
	"net/http"
	"strings"

	"wera/internal/normalize"
	"wera/internal/store"
)

// pushInfo is GET /api/push: the server's Web Push key (empty when push
// is not set up) and the user's devices.
func (s *Server) pushInfo(w http.ResponseWriter, r *http.Request) {
	subs, err := store.UserPushSubscriptions(r.Context(), s.Pool, currentUser(r).ID)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, "query failed")
		return
	}
	if subs == nil {
		subs = []store.PushSubscription{}
	}
	key := ""
	if s.Alerts != nil && s.Alerts.VAPID != nil {
		key = s.Alerts.VAPID.Public
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"vapid_public_key": key, "subscriptions": subs})
}

// pushSubscribe is POST /api/push/subscribe with a browser's
// PushSubscription JSON and a device name.
func (s *Server) pushSubscribe(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Endpoint string `json:"endpoint"`
		Keys     struct {
			P256dh string `json:"p256dh"`
			Auth   string `json:"auth"`
		} `json:"keys"`
		Device string `json:"device"`
	}
	if err := decodeJSON(r, &in); err != nil {
		s.writeError(w, http.StatusBadRequest, "bad JSON body")
		return
	}
	if s.Alerts == nil || s.Alerts.VAPID == nil {
		s.writeError(w, http.StatusConflict, "notifications are not set up on this server")
		return
	}
	if !strings.HasPrefix(in.Endpoint, "https://") || len(in.Endpoint) > 2000 || in.Keys.P256dh == "" || in.Keys.Auth == "" ||
		len(in.Keys.P256dh) > 200 || len(in.Keys.Auth) > 100 {
		s.writeError(w, http.StatusBadRequest, "not a push subscription")
		return
	}
	in.Device = normalize.Clip(in.Device, 80)
	sub := store.PushSubscription{Endpoint: in.Endpoint, P256dh: in.Keys.P256dh, Auth: in.Keys.Auth, Device: in.Device}
	if err := store.SavePushSubscription(r.Context(), s.Pool, currentUser(r).ID, sub); err != nil {
		s.Log.Error("push subscribe failed", "err", err)
		s.writeError(w, http.StatusInternalServerError, "could not save the subscription")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// pushUnsubscribe is DELETE /api/push/subscribe {endpoint}.
func (s *Server) pushUnsubscribe(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Endpoint string `json:"endpoint"`
	}
	if err := decodeJSON(r, &in); err != nil || in.Endpoint == "" {
		s.writeError(w, http.StatusBadRequest, "bad JSON body")
		return
	}
	if err := store.DeletePushSubscription(r.Context(), s.Pool, currentUser(r).ID, in.Endpoint); err != nil {
		s.writeError(w, http.StatusInternalServerError, "could not remove the subscription")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
