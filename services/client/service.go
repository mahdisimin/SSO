package client

import (
	"SSO/apperr"
	"fmt"
	"slices"
	"strings"
)

type ClnSvc struct {
	clnStore Store
}

var (
	ErrInvalid                 = apperr.NewError("client is not valid", apperr.KindInvalid, nil)
	ErrUnsupportedResponseType = apperr.NewError("unsupported response type", apperr.KindInvalid, nil)
	ErrInvalidScope            = apperr.NewError("invalid scope", apperr.KindInvalid, nil)
	ErrInvalidRequest          = apperr.NewError("invalid request", apperr.KindInvalid, nil)
	ErrInvalidClient           = apperr.NewError("invalid client", apperr.KindUnauthorized, nil)
	ErrUnsupportedGrantType    = apperr.NewError("unsupported grant type", apperr.KindInvalid, nil)
)

func NewClnService(clnStore Store) *ClnSvc {
	return &ClnSvc{clnStore: clnStore}
}

func (c *ClnSvc) Authorize(clientId, redirectUri string) error {
	cln, errFindByID := c.clnStore.FindByID(clientId)
	if errFindByID != nil {
		return fmt.Errorf("client not found : %w", ErrInvalid)
	}
	if ok := cln.AllowRedirect(redirectUri); ok == false {
		return fmt.Errorf("client found but invalid uri was sent : %w", ErrInvalid)
	}
	return nil
}

func (c *ClnSvc) ValidateReq(resType, scope string) error {
	if resType == "" {
		return fmt.Errorf("response type is empty : %w", ErrInvalidRequest)
	}
	if resType != "code" {
		return fmt.Errorf("response type is invalid : %w", ErrUnsupportedResponseType)
	}
	scopeList := strings.Fields(scope)
	if ok := slices.Contains(scopeList, "openid"); ok == false {
		return fmt.Errorf("scope list does not contain openID : %w", ErrInvalidScope)
	}

	var allowedScopes []string = []string{"openid", "profile", "email"}
	if ok := validateScope(scopeList, allowedScopes); ok == false {
		return fmt.Errorf("scope list has invalid item : %w", ErrInvalidScope)
	}
	return nil
}

func (c *ClnSvc) AuthenticateClient(id, secret string) (client *Client, err error) {
	cln, errFindClientByID := c.clnStore.FindByID(id)
	if errFindClientByID != nil {
		return nil, ErrInvalidClient
	}
	if ok := cln.CheckSecret(secret); ok == false {
		return nil, ErrInvalidClient
	}
	return &cln, nil
}

func validateScope(input, allowed []string) bool {

	allowedSet := make(map[string]struct{}, len(allowed))
	for _, v := range allowed {
		allowedSet[v] = struct{}{}
	}

	for _, v := range input {
		if _, ok := allowedSet[v]; !ok {
			return false
		}
	}
	return true
}
