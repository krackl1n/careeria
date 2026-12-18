package google

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestGoogleIDToken(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	v := New("client")
	calls := 0
	v.client.Transport = roundTrip(func(req *http.Request) (*http.Response, error) {
		calls++
		if req.URL.String() != jwksURL {
			t.Fatal("unexpected key URL")
		}
		raw := fmt.Sprintf(`{"keys":[{"kid":"k","kty":"RSA","alg":"RS256","use":"sig","e":"AQAB","n":"%s"}]}`, base64.RawURLEncoding.EncodeToString(key.N.Bytes()))
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(raw))}, nil
	})
	now := time.Now()
	for _, tc := range []struct {
		claim string
		value any
		valid bool
	}{
		{"nonce", "txn", true}, {"nonce", "other", false}, {"aud", "wrong", false}, {"exp", now.Add(-time.Hour).Unix(), false}, {"iss", "untrusted", false}, {"azp", "wrong", false}, {"sub", "", false},
	} {
		claims := jwt.MapClaims{"sub": "google-user", "iss": "https://accounts.google.com", "aud": "client", "nonce": "txn", "exp": now.Add(time.Hour).Unix(), "iat": now.Unix()}
		claims[tc.claim] = tc.value
		token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
		token.Header["kid"] = "k"
		raw, err := token.SignedString(key)
		if err != nil {
			t.Fatal(err)
		}
		sub, _, _, err := v.Verify(t.Context(), raw, "txn")
		if (err == nil) != tc.valid || tc.valid && sub != "google-user" {
			t.Errorf("claim %s: %v", tc.claim, err)
		}
		if _, _, _, err = v.Verify(t.Context(), raw+"x", "txn"); err == nil {
			t.Fatal("accepted invalid signature")
		}
	}
	if calls != 1 {
		t.Fatalf("key service calls %d", calls)
	}
}
