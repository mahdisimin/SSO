package client

import (
	"SSO/apperr"
	"fmt"
)

type ClnSvc struct {
	clnStore Store
}

var (
	ErrInvalid = apperr.NewError("client is not valid", apperr.KindInvalid, nil)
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
