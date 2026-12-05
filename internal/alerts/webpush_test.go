package alerts

import (
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/sha256"
	"encoding/json"
	"math/big"
	"strings"
	"testing"
	"time"
)

// The worked example in RFC 8291 section 5.
func TestEncryptRFC8291Example(t *testing.T) {
	asPriv, _ := decodeKey("yfWPiYE-n46HLnH0KqZOF1fJJU3MYrct3AELtAQ-oRw")
	as, err := ecdh.P256().NewPrivateKey(asPriv)
	if err != nil {
		t.Fatal(err)
	}
	salt, _ := decodeKey("DGv6ra1nlYgDCS1FRnbzlw")
	got, err := encryptWith(as, salt, "BCVxsr7N_eNgVRqvHtD0zTZsEc6-VV-JvLexhqUzORcxaOzi6-AYWXvTBHm4bjyPjs7Vd8pZGH6SRpkNtoIAiw4",
		"BTBZMqHH6r4Tts7J_aSIgg", []byte("When I grow up, I want to be a watermelon"))
	if err != nil {
		t.Fatal(err)
	}
	want := "DGv6ra1nlYgDCS1FRnbzlwAAEABBBP4z9KsN6nGRTbVYI_c7VJSPQTBtkgcy27mlmlMoZIIgDll6e3vCYLocInmYWAmS6TlzAC8wEqKK6PBru3jl7A_yl95bQpu6cVPTpK4Mqgkf1CXztLVBSt2Ks3oZwbuwXPXLWyouBWLVWGNWQexSgSxsj_Qulcy4a-fN"
	if b64.EncodeToString(got) != want {
		t.Errorf("got  %s\nwant %s", b64.EncodeToString(got), want)
	}
}

func TestVAPIDHeaderVerifies(t *testing.T) {
	pub, priv, err := NewVAPIDKeys()
	if err != nil {
		t.Fatal(err)
	}
	v, err := ParseVAPID(pub, priv, "https://www.example.com")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ParseVAPID(pub[:len(pub)-2]+"AA", priv, ""); err == nil {
		t.Error("a mismatched public key was accepted")
	}
	h, err := v.header("https://fcm.googleapis.com/fcm/send/abc", time.Unix(1_800_000_000, 0))
	if err != nil {
		t.Fatal(err)
	}
	tok := strings.TrimPrefix(strings.Split(h, ", k=")[0], "vapid t=")
	parts := strings.Split(tok, ".")
	var claims struct {
		Aud string
		Exp int64
		Sub string
	}
	raw, _ := decodeKey(parts[1])
	if err := json.Unmarshal(raw, &claims); err != nil || claims.Aud != "https://fcm.googleapis.com" || claims.Sub != "https://www.example.com" {
		t.Fatalf("claims %+v %v", claims, err)
	}
	sig, _ := decodeKey(parts[2])
	sum := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if !ecdsa.Verify(&v.key.PublicKey, sum[:], new(big.Int).SetBytes(sig[:32]), new(big.Int).SetBytes(sig[32:])) {
		t.Error("signature does not verify")
	}
	if _, err := v.header("http://insecure.example.com/x", time.Now()); err == nil {
		t.Error("an http endpoint was accepted")
	}
}
