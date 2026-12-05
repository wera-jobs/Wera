package api

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"wera/internal/alerts"
)

func TestPushEndpoints(t *testing.T) {
	pub, priv, err := alerts.NewVAPIDKeys()
	if err != nil {
		t.Fatal(err)
	}
	v, err := alerts.ParseVAPID(pub, priv, "https://example.com")
	if err != nil {
		t.Fatal(err)
	}
	ts, _ := testServerWith(t, nil, func(s *Server) { s.Alerts = &alerts.Sender{VAPID: v} })

	do := func(method, path, body string) *http.Response {
		t.Helper()
		req, _ := http.NewRequest(method, ts.URL+path, strings.NewReader(body))
		resp, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { resp.Body.Close() })
		return resp
	}
	info := func() (out struct {
		Key  string `json:"vapid_public_key"`
		Subs []struct {
			Endpoint string `json:"endpoint"`
			Device   string `json:"device"`
		} `json:"subscriptions"`
	}) {
		t.Helper()
		_ = json.NewDecoder(do(http.MethodGet, "/api/push", "").Body).Decode(&out)
		return out
	}
	if got := info(); got.Key != v.Public || len(got.Subs) != 0 {
		t.Fatalf("before: %+v", got)
	}
	if r := do(http.MethodPost, "/api/push/subscribe", `{"endpoint":"http://insecure.example/x","keys":{"p256dh":"a","auth":"b"}}`); r.StatusCode != http.StatusBadRequest {
		t.Errorf("non-https endpoint: %d", r.StatusCode)
	}
	sub := `{"endpoint":"https://push.example/` + t.Name() + `","keys":{"p256dh":"pk","auth":"ak"},"device":"Pixel"}`
	if r := do(http.MethodPost, "/api/push/subscribe", sub); r.StatusCode != http.StatusNoContent {
		t.Fatalf("subscribe: %d", r.StatusCode)
	}
	if got := info(); len(got.Subs) != 1 || got.Subs[0].Device != "Pixel" {
		t.Fatalf("after subscribe: %+v", got)
	}
	if r := do(http.MethodDelete, "/api/push/subscribe", `{"endpoint":"https://push.example/`+t.Name()+`"}`); r.StatusCode != http.StatusNoContent {
		t.Fatalf("unsubscribe: %d", r.StatusCode)
	}
	if got := info(); len(got.Subs) != 0 {
		t.Fatalf("after unsubscribe: %+v", got)
	}
}

func TestPushSubscribeWithoutKeys(t *testing.T) {
	ts, _ := testServer(t, nil)
	req, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/push/subscribe", strings.NewReader(`{"endpoint":"https://push.example/x","keys":{"p256dh":"a","auth":"b"}}`))
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("got %d, want 409 when push is not set up", resp.StatusCode)
	}
}
