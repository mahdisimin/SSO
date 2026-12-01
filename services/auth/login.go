package auth

import (
	"SSO/session"
	"SSO/user"
	"errors"
	"fmt"
	"time"
)

type AuthService struct {
	Users      user.Store
	Sessions   session.Store
	sessionTTL time.Duration
}

func NewAuthService(users user.Store, sessions session.Store, sessionTTL time.Duration) AuthService {
	return AuthService{
		Users:      users,
		Sessions:   sessions,
		sessionTTL: sessionTTL,
	}
}

func (s *AuthService) Login(userName string, password string) (session.Session, error) {
	userIns, errFindUser := s.Users.FindByUsername(userName)
	if errFindUser != nil {
		if errors.Is(errFindUser, user.ErrNotFound) {
			return session.Session{}, fmt.Errorf("user not found ,%w", user.ErrInvalidCredentials)
		}
		return session.Session{}, fmt.Errorf("unknown error ,%w", errFindUser)

	}

	if err := userIns.CheckPassword(password); err != nil {
		return session.Session{}, fmt.Errorf("wrong password ,%w", user.ErrInvalidCredentials)
	}

	sessionIns, errSession := session.NewSession(userIns.ID, s.sessionTTL)
	if errSession != nil {
		return session.Session{}, fmt.Errorf("error on create a session , %w", errSession)
	}
	if err := s.Sessions.Create(sessionIns); err != nil {
		return session.Session{}, fmt.Errorf("error on store a session , %w", err)
	}

	return sessionIns, nil
}
