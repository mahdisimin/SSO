package token

import (
	"SSO/jwt"
	"SSO/services/code"
	"errors"
	"time"
)

type AccessTokenClaim struct {
	Iss      string `json:"iss"`
	Sub      string `json:"sub"`
	Aud      string `json:"aud"`
	Iat      int64  `json:"iat"`
	Exp      int64  `json:"exp"`
	Scope    string `json:"scope"`
	ClientID string `json:"client_id"`
}

type IdTokenClaim struct {
	Iss   string `json:"iss"`
	Sub   string `json:"sub"`
	Aud   string `json:"aud"`
	Iat   int64  `json:"iat"`
	Exp   int64  `json:"exp"`
	Nonce string `json:"nonce,omitempty"`
}

type JWTHeader struct {
	Alg string `json:"alg"`
	Typ string `json:"typ"`
	Kid string `json:"kid"`
}

type TokenSvc struct {
}

func NewTokenSvc(signer *jwt.Signer, issuer string, ttl time.Duration) (TokenSvc, error) {
	return TokenSvc{}, errors.New("not implemented")
}

func (t TokenSvc) Issue(c *code.Code) (idToken, accessToken string, err error) {
	return "", "", errors.New("not implemented")
}
