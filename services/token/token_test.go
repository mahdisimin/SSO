package token

import (
	"SSO/jwt"
	"SSO/services/code"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func prepareTestEnv(t *testing.T, codeIns *code.Code) (AccessToken, IdToken, JWTHeader, JWTHeader) {

	privateKey, errGenerate := rsa.GenerateKey(rand.Reader, 2048)
	if errGenerate != nil {
		t.Fatal(errGenerate)
	}
	signer := jwt.NewSigner(privateKey, "test-kid")
	tokenSvcIns, errNewTokenSvc := NewTokenSvc(signer, "http://test", 15*time.Minute)
	if errNewTokenSvc != nil {
		t.Fatal(errNewTokenSvc)
	}
	idToken, accessToken, errIssue := tokenSvcIns.Issue(codeIns)
	if errIssue != nil {
		t.Fatal(errIssue)
	}
	idTokenSlice := strings.Split(idToken, ".")
	if len(idTokenSlice) != 3 {
		t.Fatalf("id token does not have 3 elements")
	}
	accessTokenSlice := strings.Split(accessToken, ".")
	if len(accessTokenSlice) != 3 {
		t.Fatalf("access token does not have 3 elements")
	}
	idTokenPayload := idTokenSlice[1]
	idTokenHeader := idTokenSlice[0]
	accessTokenPayload := accessTokenSlice[1]
	accessTokenHeader := accessTokenSlice[0]

	idTokenPayloadDecode, errDecodeIdToken := base64.RawURLEncoding.DecodeString(idTokenPayload)
	if errDecodeIdToken != nil {
		t.Fatal(errDecodeIdToken)
	}
	accessTokenPayloadDecode, errDecodeAccessToken := base64.RawURLEncoding.DecodeString(accessTokenPayload)
	if errDecodeAccessToken != nil {
		t.Fatal(errDecodeAccessToken)
	}

	idTokenHeaderDecode, errDecodeIdTokenHeader := base64.RawURLEncoding.DecodeString(idTokenHeader)
	if errDecodeIdTokenHeader != nil {
		t.Fatal(errDecodeIdTokenHeader)
	}
	accessTokenHeaderDecode, errDecodeAccessTokenHeader := base64.RawURLEncoding.DecodeString(accessTokenHeader)
	if errDecodeAccessTokenHeader != nil {
		t.Fatal(errDecodeAccessTokenHeader)
	}
	var idTokenPayloadMap IdToken
	if err := json.Unmarshal(idTokenPayloadDecode, &idTokenPayloadMap); err != nil {
		t.Fatal(err)
	}

	var accessTokenPayloadMap AccessToken
	if err := json.Unmarshal(accessTokenPayloadDecode, &accessTokenPayloadMap); err != nil {
		t.Fatal(err)

	}

	var accessTokenHeaderStruct JWTHeader
	if err := json.Unmarshal(accessTokenHeaderDecode, &accessTokenHeaderStruct); err != nil {
		t.Fatal(err)
	}

	var idTokenHeaderStruct JWTHeader
	if err := json.Unmarshal(idTokenHeaderDecode, &idTokenHeaderStruct); err != nil {
	}

	return accessTokenPayloadMap, idTokenPayloadMap, accessTokenHeaderStruct, idTokenHeaderStruct
}

func TestTokenSvc_Issue(t *testing.T) {

	codeIns, errNewCode := code.NewCode("Mahdi", "notes", "/codeapp", "openID", "testNonce", time.Now().Add(15*time.Minute))
	if errNewCode != nil {
		t.Fatal(errNewCode)
	}
	accessTokenPayload, idTokenPayload, _, _ := prepareTestEnv(t, codeIns)
	if idTokenPayload.Nonce != "testNonce" || idTokenPayload.Aud != "notes" || idTokenPayload.Iss != "http://test" || idTokenPayload.Sub != "Mahdi" {
		t.Fatalf("id token does not have the expected values")
	}
	if accessTokenPayload.Aud != "notes" ||
		accessTokenPayload.Iss != "http://test" ||
		accessTokenPayload.Sub != "Mahdi" ||
		accessTokenPayload.Scope != "openID" ||
		accessTokenPayload.ClientID != "notes" {
		t.Fatalf("id token does not have the expected values")
	}
	if idTokenPayload.Exp-idTokenPayload.Iat != 900 {
		t.Fatalf("id token does not have the expected values - time gap between exp and iat")
	}
}

func TestTokenSvc_Issue_EmptyNonce(t *testing.T) {

	codeIns, errNewCode := code.NewCode("Mahdi", "notes", "/codeapp", "openID", "", time.Now().Add(15*time.Minute))
	if errNewCode != nil {
		t.Fatal(errNewCode)
	}
	_, idToken, _, _ := prepareTestEnv(t, codeIns)
	if idToken.Nonce != "" {
		t.Fatalf("id token does not have the expected values")
	}
}

func TestTokenSvc_Issue_Header(t *testing.T) {
	codeIns, errNewCode := code.NewCode("Mahdi", "notes", "/codeapp", "openID", "", time.Now().Add(15*time.Minute))
	if errNewCode != nil {
		t.Fatal(errNewCode)
	}
	_, _, accessTokenHeader, idTokenHeader := prepareTestEnv(t, codeIns)
	if accessTokenHeader.Alg != "RS256" || accessTokenHeader.Kid != "test-kid" {
		t.Fatalf("access token does not have the expected values - header")
	}
	if idTokenHeader.Alg != "RS256" || idTokenHeader.Kid != "test-kid" {
		t.Fatalf("id token does not have the expected values - header")
	}
}

func TestTokenSvc_verification(t *testing.T) {
	privateKey, errGenerate := rsa.GenerateKey(rand.Reader, 2048)
	if errGenerate != nil {
		t.Fatal(errGenerate)
	}
	signer := jwt.NewSigner(privateKey, "test-kid")
	tokenSvcIns, errNewTokenSvc := NewTokenSvc(signer, "http://test", 15*time.Minute)
	if errNewTokenSvc != nil {
		t.Fatal(errNewTokenSvc)
	}
	codeIns, errNewCode := code.NewCode("Mahdi", "notes", "/codeapp", "openID", "", time.Now().Add(15*time.Minute))
	if errNewCode != nil {
		t.Fatal(errNewCode)
	}
	idToken, accessToken, errIssue := tokenSvcIns.Issue(codeIns)
	if errIssue != nil {
		t.Fatal(errIssue)
	}
	idTokenSlice := strings.Split(idToken, ".")
	if len(idTokenSlice) != 3 {
		t.Fatalf("id token does not have 3 elements")
	}
	accessTokenSlice := strings.Split(accessToken, ".")
	if len(accessTokenSlice) != 3 {
		t.Fatalf("access token does not have 3 elements")
	}
	idTokenSigningInput := idTokenSlice[0] + "." + idTokenSlice[1]
	accessTokenSigningInput := accessTokenSlice[0] + "." + accessTokenSlice[1]
	idTokenSign, errDecodeIdToken := base64.RawURLEncoding.DecodeString(idTokenSlice[2])
	if errDecodeIdToken != nil {
		t.Fatal(errDecodeIdToken)
	}
	accessTokenSign, errDecodeAccessToken := base64.RawURLEncoding.DecodeString(accessTokenSlice[2])
	if errDecodeAccessToken != nil {
		t.Fatal(errDecodeAccessToken)
	}

	idTokenHash := sha256.Sum256([]byte(idTokenSigningInput))
	accessTokenHash := sha256.Sum256([]byte(accessTokenSigningInput))

	if err := rsa.VerifyPKCS1v15(&privateKey.PublicKey, crypto.SHA256, idTokenHash[:], idTokenSign); err != nil {
		t.Fatalf("verification for id token failed")
	}

	if err := rsa.VerifyPKCS1v15(&privateKey.PublicKey, crypto.SHA256, accessTokenHash[:], accessTokenSign); err != nil {
		t.Fatalf("verification for id token failed")
	}
}

func TestTokenSvc_Issue_ChangeSub(t *testing.T) {
	var idTokenIns IdToken
	privateKey, errGenerate := rsa.GenerateKey(rand.Reader, 2048)
	if errGenerate != nil {
		t.Fatal(errGenerate)
	}
	signer := jwt.NewSigner(privateKey, "test-kid")
	tokenSvcIns, errNewTokenSvc := NewTokenSvc(signer, "http://test", 15*time.Minute)
	if errNewTokenSvc != nil {
		t.Fatal(errNewTokenSvc)
	}
	codeIns, errNewCode := code.NewCode("Mahdi", "notes", "/codeapp", "openID", "", time.Now().Add(15*time.Minute))
	if errNewCode != nil {
		t.Fatal(errNewCode)
	}
	idToken, _, errIssue := tokenSvcIns.Issue(codeIns)
	if errIssue != nil {
		t.Fatal(errIssue)
	}
	idTokenSlice := strings.Split(idToken, ".")
	if len(idTokenSlice) != 3 {
		t.Fatalf("id token does not have 3 elements")
	}
	idTokenPayloadDecode, errDecode := base64.RawURLEncoding.DecodeString(idTokenSlice[1])
	if errDecode != nil {
		t.Fatal(errDecode)
	}
	if err := json.Unmarshal(idTokenPayloadDecode, &idTokenIns); err != nil {
		t.Fatalf("id token does not have the expected values")
	}
	idTokenIns.Sub = "Alireza"
	idTokenPayload, errMarshal := json.Marshal(idTokenIns)
	if errMarshal != nil {
		t.Fatal(errMarshal)
	}
	tokenInput := idTokenSlice[0] + "." + base64.RawURLEncoding.EncodeToString(idTokenPayload)
	hash := sha256.Sum256([]byte(tokenInput))
	idTokenSignDecode, errDecodeSign := base64.RawURLEncoding.DecodeString(idTokenSlice[2])
	if errDecodeSign != nil {
		t.Fatal(errDecodeSign)
	}
	err := rsa.VerifyPKCS1v15(&privateKey.PublicKey, crypto.SHA256, hash[:], idTokenSignDecode)
	if err == nil {
		t.Fatalf("id token should not have been issued")
	}
}
