package user

import (
	"SSO/apperr"
	"crypto/rand"
	"encoding/hex"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

type User struct {
	ID           string
	UserName     string `json:"username"`
	Email        string `json:"email"`
	HashPassword string `json:"-"`
}

var (
	ErrNotFound           = apperr.NewError("user not found", apperr.KindUnauthorized, nil)
	ErrExists             = apperr.NewError("user already exists", apperr.KindConflict, nil)
	ErrInvalidCredentials = apperr.NewError("invalid credentials", apperr.KindUnauthorized, nil)
)

type Store interface {
	Create(User) (err error)
	FindByUsername(username string) (user User, err error)
	FindByID(ID string) (user User, err error)
}

func NewUser(userName, email, Password string) User {
	hashPassword, err := bcrypt.GenerateFromPassword([]byte(Password), 10)
	if err != nil {
		panic(err)
	}
	id, err := generateSecureString()
	if err != nil {
		panic(err)
	}
	userName = normalizeUsername(userName)
	return User{
		ID:           id,
		UserName:     userName,
		Email:        email,
		HashPassword: string(hashPassword),
	}
}

func (u *User) CheckPassword(password string) error {
	err := bcrypt.CompareHashAndPassword([]byte(u.HashPassword), []byte(password))
	if err != nil {
		return err
	}
	return nil
}

func generateSecureString() (string, error) {
	// Create a byte slice of 16 bytes
	bytes := make([]byte, 16)

	// Fill the slice with cryptographically secure random bytes
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}

	// Convert the 16 bytes to a 32-character hex string
	return hex.EncodeToString(bytes), nil
}

func normalizeUsername(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}
