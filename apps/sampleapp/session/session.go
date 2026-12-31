package session

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"time"
)

// Session is what the APP remembers about one browser — not the SSO's session.
// Before login it carries the pending State and Nonce; after login, the user.
type Session struct {
	ID        string
	State     string   // sent to /authorize, must come back on /callback
	Nonce     string   // sent to /authorize, must come back inside the ID Token
	Sub       string   // user id from the ID Token; empty = not logged in
	Items     []string // this demo app's own data (notes / calendar entries)
	ExpiresAt time.Time
}

type Store interface {
	Create(session Session) error
	Get(id string) (Session, error)
	Save(session Session) error
	Delete(id string) error
}

var ErrNotFound = errors.New("session not found")

func NewSession(ttl time.Duration) (Session, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return Session{}, err
	}
	return Session{
		ID:        base64.RawURLEncoding.EncodeToString(b),
		ExpiresAt: time.Now().Add(ttl),
	}, nil
}
