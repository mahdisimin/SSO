package auth

import (
	"SSO/session"
	"SSO/user"
	"fmt"
)

func (s *AuthService) CheckSession(sessionID string) (user.User, error) {
	sessionIns, errSession := s.Sessions.Get(sessionID)
	if errSession != nil {
		return user.User{}, fmt.Errorf("session not found , %w", session.ErrNotFound)
	}
	userID := sessionIns.UserID
	userIns, errFindUserByID := s.Users.FindByID(userID)
	if errFindUserByID != nil {
		return user.User{}, fmt.Errorf("user not found , %w", user.ErrNotFound)
	}
	return userIns, nil
}
