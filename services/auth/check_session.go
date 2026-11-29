package auth

import (
	"SSO/session"
	"SSO/user"
)

func (s *AuthService) CheckSession(sessionID string) (user.User, error) {
	sessionIns, errSession := s.Sessions.Get(sessionID)
	if errSession != nil {
		return user.User{}, session.ErrNotFound
	}
	userID := sessionIns.UserID
	userIns, errFindUserByID := s.Users.FindByID(userID)
	if errFindUserByID != nil {
		return user.User{}, user.ErrNotFound
	}
	return userIns, nil
}
