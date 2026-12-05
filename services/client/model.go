package client

import (
	"SSO/pkg"

	"golang.org/x/crypto/bcrypt"
)

type TypeClient string

const (
	TypeConfidential TypeClient = "confidential"
	TypePublic       TypeClient = "public"
)

type Store interface {
	Create(c Client) error
	FindByID(id string) (Client, error)
	FindByUri(uri string) (Client, error)
}

type Client struct {
	ID           string     `json:"id"`
	Name         string     `json:"name"`
	SecretHash   string     `json:"secretHash"`
	RedirectUris []string   `json:"redirectUris"`
	Type         TypeClient `json:"type"`
}

func NewClient(name, secret string, redirectUris []string, clientType TypeClient) (client *Client, err error) {
	secretHash, errHash := bcrypt.GenerateFromPassword([]byte(secret), 10)
	if errHash != nil {
		return nil, errHash
	}
	id, errGSS := pkg.GenerateSecureString()
	if errGSS != nil {
		return nil, errGSS
	}
	if clientType == TypeConfidential {
		return &Client{
			ID:           id,
			Name:         name,
			SecretHash:   "",
			RedirectUris: redirectUris,
			Type:         clientType,
		}, nil
	}
	return &Client{
		ID:           id,
		Name:         name,
		SecretHash:   string(secretHash),
		RedirectUris: redirectUris,
		Type:         clientType,
	}, nil

}
