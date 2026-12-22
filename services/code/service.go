package code

import (
	"SSO/apperr"
	"time"
)

var (
	ErrExpired  = apperr.NewError("expired code", apperr.KindUnauthorized, nil)
	ErrNotFound = apperr.NewError("not found Key Code", apperr.KindNotFound, nil)
)

type CodeService struct {
	codeStore Store
}

type Store interface {
	Create(key string, code *Code) error
	Consume(code string) (*Code, error)
}

func NewCodeService(store Store) *CodeService {
	return &CodeService{
		codeStore: store,
	}
}

func (s *CodeService) SaveCode(userID, clientID, redirectURI, scope, nonce string, expiredAt time.Time) (string, error) {
	// creat store key
	keyCode, errKeyCode := NewKeyCode()
	if errKeyCode != nil {
		return "", errKeyCode
	}
	keyCodeHash := HashCode(keyCode)
	// create store value
	codeIns, errNewCode := NewCode(userID, clientID, redirectURI, scope, nonce, expiredAt)
	if errNewCode != nil {
		return "", errNewCode
	}
	// store the key value
	if errCreate := s.codeStore.Create(keyCodeHash, codeIns); errCreate != nil {
		return "", errCreate
	}
	return keyCode, nil
}
