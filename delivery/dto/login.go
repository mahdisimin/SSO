package dto

import (
	"net/url"
	"strings"
)

type LoginRequest struct {
	Username string `form:"username"`
	Password string `form:"password"`
	ReturnTo string `form:"return_to"`
}

type LoginPage struct {
	Username string
	ReturnTo string
	Error    string
}

type MePage struct {
	Username string
}

type ValidationError struct {
	Field   string
	Message string
}

func (e ValidationError) Error() string {
	return e.Field + ": " + e.Message
}

func (l LoginRequest) Validate() error {
	if strings.TrimSpace(l.Username) == "" {
		return ValidationError{Field: "username", Message: "is required"}
	}
	if l.Password == "" {
		return ValidationError{Field: "password", Message: "is required"}
	}

	if len(l.Username) > 64 {
		return ValidationError{Field: "username", Message: "must be less than 64 characters"}
	}

	if len(l.Password) > 72 {
		return ValidationError{Field: "password", Message: "must be between 8 and 72 characters"}
	}

	return nil
}

func (l LoginRequest) ValidateReturnURL() bool {
	returnToUrl, errPars := url.Parse(l.ReturnTo)
	if errPars != nil {
		return false
	}
	if returnToUrl.Scheme != "" || returnToUrl.Host != "" || returnToUrl.Path != "/authorize" {
		return false
	}
	return true
}
