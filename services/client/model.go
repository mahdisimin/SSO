package client

import (
	"SSO/apperr"
	"slices"

	"golang.org/x/crypto/bcrypt"
)

type TypeClient string

const (
	TypeConfidential TypeClient = "confidential"
	TypePublic       TypeClient = "public"
)

var (
	ErrorNotFound = apperr.NewError("client Not Found", apperr.KindNotFound, nil)
	ErrorExists   = apperr.NewError("client already exists", apperr.KindConflict, nil)
)

type Store interface {
	Create(c *Client) error
	FindByID(id string) (Client, error)
}

type Client struct {
	ID           string     `json:"id"`
	Name         string     `json:"name"`
	SecretHash   string     `json:"secretHash"`
	RedirectUris []string   `json:"redirectUris"`
	Type         TypeClient `json:"type"`
}

func NewClient(id, name, secret string, redirectUris []string, clientType TypeClient) (client *Client, err error) {
	secretHash, errHash := bcrypt.GenerateFromPassword([]byte(secret), 10)
	if errHash != nil {
		return nil, errHash
	}
	if clientType == TypePublic {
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

func (c *Client) CheckSecret(secret string) bool {
	if c.Type == TypePublic {
		return false
	}
	if err := bcrypt.CompareHashAndPassword([]byte(c.SecretHash), []byte(secret)); err != nil {
		return false
	}
	return true
}

func (c *Client) AllowRedirect(clientUri string) bool {
	//for _ , uri := range c.RedirectUris {
	//	if clientUri == uri {
	//		return true
	//	}
	//}
	//return false
	return slices.Contains(c.RedirectUris, clientUri)

}
