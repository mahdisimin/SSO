package code

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"time"
)

type Code struct {
	UserID      string
	ClientID    string
	RedirectURI string
	Scope       string
	Nonce       string
	ExpiredAt   time.Time
}

func NewCode(userID, ClientID, RedirectURI, Scope, Nonce string, expireAt time.Time) (code *Code, err error) {
	return &Code{
		UserID:      userID,
		ClientID:    ClientID,
		RedirectURI: RedirectURI,
		Scope:       Scope,
		Nonce:       Nonce,
		ExpiredAt:   expireAt,
	}, nil

}

func NewKeyCode() (string, error) {
	var strBytes = make([]byte, 32)
	_, err := rand.Read(strBytes)
	if err != nil {
		return "", err
	}
	fmt.Println(len(strBytes))
	StrBase64 := base64.RawURLEncoding.EncodeToString(strBytes)
	fmt.Println(len(StrBase64))
	return StrBase64, nil
}

func HashCode(rawCode string) (string, error) {
	codeByte := sha256.Sum256([]byte(rawCode))
	codeString := hex.EncodeToString(codeByte[:])
	return codeString, nil
}
