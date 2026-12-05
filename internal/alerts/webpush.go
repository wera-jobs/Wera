package alerts

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Web Push, written out from the RFCs so no third-party code sees the
// keys: the message is encrypted for the browser (RFC 8291, aes128gcm
// from RFC 8188) and the request is signed with the server's VAPID key
// (RFC 8292).

var b64 = base64.RawURLEncoding

// decodeKey reads base64url with or without padding.
func decodeKey(s string) ([]byte, error) {
	return b64.DecodeString(strings.TrimRight(strings.TrimSpace(s), "="))
}

// VAPID is the server's signing key pair for Web Push.
type VAPID struct {
	Public  string // base64url, the uncompressed P-256 point browsers subscribe with
	key     *ecdsa.PrivateKey
	Subject string // a contact URL for push services ("https://..." or "mailto:...")
}

// NewVAPIDKeys makes a key pair: the public and private halves in base64url.
func NewVAPIDKeys() (public, private string, err error) {
	k, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		return "", "", err
	}
	return b64.EncodeToString(k.PublicKey().Bytes()), b64.EncodeToString(k.Bytes()), nil
}

// ParseVAPID reads a key pair made by NewVAPIDKeys.
func ParseVAPID(public, private, subject string) (*VAPID, error) {
	d, err := decodeKey(private)
	if err != nil {
		return nil, fmt.Errorf("VAPID_PRIVATE_KEY: %w", err)
	}
	k, err := ecdsa.ParseRawPrivateKey(elliptic.P256(), d)
	if err != nil {
		return nil, fmt.Errorf("VAPID_PRIVATE_KEY: %w", err)
	}
	pub, err := k.PublicKey.Bytes()
	if err != nil {
		return nil, err
	}
	if want, err := decodeKey(public); err != nil || !bytes.Equal(want, pub) {
		return nil, errors.New("VAPID_PUBLIC_KEY does not match VAPID_PRIVATE_KEY")
	}
	return &VAPID{Public: b64.EncodeToString(pub), key: k, Subject: subject}, nil
}

// header is the Authorization value for a push service (RFC 8292).
func (v *VAPID) header(endpoint string, now time.Time) (string, error) {
	u, err := url.Parse(endpoint)
	if err != nil || u.Scheme != "https" {
		return "", errors.New("push endpoint is not an https URL")
	}
	head := b64.EncodeToString([]byte(`{"typ":"JWT","alg":"ES256"}`))
	claims, _ := json.Marshal(map[string]any{"aud": u.Scheme + "://" + u.Host, "exp": now.Add(12 * time.Hour).Unix(), "sub": v.Subject})
	signing := head + "." + b64.EncodeToString(claims)
	sum := sha256.Sum256([]byte(signing))
	r, s, err := ecdsa.Sign(rand.Reader, v.key, sum[:])
	if err != nil {
		return "", err
	}
	sig := make([]byte, 64)
	r.FillBytes(sig[:32])
	s.FillBytes(sig[32:])
	return "vapid t=" + signing + "." + b64.EncodeToString(sig) + ", k=" + v.Public, nil
}

// encrypt seals plaintext for a browser's subscription keys (RFC 8291).
func encrypt(p256dh, authSecret string, plaintext []byte) ([]byte, error) {
	as, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return nil, err
	}
	return encryptWith(as, salt, p256dh, authSecret, plaintext)
}

func encryptWith(as *ecdh.PrivateKey, salt []byte, p256dh, authSecret string, plaintext []byte) ([]byte, error) {
	uaRaw, err := decodeKey(p256dh)
	if err != nil {
		return nil, fmt.Errorf("subscription key: %w", err)
	}
	ua, err := ecdh.P256().NewPublicKey(uaRaw)
	if err != nil {
		return nil, fmt.Errorf("subscription key: %w", err)
	}
	auth, err := decodeKey(authSecret)
	if err != nil || len(auth) == 0 {
		return nil, errors.New("subscription auth secret is not base64url")
	}
	shared, err := as.ECDH(ua)
	if err != nil {
		return nil, err
	}
	asPub := as.PublicKey().Bytes()
	prkKey, err := hkdf.Extract(sha256.New, shared, auth)
	if err != nil {
		return nil, err
	}
	ikm, err := hkdf.Expand(sha256.New, prkKey, "WebPush: info\x00"+string(uaRaw)+string(asPub), 32)
	if err != nil {
		return nil, err
	}
	prk, err := hkdf.Extract(sha256.New, ikm, salt)
	if err != nil {
		return nil, err
	}
	cek, err := hkdf.Expand(sha256.New, prk, "Content-Encoding: aes128gcm\x00", 16)
	if err != nil {
		return nil, err
	}
	nonce, err := hkdf.Expand(sha256.New, prk, "Content-Encoding: nonce\x00", 12)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(cek)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	// One record: the message, then the last-record delimiter.
	record := append(append([]byte{}, plaintext...), 0x02)
	var out bytes.Buffer
	out.Write(salt)
	_ = binary.Write(&out, binary.BigEndian, uint32(4096))
	out.WriteByte(byte(len(asPub)))
	out.Write(asPub)
	out.Write(gcm.Seal(nil, nonce, record, nil))
	return out.Bytes(), nil
}

// Subscription is one browser's push address and keys.
type Subscription struct {
	ID       int64    `json:"id"`
	Endpoint string   `json:"endpoint"`
	P256dh   string   `json:"-"`
	Auth     string   `json:"-"`
	Levels   []string `json:"levels"`
	Device   string   `json:"device"`
}

// ErrGone means the browser dropped the subscription (404 or 410).
var ErrGone = errors.New("subscription expired")

// Push sends one encrypted message to a device (users' notices use it too).
// It returns ErrGone when the browser dropped the subscription.
func (v *VAPID) Push(ctx context.Context, c *http.Client, endpoint, p256dh, auth string, payload []byte, urgency string) error {
	return v.push(ctx, c, Subscription{Endpoint: endpoint, P256dh: p256dh, Auth: auth}, payload, urgency, time.Now())
}

// push sends one encrypted message.
func (v *VAPID) push(ctx context.Context, c *http.Client, sub Subscription, payload []byte, urgency string, now time.Time) error {
	body, err := encrypt(sub.P256dh, sub.Auth, payload)
	if err != nil {
		return err
	}
	authz, err := v.header(sub.Endpoint, now)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, sub.Endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", authz)
	req.Header.Set("Content-Encoding", "aes128gcm")
	req.Header.Set("Content-Type", "application/octet-stream")
	req.Header.Set("TTL", "86400")
	req.Header.Set("Urgency", urgency)
	res, err := c.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, 4096))
	switch {
	case res.StatusCode == http.StatusNotFound || res.StatusCode == http.StatusGone:
		return ErrGone
	case res.StatusCode >= 300:
		return fmt.Errorf("push service: %s", res.Status)
	}
	return nil
}
