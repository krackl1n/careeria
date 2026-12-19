package google

import (
	"context"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const jwksURL = "https://www.googleapis.com/oauth2/v3/certs"

var errInvalid = errors.New("invalid Google credential")

type Verifier struct {
	audience              string
	client                *http.Client
	mu                    sync.Mutex
	keys                  map[string]*rsa.PublicKey
	refreshAfter, expires time.Time
}

func New(clientID string) *Verifier {
	return &Verifier{audience: clientID, client: &http.Client{Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}
func (v *Verifier) key(ctx context.Context, kid string) (*rsa.PublicKey, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	now := time.Now()
	if key := v.keys[kid]; key != nil && now.Before(v.expires) {
		return key, nil
	}
	if kid == "" || now.Before(v.refreshAfter) {
		return nil, errInvalid
	}
	v.refreshAfter = now.Add(15 * time.Second)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, jwksURL, nil)
	if err != nil {
		return nil, err
	}
	resp, err := v.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("Google key service HTTP %d", resp.StatusCode)
	}
	var set struct {
		Keys []struct{ Kid, Alg, Kty, Use, N, E string }
	}
	if err = json.NewDecoder(io.LimitReader(resp.Body, 65536)).Decode(&set); err != nil {
		return nil, err
	}
	keys := map[string]*rsa.PublicKey{}
	for _, k := range set.Keys {
		if k.Kty != "RSA" || k.Alg != "RS256" || k.Use != "sig" || k.E != "AQAB" {
			continue
		}
		b, err := base64.RawURLEncoding.DecodeString(k.N)
		if err != nil || len(b) < 256 {
			continue
		}
		keys[k.Kid] = &rsa.PublicKey{N: new(big.Int).SetBytes(b), E: 65537}
	}
	ttl := 5 * time.Minute
	for _, item := range strings.Split(resp.Header.Get("Cache-Control"), ",") {
		if raw, ok := strings.CutPrefix(strings.TrimSpace(item), "max-age="); ok {
			if seconds, err := strconv.Atoi(raw); err == nil && seconds >= 0 && seconds < 86400 {
				ttl = time.Duration(seconds) * time.Second
			}
		}
	}
	v.keys = keys
	v.expires = now.Add(ttl)
	key := keys[kid]
	if key == nil {
		return nil, errInvalid
	}
	return key, nil
}

type googleClaims struct {
	jwt.RegisteredClaims
	Nonce           string `json:"nonce"`
	AuthorizedParty string `json:"azp"`
	Given           string `json:"given_name"`
	Family          string `json:"family_name"`
}

func (v *Verifier) Verify(ctx context.Context, raw, nonce string) (subject, given, family string, err error) {
	if v.audience == "" || nonce == "" || len(raw) > 8192 {
		return "", "", "", errInvalid
	}
	c := &googleClaims{}
	_, err = jwt.ParseWithClaims(raw, c, func(token *jwt.Token) (any, error) {
		kid, _ := token.Header["kid"].(string)
		return v.key(ctx, kid)
	}, jwt.WithValidMethods([]string{"RS256"}), jwt.WithExpirationRequired(), jwt.WithIssuedAt(), jwt.WithAudience(v.audience))
	if err != nil || c.Nonce != nonce || c.Subject == "" || c.IssuedAt == nil || len(c.Audience) != 1 || (c.AuthorizedParty != "" && c.AuthorizedParty != v.audience) || (c.Issuer != "accounts.google.com" && c.Issuer != "https://accounts.google.com") {
		return "", "", "", errInvalid
	}
	return c.Subject, c.Given, c.Family, nil
}
