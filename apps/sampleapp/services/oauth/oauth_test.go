package oauth

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

// ---- test helpers ----

var testKey *rsa.PrivateKey

func init() {
	k, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		panic(err)
	}
	testKey = k
}

func b64(v any) string {
	b, _ := json.Marshal(v)
	return base64.RawURLEncoding.EncodeToString(b)
}

// signToken builds a real RS256 JWT, like the SSO does.
func signToken(t *testing.T, key *rsa.PrivateKey, header, claims map[string]any) string {
	t.Helper()
	signingInput := b64(header) + "." + b64(claims)
	sum := sha256.Sum256([]byte(signingInput))
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, sum[:])
	if err != nil {
		t.Fatal(err)
	}
	return signingInput + "." + base64.RawURLEncoding.EncodeToString(sig)
}

func validClaims(now time.Time) map[string]any {
	return map[string]any{
		"iss":   "http://sso.test",
		"sub":   "user-1",
		"aud":   "notes",
		"iat":   now.Unix(),
		"exp":   now.Add(15 * time.Minute).Unix(),
		"nonce": "n-123",
	}
}

// ---- RandomString ----

func TestRandomString(t *testing.T) {
	a, err := RandomString()
	if err != nil {
		t.Fatal(err)
	}
	b, _ := RandomString()
	if len(a) != 43 {
		t.Fatalf("len = %d, want 43", len(a))
	}
	if strings.ContainsAny(a, "+/=") {
		t.Fatalf("%q is not raw base64url", a)
	}
	if a == b {
		t.Fatal("two calls returned the same value")
	}
}

// ---- BuildAuthorizeURL ----

func TestBuildAuthorizeURL(t *testing.T) {
	got, err := BuildAuthorizeURL("http://sso.test/authorize?x=1", "notes", "http://localhost:9001/callback", "openid", "a&b c", "n1")
	if err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse(got)
	q := u.Query()
	want := map[string]string{
		"response_type": "code", "client_id": "notes", "redirect_uri": "http://localhost:9001/callback",
		"scope": "openid", "state": "a&b c", "nonce": "n1", "x": "1",
	}
	for k, v := range want {
		if q.Get(k) != v {
			t.Errorf("%s = %q, want %q", k, q.Get(k), v)
		}
	}
}

// ---- CheckState ----

func TestCheckState(t *testing.T) {
	tests := []struct {
		name             string
		stored, received string
		wantErr          bool
	}{
		{"same", "abc", "abc", false},
		{"different", "abc", "abd", true},
		{"both empty", "", "", true},
		{"received empty", "abc", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := CheckState(tt.stored, tt.received)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// ---- FetchDiscovery (fake SSO with httptest) ----

func TestFetchDiscovery(t *testing.T) {
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/.well-known/openid-configuration":
			json.NewEncoder(w).Encode(map[string]string{
				"issuer": srv.URL, "authorization_endpoint": srv.URL + "/authorize",
				"token_endpoint": srv.URL + "/token", "jwks_uri": srv.URL + "/jwks",
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	d, err := FetchDiscovery(srv.Client(), srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if d.TokenEndpoint != srv.URL+"/token" {
		t.Fatalf("token endpoint = %q", d.TokenEndpoint)
	}
}

func TestFetchDiscoveryServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()
	if _, err := FetchDiscovery(srv.Client(), srv.URL); err == nil {
		t.Fatal("want an error for status 500")
	}
}

func TestFetchDiscoveryIssuerMismatch(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]string{"issuer": "http://evil.test",
			"authorization_endpoint": "a", "token_endpoint": "t", "jwks_uri": "j"})
	}))
	defer srv.Close()
	_, err := FetchDiscovery(srv.Client(), srv.URL)
	if !errors.Is(err, ErrIssuerMismatch) {
		t.Fatalf("err = %v, want ErrIssuerMismatch", err)
	}
}

// ---- ExchangeCode ----

func TestExchangeCode(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, secret, ok := r.BasicAuth()
		if !ok || id != "notes" || secret != "s3cret" {
			w.WriteHeader(http.StatusUnauthorized)
			json.NewEncoder(w).Encode(map[string]string{"error": "invalid_client"})
			return
		}
		if r.FormValue("grant_type") != "authorization_code" || r.FormValue("code") != "good" {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": "invalid_grant"})
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"id_token": "x.y.z", "access_token": "a", "token_type": "Bearer", "expires_in": 900})
	}))
	defer srv.Close()

	tok, err := ExchangeCode(srv.Client(), srv.URL, "notes", "s3cret", "good", "http://localhost:9001/callback")
	if err != nil || tok.IDToken != "x.y.z" {
		t.Fatalf("tok = %+v, err = %v", tok, err)
	}
	if _, err := ExchangeCode(srv.Client(), srv.URL, "notes", "wrong", "good", "r"); !errors.Is(err, ErrTokenEndpoint) {
		t.Fatalf("wrong secret: err = %v", err)
	}
	if _, err := ExchangeCode(srv.Client(), srv.URL, "notes", "s3cret", "used", "r"); !errors.Is(err, ErrTokenEndpoint) {
		t.Fatalf("bad code: err = %v", err)
	}
}

// ---- FetchJWKS ----

func TestFetchJWKS(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{"keys": []map[string]string{{
			"kty": "RSA", "kid": "k1", "use": "sig",
			"n": base64.RawURLEncoding.EncodeToString(testKey.N.Bytes()),
			"e": base64.RawURLEncoding.EncodeToString(big.NewInt(int64(testKey.E)).Bytes()),
		}}})
	}))
	defer srv.Close()

	keys, err := FetchJWKS(srv.Client(), srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if !keys["k1"].Equal(&testKey.PublicKey) {
		t.Fatal("decoded key differs from the original")
	}
}

// ---- VerifyIDToken ----

func TestVerifyIDToken(t *testing.T) {
	now := time.Now()
	keys := map[string]*rsa.PublicKey{"k1": &testKey.PublicKey}
	otherKey, _ := rsa.GenerateKey(rand.Reader, 2048)
	hdr := map[string]any{"alg": "RS256", "kid": "k1"}

	with := func(name string, v any) map[string]any {
		c := validClaims(now)
		if v == nil {
			delete(c, name)
		} else {
			c[name] = v
		}
		return c
	}

	tests := []struct {
		name    string
		token   string
		wantErr bool
	}{
		{"valid", signToken(t, testKey, hdr, validClaims(now)), false},
		{"aud as array", signToken(t, testKey, hdr, with("aud", []string{"calendar", "notes"})), false},
		{"wrong key", signToken(t, otherKey, hdr, validClaims(now)), true},
		{"unknown kid", signToken(t, testKey, map[string]any{"alg": "RS256", "kid": "zz"}, validClaims(now)), true},
		{"alg none", b64(map[string]any{"alg": "none", "kid": "k1"}) + "." + b64(validClaims(now)) + ".", true},
		{"wrong iss", signToken(t, testKey, hdr, with("iss", "http://evil.test")), true},
		{"wrong aud", signToken(t, testKey, hdr, with("aud", "calendar")), true},
		{"expired", signToken(t, testKey, hdr, with("exp", now.Add(-time.Hour).Unix())), true},
		{"iat in future", signToken(t, testKey, hdr, with("iat", now.Add(time.Hour).Unix())), true},
		{"wrong nonce", signToken(t, testKey, hdr, with("nonce", "other")), true},
		{"nonce missing", signToken(t, testKey, hdr, with("nonce", nil)), true},
		{"sub missing", signToken(t, testKey, hdr, with("sub", nil)), true},
		{"two parts", "a.b", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := VerifyIDToken(tt.token, keys, "http://sso.test", "notes", "n-123", now)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// A tampered payload (sub changed, signature kept) must fail.
func TestVerifyIDTokenTampered(t *testing.T) {
	now := time.Now()
	tok := signToken(t, testKey, map[string]any{"alg": "RS256", "kid": "k1"}, validClaims(now))
	parts := strings.Split(tok, ".")
	c := validClaims(now)
	c["sub"] = "admin"
	tampered := parts[0] + "." + b64(c) + "." + parts[2]

	_, err := VerifyIDToken(tampered, map[string]*rsa.PublicKey{"k1": &testKey.PublicKey}, "http://sso.test", "notes", "n-123", now)
	if !errors.Is(err, ErrInvalidIDToken) {
		t.Fatalf("err = %v, want ErrInvalidIDToken", err)
	}
}
