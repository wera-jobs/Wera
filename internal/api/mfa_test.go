package api

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"wera/internal/auth"
	"wera/internal/config"
)

// An admin session needs an authenticator code before admin routes: the
// first time it sets one up, later it enters a code. A code works once,
// and the public instance has no admin routes at all (#365).
func TestAdminSecondFactor(t *testing.T) {
	ts, pool := testServerWith(t, nil, func(s *Server) { s.Admin = &config.Admin{Routes: true, MFA: true} })
	ctx := context.Background()
	overview := ts.URL + "/api/admin/overview"

	code, body := do(t, client, http.MethodGet, overview, "")
	if code != 403 || !strings.Contains(body, `"mfa":"enroll"`) {
		t.Fatalf("before setup: %d %s", code, body)
	}
	code, body = do(t, client, http.MethodPost, ts.URL+"/api/admin/mfa/setup", "")
	var setup struct{ Secret, URI string }
	if code != 200 || json.Unmarshal([]byte(body), &setup) != nil || setup.Secret == "" || !strings.HasPrefix(setup.URI, "otpauth://totp/") {
		t.Fatalf("setup: %d %s", code, body)
	}
	if code, _ := do(t, client, http.MethodPost, ts.URL+"/api/admin/mfa/enable", `{"code":"000000"}`); code != 400 {
		t.Errorf("wrong code: want 400, got %d", code)
	}
	now := time.Now()
	good, _ := auth.TOTPCode(setup.Secret, auth.TOTPStep(now))
	if code, body := do(t, client, http.MethodPost, ts.URL+"/api/admin/mfa/enable", fmt.Sprintf(`{"code":%q}`, good)); code != 200 {
		t.Fatalf("enable: %d %s", code, body)
	}
	if code, _ := do(t, client, http.MethodGet, overview, ""); code != 200 {
		t.Errorf("after setup: want 200, got %d", code)
	}

	// A new session must enter a code, and the same code again is refused.
	pool.Exec(ctx, `UPDATE sessions SET mfa_at = NULL WHERE user_id = $1`, testUserID)
	if code, body := do(t, client, http.MethodGet, overview, ""); code != 403 || !strings.Contains(body, `"mfa":"verify"`) {
		t.Errorf("new session: %d %s", code, body)
	}
	if code, _ := do(t, client, http.MethodPost, ts.URL+"/api/admin/mfa/verify", fmt.Sprintf(`{"code":%q}`, good)); code != 400 {
		t.Errorf("a used code: want 400, got %d", code)
	}
	next, _ := auth.TOTPCode(setup.Secret, auth.TOTPStep(now)+1)
	if code, _ := do(t, client, http.MethodPost, ts.URL+"/api/admin/mfa/verify", fmt.Sprintf(`{"code":%q}`, next)); code != 200 {
		t.Errorf("verify: want 200, got %d", code)
	}
	if code, _ := do(t, client, http.MethodGet, overview, ""); code != 200 {
		t.Errorf("after verify: want 200, got %d", code)
	}
}

func TestPublicInstanceHasNoAdminRoutes(t *testing.T) {
	ts, _ := testServerWith(t, nil, func(s *Server) { s.Admin = &config.Admin{Routes: false, MFA: true} })
	if code, _ := do(t, client, http.MethodGet, ts.URL+"/api/admin/overview", ""); code != 404 {
		t.Errorf("admin route on the public instance: want 404, got %d", code)
	}
	if code, _ := do(t, client, http.MethodGet, ts.URL+"/api/auth/me", ""); code != 200 {
		t.Errorf("user routes: want 200, got %d", code)
	}
}

// Requests for the admin's public host need a Cloudflare Access token
// signed by the team for the application; other hosts are untouched.
func TestAdminHostNeedsAccess(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	certs := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintf(w, `{"keys":[{"kid":"k1","kty":"RSA","n":%q,"e":%q}]}`,
			base64.RawURLEncoding.EncodeToString(key.N.Bytes()), base64.RawURLEncoding.EncodeToString(big.NewInt(int64(key.E)).Bytes()))
	}))
	t.Cleanup(certs.Close)
	team, aud := "wera.cloudflareaccess.com", "app-aud"
	sign := func(claims map[string]any) string {
		h, _ := json.Marshal(map[string]string{"alg": "RS256", "kid": "k1"})
		c, _ := json.Marshal(claims)
		in := base64.RawURLEncoding.EncodeToString(h) + "." + base64.RawURLEncoding.EncodeToString(c)
		sum := sha256.Sum256([]byte(in))
		sig, _ := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, sum[:])
		return in + "." + base64.RawURLEncoding.EncodeToString(sig)
	}
	ts, _ := testServerWith(t, nil, func(s *Server) {
		s.Admin = &config.Admin{Routes: true, PublicHost: "admin.example.com", AccessTeam: team, AccessAUD: aud}
		s.access.certsURL = certs.URL
	})
	get := func(host, token string) int {
		req, _ := http.NewRequest(http.MethodGet, ts.URL+"/api/auth/me", nil)
		req.Host = host
		if token != "" {
			req.Header.Set("Cf-Access-Jwt-Assertion", token)
		}
		res, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		return res.StatusCode
	}
	exp := time.Now().Add(time.Hour).Unix()
	good := sign(map[string]any{"aud": []string{aud}, "iss": "https://" + team, "exp": exp, "email": "owner@example.com"})
	cases := map[string]struct {
		host, token string
		want        int
	}{
		"LAN host, no token":   {"192.168.1.2:3001", "", 200},
		"admin host, no token": {"admin.example.com", "", 403},
		"admin host, good":     {"admin.example.com", good, 200},
		"other application":    {"admin.example.com", sign(map[string]any{"aud": "other", "iss": "https://" + team, "exp": exp}), 403},
		"other team":           {"admin.example.com", sign(map[string]any{"aud": aud, "iss": "https://evil.cloudflareaccess.com", "exp": exp}), 403},
		"expired":              {"admin.example.com", sign(map[string]any{"aud": aud, "iss": "https://" + team, "exp": time.Now().Add(-time.Minute).Unix()}), 403},
		"tampered":             {"admin.example.com", good[:len(good)-4] + "AAAA", 403},
	}
	for name, c := range cases {
		if got := get(c.host, c.token); got != c.want {
			t.Errorf("%s: got %d, want %d", name, got, c.want)
		}
	}
}
