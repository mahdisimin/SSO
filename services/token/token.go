package token

import (
	"SSO/jwt"
	"SSO/services/code"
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
	Signer *jwt.Signer
	Issuer string
	ttl    int64
}

func NewTokenSvc(signer *jwt.Signer, issuer string, ttl int64) (TokenSvc, error) {
	return TokenSvc{
		Signer: signer,
		Issuer: issuer,
		ttl:    ttl,
	}, nil
}

func (t TokenSvc) Issue(c *code.Code) (idToken, accessToken string, err error) {
	accessTokenClaim := AccessTokenClaim{
		Iss:      t.Issuer,
		Sub:      c.UserID,
		Aud:      c.ClientID,
		Iat:      time.Now().Unix(),
		Exp:      time.Now().Add(time.Duration(t.ttl) * time.Second).Unix(),
		Scope:    c.Scope,
		ClientID: c.ClientID,
	}

	idTokenClaim := IdTokenClaim{
		Iss:   t.Issuer,
		Sub:   c.UserID,
		Aud:   c.ClientID,
		Iat:   time.Now().Unix(),
		Exp:   time.Now().Add(time.Duration(t.ttl) * time.Second).Unix(),
		Nonce: c.Nonce,
	}

	var errIdToken error
	idToken, errIdToken = t.Signer.Sign(idTokenClaim)
	if errIdToken != nil {
		return "", "", errIdToken
	}

	var errAccessToken error
	accessToken, errAccessToken = t.Signer.Sign(accessTokenClaim)
	if errAccessToken != nil {
		return "", "", errAccessToken
	}
	return idToken, accessToken, nil
}
