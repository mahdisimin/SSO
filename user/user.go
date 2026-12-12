package user

import (
	"SSO/apperr"
	"SSO/pkg"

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
	id, err := pkg.GenerateSecureString()
	if err != nil {
		panic(err)
	}
	userName = pkg.NormalizeString(userName)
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
