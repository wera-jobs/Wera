package api

import (
	"context"
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Requests for the admin console's internet address (ADMIN_PUBLIC_HOST)
// come through the Cloudflare tunnel, and Cloudflare Access must have
// let them in: its signed token rides along in Cf-Access-Jwt-Assertion.
// The API checks that token itself, so a request that reached the tunnel
// some other way is refused (#365). The LAN addresses are not affected.

// requireAccess refuses requests for the admin's public host without a
// valid Cloudflare Access token. With the host set but no team or AUD,
// every such request is refused: misconfigured means closed.
func (s *Server) requireAccess(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		a := s.adminSettings()
		if a.PublicHost == "" || !strings.EqualFold(hostOnly(r.Host), a.PublicHost) {
			next.ServeHTTP(w, r)
			return
		}
		if r.URL.Path == "/healthz" {
			next.ServeHTTP(w, r)
			return
		}
		if a.AccessTeam == "" || a.AccessAUD == "" {
			s.writeError(w, http.StatusForbidden, "the admin address is not set up yet")
			return
		}
		email, err := s.access.verify(r.Context(), r.Header.Get("Cf-Access-Jwt-Assertion"), a.AccessTeam, a.AccessAUD, time.Now())
		if err != nil {
			s.Log.Warn("admin host refused", "err", err, "ip", s.clientIP(r))
			s.writeError(w, http.StatusForbidden, "sign in through Cloudflare Access first")
			return
		}
		r.Header.Set("X-Wera-Access-Email", email)
		next.ServeHTTP(w, r)
	})
}

func hostOnly(h string) string {
	if host, _, err := net.SplitHostPort(h); err == nil {
		return host
	}
	return h
}

// accessKeys caches the Access team's signing keys for an hour.
type accessKeys struct {
	mu     sync.Mutex
	team   string
	at     time.Time
	keys   map[string]*rsa.PublicKey
	client *http.Client
	// certsURL overrides https://<team>/cdn-cgi/access/certs (tests).
	certsURL string
}

func (k *accessKeys) get(ctx context.Context, team, kid string) (*rsa.PublicKey, error) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.team == team && time.Since(k.at) < time.Hour && k.keys[kid] != nil {
		return k.keys[kid], nil
	}
	url := k.certsURL
	if url == "" {
		url = "https://" + team + "/cdn-cgi/access/certs"
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	c := k.client
	if c == nil {
		c = &http.Client{Timeout: 10 * time.Second}
	}
	res, err := c.Do(req)
	if err != nil {
		return nil, fmt.Errorf("access keys: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("access keys: %s", res.Status)
	}
	var set struct {
		Keys []struct {
			Kid, Kty, N, E string
		} `json:"keys"`
	}
	if err := json.NewDecoder(res.Body).Decode(&set); err != nil {
		return nil, fmt.Errorf("access keys: %w", err)
	}
	keys := map[string]*rsa.PublicKey{}
	for _, j := range set.Keys {
		if j.Kty != "RSA" {
			continue
		}
		n, err1 := base64.RawURLEncoding.DecodeString(j.N)
		e, err2 := base64.RawURLEncoding.DecodeString(j.E)
		if err1 != nil || err2 != nil {
			continue
		}
		keys[j.Kid] = &rsa.PublicKey{N: new(big.Int).SetBytes(n), E: int(new(big.Int).SetBytes(e).Int64())}
	}
	k.team, k.at, k.keys = team, time.Now(), keys
	if keys[kid] == nil {
		return nil, errors.New("unknown access key")
	}
	return keys[kid], nil
}

// verify checks an Access token (RS256) for the team and audience, and
// returns the signed-in email.
func (k *accessKeys) verify(ctx context.Context, token, team, aud string, now time.Time) (string, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return "", errors.New("no access token")
	}
	var head struct{ Alg, Kid string }
	if err := decodeSegment(parts[0], &head); err != nil || head.Alg != "RS256" {
		return "", errors.New("bad access token header")
	}
	key, err := k.get(ctx, team, head.Kid)
	if err != nil {
		return "", err
	}
	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return "", errors.New("bad access token signature")
	}
	sum := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if err := rsa.VerifyPKCS1v15(key, crypto.SHA256, sum[:], sig); err != nil {
		return "", errors.New("access token signature does not verify")
	}
	var claims struct {
		Aud   audience `json:"aud"`
		Iss   string   `json:"iss"`
		Exp   int64    `json:"exp"`
		Nbf   int64    `json:"nbf"`
		Email string   `json:"email"`
	}
	if err := decodeSegment(parts[1], &claims); err != nil {
		return "", errors.New("bad access token claims")
	}
	switch {
	case claims.Iss != "https://"+team:
		return "", errors.New("access token from another team")
	case !claims.Aud.has(aud):
		return "", errors.New("access token for another application")
	case now.Unix() >= claims.Exp:
		return "", errors.New("access token expired")
	case claims.Nbf != 0 && now.Unix()+60 < claims.Nbf:
		return "", errors.New("access token not valid yet")
	}
	return claims.Email, nil
}

func decodeSegment(seg string, v any) error {
	b, err := base64.RawURLEncoding.DecodeString(seg)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

// audience is a JWT "aud": one string or a list.
type audience []string

func (a *audience) UnmarshalJSON(b []byte) error {
	var one string
	if json.Unmarshal(b, &one) == nil {
		*a = audience{one}
		return nil
	}
	var many []string
	if err := json.Unmarshal(b, &many); err != nil {
		return err
	}
	*a = many
	return nil
}

func (a audience) has(v string) bool {
	for _, x := range a {
		if x == v {
			return true
		}
	}
	return false
}
