package pipeline

import (
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"wera/internal/alerts"
	"wera/internal/store"
	"wera/internal/testutil"
)

// pushService is a fake browser push service: it counts messages and
// answers with status.
type pushService struct {
	mu     sync.Mutex
	got    int
	status int
}

func (p *pushService) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if r.Header.Get("Content-Encoding") == "aes128gcm" && r.Header.Get("Authorization") != "" {
		p.got++
	}
	w.WriteHeader(p.status)
}

func device(t *testing.T) (p256dh, auth string) {
	t.Helper()
	k, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	secret := make([]byte, 16)
	_, _ = rand.Read(secret)
	return base64.RawURLEncoding.EncodeToString(k.PublicKey().Bytes()), base64.RawURLEncoding.EncodeToString(secret)
}

func TestPusherSendsEachNewNoticeOnce(t *testing.T) {
	ctx := context.Background()
	pool := testutil.Pool(t)
	log := slog.New(slog.NewTextHandler(testWriter{t}, nil))
	pub, priv, err := alerts.NewVAPIDKeys()
	if err != nil {
		t.Fatal(err)
	}
	v, err := alerts.ParseVAPID(pub, priv, "https://example.com")
	if err != nil {
		t.Fatal(err)
	}
	push := NewPusher(v)

	svc := &pushService{status: http.StatusCreated}
	srv := httptest.NewTLSServer(svc)
	defer srv.Close()
	push.HTTP = srv.Client()

	me, other := testutil.User(t, pool, false), testutil.User(t, pool, false)
	p, a := device(t)
	if err := store.SavePushSubscription(ctx, pool, me.ID, store.PushSubscription{Endpoint: srv.URL + "/me", P256dh: p, Auth: a, Device: "phone"}); err != nil {
		t.Fatal(err)
	}
	notice := func(user int64, key string, at time.Time) {
		t.Helper()
		if _, err := pool.Exec(ctx, `INSERT INTO notifications (user_id, kind, key, title, body, created_at) VALUES ($1, 'reminder', $2, 'Interview tomorrow', 'SRE at Acme', $3)`, user, key, at); err != nil {
			t.Fatal(err)
		}
	}
	notice(me.ID, testutil.Unique("n"), time.Now())
	notice(me.ID, testutil.Unique("old"), time.Now().Add(-48*time.Hour)) // too old to send
	notice(other.ID, testutil.Unique("n"), time.Now())                   // no device

	sent, err := push.Send(ctx, pool, log)
	if err != nil || sent != 1 || svc.got != 1 {
		t.Fatalf("first send: sent %d, service got %d, err %v", sent, svc.got, err)
	}
	if sent, err := push.Send(ctx, pool, log); err != nil || sent != 0 || svc.got != 1 {
		t.Fatalf("a notice went out twice: sent %d, err %v", sent, err)
	}

	// A browser that dropped the subscription: the device is removed.
	svc.status = http.StatusGone
	notice(me.ID, testutil.Unique("n"), time.Now())
	if _, err := push.Send(ctx, pool, log); err != nil {
		t.Fatal(err)
	}
	subs, err := store.UserPushSubscriptions(ctx, pool, me.ID)
	if err != nil || len(subs) != 0 {
		t.Fatalf("expired device kept: %v %v", subs, err)
	}

	// No keys on the server: nothing is sent, nothing fails.
	if sent, err := (*Pusher)(nil).Send(ctx, pool, log); sent != 0 || err != nil {
		t.Fatalf("nil pusher: %d %v", sent, err)
	}
}

func TestNoticeURL(t *testing.T) {
	job := int64(7)
	for _, c := range []struct {
		n    store.PushNotice
		want string
	}{
		{store.PushNotice{Kind: "strong_matches", JobID: &job}, "/"},
		{store.PushNotice{Kind: "reminder", JobID: &job}, "/jobs?job=7"},
		{store.PushNotice{Kind: "followed_company"}, "/jobs"},
		{store.PushNotice{Kind: "posting_closed"}, "/tracker"},
	} {
		if got := noticeURL(c.n); got != c.want {
			t.Errorf("%s: %s, want %s", c.n.Kind, got, c.want)
		}
	}
}

type testWriter struct{ t *testing.T }

func (w testWriter) Write(p []byte) (int, error) { w.t.Log(string(p)); return len(p), nil }
