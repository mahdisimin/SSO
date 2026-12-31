// Package oauth holds every call the app makes to the SSO, following the
// Authorization Code flow of OpenID Connect:
//
//	StartLogin  : RandomString (state, nonce) → FetchDiscovery → BuildAuthorizeURL
//	FinishLogin : CheckState → ExchangeCode → FetchJWKS → VerifyIDToken
//
// The app knows the SSO only through HTTP and its public keys (JWKS); it never
// imports a package of the SSO server. Never log tokens, the code or the secret.
package oauth

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"strings"
	"time"
)

var (
	ErrStateMismatch  = errors.New("state mismatch")
	ErrIssuerMismatch = errors.New("issuer mismatch")
	ErrTokenEndpoint  = errors.New("token endpoint rejected the request")
	ErrInvalidIDToken = errors.New("invalid id token")
	ErrUnknownKey     = errors.New("unknown signing key")
)

// clockSkew tolerates a small clock difference between the SSO and the app.
const clockSkew = 30 * time.Second

type Discovery struct {
	Issuer                string `json:"issuer"`
	AuthorizationEndpoint string `json:"authorization_endpoint"`
	TokenEndpoint         string `json:"token_endpoint"`
	JWKSURI               string `json:"jwks_uri"`
}

type TokenResponse struct {
	IDToken     string `json:"id_token"`
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int64  `json:"expires_in"`
}

type IDTokenClaims struct {
	Iss   string
	Sub   string
	Aud   string
	Iat   int64
	Exp   int64
	Nonce string
}

// RandomString returns 32 random bytes from crypto/rand as base64url without
// padding (43 characters). Used for state and nonce.
func RandomString() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("read random: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// FetchDiscovery reads <issuer>/.well-known/openid-configuration. The issuer
// inside the document must be exactly the issuer we asked for.
func FetchDiscovery(c *http.Client, issuer string) (Discovery, error) {
	var d Discovery
	if err := getJSON(c, strings.TrimSuffix(issuer, "/")+"/.well-known/openid-configuration", &d); err != nil {
		return Discovery{}, err
	}
	if d.Issuer != issuer {
		return Discovery{}, fmt.Errorf("%w: got %q, want %q", ErrIssuerMismatch, d.Issuer, issuer)
	}
	if d.AuthorizationEndpoint == "" || d.TokenEndpoint == "" || d.JWKSURI == "" {
		return Discovery{}, errors.New("discovery document misses an endpoint")
	}
	return d, nil
}

// BuildAuthorizeURL adds the six parameters of the authorization request to
// authEndpoint with net/url, keeping any query the endpoint already has.
func BuildAuthorizeURL(authEndpoint, clientID, redirectURI, scope, state, nonce string) (string, error) {
	u, err := url.Parse(authEndpoint)
	if err != nil {
		return "", fmt.Errorf("parse authorization endpoint: %w", err)
	}
	q := u.Query()
	q.Set("response_type", "code")
	q.Set("client_id", clientID)
	q.Set("redirect_uri", redirectURI)
	q.Set("scope", scope)
	q.Set("state", state)
	q.Set("nonce", nonce)
	u.RawQuery = q.Encode()
	return u.String(), nil
}

// CheckState compares the state saved in the pending session with the one
// that came back on the callback. Empty never matches. Constant-time compare.
func CheckState(stored, received string) error {
	if stored == "" || received == "" {
		return ErrStateMismatch
	}
	if subtle.ConstantTimeCompare([]byte(stored), []byte(received)) != 1 {
		return ErrStateMismatch
	}
	return nil
}

// ExchangeCode sends the code to the token endpoint over the back channel,
// authenticating the client with HTTP Basic.
func ExchangeCode(c *http.Client, tokenEndpoint, clientID, clientSecret, code, redirectURI string) (TokenResponse, error) {
	if code == "" {
		return TokenResponse{}, fmt.Errorf("%w: empty code", ErrTokenEndpoint)
	}
	form := url.Values{}
	form.Set("grant_type", "authorization_code")
	form.Set("code", code)
	form.Set("redirect_uri", redirectURI)

	req, err := http.NewRequest(http.MethodPost, tokenEndpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return TokenResponse{}, fmt.Errorf("build token request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	req.SetBasicAuth(clientID, clientSecret) // the SSO compares the raw values (BasicAuth on its side)

	resp, err := c.Do(req)
	if err != nil {
		return TokenResponse{}, fmt.Errorf("call token endpoint: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		// the body is {"error":"..."}; it holds no secret, so it is safe to show
		var oauthErr struct {
			Error string `json:"error"`
		}
		_ = json.NewDecoder(io.LimitReader(resp.Body, 1<<16)).Decode(&oauthErr)
		return TokenResponse{}, fmt.Errorf("%w: status %d, error %q", ErrTokenEndpoint, resp.StatusCode, oauthErr.Error)
	}

	var tokens TokenResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&tokens); err != nil {
		return TokenResponse{}, fmt.Errorf("decode token response: %w", err)
	}
	if tokens.IDToken == "" {
		return TokenResponse{}, fmt.Errorf("%w: no id_token", ErrTokenEndpoint)
	}
	if !strings.EqualFold(tokens.TokenType, "Bearer") {
		return TokenResponse{}, fmt.Errorf("%w: token_type %q", ErrTokenEndpoint, tokens.TokenType)
	}
	return tokens, nil
}

// FetchJWKS reads the SSO's public keys and returns the RSA ones by kid.
func FetchJWKS(c *http.Client, jwksURI string) (map[string]*rsa.PublicKey, error) {
	var set struct {
		Keys []struct {
			Kty string `json:"kty"`
			Kid string `json:"kid"`
			Use string `json:"use"`
			N   string `json:"n"`
			E   string `json:"e"`
		} `json:"keys"`
	}
	if err := getJSON(c, jwksURI, &set); err != nil {
		return nil, err
	}

	keys := make(map[string]*rsa.PublicKey)
	for _, k := range set.Keys {
		if k.Kty != "RSA" || (k.Use != "" && k.Use != "sig") {
			continue
		}
		n, err := base64.RawURLEncoding.DecodeString(k.N)
		if err != nil {
			return nil, fmt.Errorf("key %q: decode n: %w", k.Kid, err)
		}
		e, err := base64.RawURLEncoding.DecodeString(k.E)
		if err != nil {
			return nil, fmt.Errorf("key %q: decode e: %w", k.Kid, err)
		}
		exp := new(big.Int).SetBytes(e)
		if !exp.IsInt64() || exp.Int64() < 3 || exp.Int64() > 1<<31-1 {
			return nil, fmt.Errorf("key %q: bad exponent", k.Kid)
		}
		keys[k.Kid] = &rsa.PublicKey{N: new(big.Int).SetBytes(n), E: int(exp.Int64())}
	}
	if len(keys) == 0 {
		return nil, errors.New("jwks has no RSA signing key")
	}
	return keys, nil
}

// VerifyIDToken checks, in this order: shape, header (alg RS256 + known kid),
// RS256 signature over "header.payload", then the claims iss, aud, exp, iat,
// nonce and sub. Only a token that passes everything is returned.
func VerifyIDToken(raw string, keys map[string]*rsa.PublicKey, issuer, clientID, nonce string, now time.Time) (IDTokenClaims, error) {
	parts := strings.Split(raw, ".")
	if len(parts) != 3 {
		return IDTokenClaims{}, fmt.Errorf("%w: want 3 parts, got %d", ErrInvalidIDToken, len(parts))
	}

	// 1. header
	var header struct {
		Alg string `json:"alg"`
		Kid string `json:"kid"`
	}
	if err := decodeSegment(parts[0], &header); err != nil {
		return IDTokenClaims{}, fmt.Errorf("%w: header: %v", ErrInvalidIDToken, err)
	}
	if header.Alg != "RS256" { // never trust "none" or an alg we did not choose
		return IDTokenClaims{}, fmt.Errorf("%w: alg %q", ErrInvalidIDToken, header.Alg)
	}
	key, ok := keys[header.Kid]
	if !ok {
		return IDTokenClaims{}, fmt.Errorf("%w: kid %q", ErrUnknownKey, header.Kid)
	}

	// 2. signature — before reading any claim
	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return IDTokenClaims{}, fmt.Errorf("%w: signature encoding: %v", ErrInvalidIDToken, err)
	}
	sum := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if err := rsa.VerifyPKCS1v15(key, crypto.SHA256, sum[:], sig); err != nil {
		return IDTokenClaims{}, fmt.Errorf("%w: bad signature", ErrInvalidIDToken)
	}

	// 3. claims — a map first, so a missing claim is seen as missing (not as "")
	var payload map[string]json.RawMessage
	if err := decodeSegment(parts[1], &payload); err != nil {
		return IDTokenClaims{}, fmt.Errorf("%w: payload: %v", ErrInvalidIDToken, err)
	}
	var claims IDTokenClaims
	if err := readString(payload, "iss", &claims.Iss); err != nil {
		return IDTokenClaims{}, err
	}
	if err := readString(payload, "sub", &claims.Sub); err != nil {
		return IDTokenClaims{}, err
	}
	if err := readInt(payload, "exp", &claims.Exp); err != nil {
		return IDTokenClaims{}, err
	}
	if err := readInt(payload, "iat", &claims.Iat); err != nil {
		return IDTokenClaims{}, err
	}
	if err := readString(payload, "nonce", &claims.Nonce); err != nil {
		return IDTokenClaims{}, err
	}
	aud, err := readAudience(payload)
	if err != nil {
		return IDTokenClaims{}, err
	}

	if claims.Iss != issuer {
		return IDTokenClaims{}, fmt.Errorf("%w: iss %q", ErrInvalidIDToken, claims.Iss)
	}
	if !contains(aud, clientID) {
		return IDTokenClaims{}, fmt.Errorf("%w: aud %v does not include %q", ErrInvalidIDToken, aud, clientID)
	}
	claims.Aud = clientID
	if now.After(time.Unix(claims.Exp, 0).Add(clockSkew)) {
		return IDTokenClaims{}, fmt.Errorf("%w: expired", ErrInvalidIDToken)
	}
	if time.Unix(claims.Iat, 0).After(now.Add(clockSkew)) {
		return IDTokenClaims{}, fmt.Errorf("%w: issued in the future", ErrInvalidIDToken)
	}
	if nonce == "" || subtle.ConstantTimeCompare([]byte(claims.Nonce), []byte(nonce)) != 1 {
		return IDTokenClaims{}, fmt.Errorf("%w: nonce mismatch", ErrInvalidIDToken)
	}
	if claims.Sub == "" {
		return IDTokenClaims{}, fmt.Errorf("%w: empty sub", ErrInvalidIDToken)
	}
	return claims, nil
}

// ---- helpers ----

func getJSON(c *http.Client, rawURL string, out any) error {
	resp, err := c.Get(rawURL)
	if err != nil {
		return fmt.Errorf("get %s: %w", rawURL, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("get %s: status %d", rawURL, resp.StatusCode)
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(out); err != nil {
		return fmt.Errorf("decode %s: %w", rawURL, err)
	}
	return nil
}

func decodeSegment(seg string, out any) error {
	b, err := base64.RawURLEncoding.DecodeString(seg)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, out)
}

func readString(m map[string]json.RawMessage, name string, out *string) error {
	v, ok := m[name]
	if !ok {
		return fmt.Errorf("%w: missing %s", ErrInvalidIDToken, name)
	}
	if err := json.Unmarshal(v, out); err != nil {
		return fmt.Errorf("%w: %s is not a string", ErrInvalidIDToken, name)
	}
	return nil
}

func readInt(m map[string]json.RawMessage, name string, out *int64) error {
	v, ok := m[name]
	if !ok {
		return fmt.Errorf("%w: missing %s", ErrInvalidIDToken, name)
	}
	if err := json.Unmarshal(v, out); err != nil {
		return fmt.Errorf("%w: %s is not a number", ErrInvalidIDToken, name)
	}
	return nil
}

// readAudience accepts "aud" as a string or an array of strings (both are valid in OIDC).
func readAudience(m map[string]json.RawMessage) ([]string, error) {
	v, ok := m["aud"]
	if !ok {
		return nil, fmt.Errorf("%w: missing aud", ErrInvalidIDToken)
	}
	var one string
	if err := json.Unmarshal(v, &one); err == nil {
		return []string{one}, nil
	}
	var many []string
	if err := json.Unmarshal(v, &many); err != nil {
		return nil, fmt.Errorf("%w: aud is neither string nor array", ErrInvalidIDToken)
	}
	return many, nil
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}
