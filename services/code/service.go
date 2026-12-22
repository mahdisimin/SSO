package code

import (
	"SSO/apperr"
	"errors"
	"fmt"
	"time"
)

var (
	ErrExpired      = apperr.NewError("expired code", apperr.KindUnauthorized, nil)
	ErrNotFound     = apperr.NewError("not found Key Code", apperr.KindNotFound, nil)
	ErrInvalidGrant = apperr.NewError("not found Key Code", apperr.KindInvalid, nil)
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

func (s *CodeService) Exchange(rawCode, clientID, redirectUri string) (*Code, error) {
	hashedCode := HashCode(rawCode)
	code, errConsume := s.codeStore.Consume(hashedCode)
	if errConsume != nil {
		if errors.Is(errConsume, ErrNotFound) {
			return &Code{}, fmt.Errorf("client id not found %w", ErrInvalidGrant)
		}
		return nil, errConsume
	}
	if code.ClientID != clientID {
		return &Code{}, fmt.Errorf("clientID mismatch %w", ErrInvalidGrant)
	}
	if code.RedirectURI != redirectUri {
		return &Code{}, fmt.Errorf("redirect uri mismatch %w", ErrInvalidGrant)
	}
	return code, nil
}
