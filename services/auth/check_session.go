package auth

import (
	"SSO/user"
	"fmt"
)

func (s *AuthService) CheckSession(sessionID string) (user.User, error) {
	sessionIns, errSession := s.Sessions.Get(sessionID)
	if errSession != nil {
		return user.User{}, fmt.Errorf("error on get session: %w", errSession)
	}
	userID := sessionIns.UserID
	userIns, errFindUserByID := s.Users.FindByID(userID)
	if errFindUserByID != nil {
		return user.User{}, fmt.Errorf("error on get user , %w", errFindUserByID)
	}
	return userIns, nil
}
