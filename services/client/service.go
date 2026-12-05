package client

import (
	"SSO/apperr"
	"errors"

	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	client *Client
	store  Store
}

var (
	ErrorNotFound = apperr.NewError("client Not Found", apperr.KindNotFound, nil)
	ErrorExists   = apperr.NewError("client already exists", apperr.KindConflict, nil)
)

func NewClientService(store Store, client *Client) *Service {
	return &Service{
		client: client,
		store:  store,
	}
}

func (s *Service) AllowRedirect(clientUri string) bool {
	_, err := s.store.FindByUri(clientUri)
	if err != nil {
		if errors.Is(err, ErrorNotFound) {
			return false
		}
	}
	return true
}

func (s *Service) CheckSecret(secret string) bool {
	if s.client.Type == TypeConfidential {
		return false
	}
	if err := bcrypt.CompareHashAndPassword([]byte(secret), []byte(s.client.SecretHash)); err != nil {
		return false
	}
	return true
}
