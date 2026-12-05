package api

import (
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"wera/internal/alerts"
)

// An admin subscribes a device, the test alert reaches it encrypted and
// signed, and a push service saying the subscription is gone removes it.
func TestAdminPushSubscribeAndTest(t *testing.T) {
	var got atomic.Int32
	var gone atomic.Bool
	push := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.Header.Get("Authorization"), "vapid t=") || r.Header.Get("Content-Encoding") != "aes128gcm" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if gone.Load() {
			w.WriteHeader(http.StatusGone)
			return
		}
		got.Add(1)
		w.WriteHeader(http.StatusCreated)
	}))
	t.Cleanup(push.Close)
	pub, priv, err := alerts.NewVAPIDKeys()
	if err != nil {
		t.Fatal(err)
	}
	v, err := alerts.ParseVAPID(pub, priv, "https://www.example.com")
	if err != nil {
		t.Fatal(err)
	}
	ts, pool := testServerWith(t, nil, func(s *Server) {
		s.Alerts = &alerts.Sender{Pool: s.Pool, Log: slog.New(slog.NewTextHandler(io.Discard, nil)), HTTP: push.Client(), VAPID: v}
	})
	pool.Exec(context.Background(), `UPDATE users SET is_admin = true WHERE id = $1`, testUserID)

	if code, body := do(t, client, http.MethodGet, ts.URL+"/api/admin/push", ""); code != 200 || !strings.Contains(body, pub) {
		t.Fatalf("push info: %d %s", code, body)
	}
	if code, _ := do(t, client, http.MethodPost, ts.URL+"/api/admin/push/test", ""); code != 502 {
		t.Errorf("test with no device: want 502, got %d", code)
	}
	ua, _ := ecdh.P256().GenerateKey(rand.Reader)
	secret := make([]byte, 16)
	rand.Read(secret)
	endpoint := push.URL + "/send/abc"
	sub := fmt.Sprintf(`{"endpoint":%q,"keys":{"p256dh":%q,"auth":%q},"levels":["urgent"],"device":"Pixel"}`, endpoint,
		base64.RawURLEncoding.EncodeToString(ua.PublicKey().Bytes()), base64.RawURLEncoding.EncodeToString(secret))
	if code, body := do(t, client, http.MethodPost, ts.URL+"/api/admin/push/subscribe", sub); code != 204 {
		t.Fatalf("subscribe: %d %s", code, body)
	}
	if code, _ := do(t, client, http.MethodPost, ts.URL+"/api/admin/push/subscribe", `{"endpoint":"http://x","keys":{"p256dh":"a","auth":"b"}}`); code != 400 {
		t.Errorf("http endpoint: want 400, got %d", code)
	}
	if code, body := do(t, client, http.MethodPost, ts.URL+"/api/admin/push/test", ""); code != 200 || got.Load() != 1 {
		t.Fatalf("test: %d %s, pushes %d", code, body, got.Load())
	}
	gone.Store(true)
	do(t, client, http.MethodPost, ts.URL+"/api/admin/push/test", "")
	var n int
	pool.QueryRow(context.Background(), `SELECT count(*) FROM admin_push_subscriptions WHERE endpoint = $1`, endpoint).Scan(&n)
	if n != 0 {
		t.Error("a gone subscription was kept")
	}
	if code, body := do(t, client, http.MethodGet, ts.URL+"/api/admin/alerts", ""); code != 200 || !strings.Contains(body, `"open":`) {
		t.Errorf("alerts: %d %s", code, body)
	}
	if code, body := do(t, client, http.MethodGet, ts.URL+"/api/admin/overview", ""); code != 200 || !strings.Contains(body, `"alerts":`) {
		t.Errorf("overview: %d %s", code, body)
	}
}
