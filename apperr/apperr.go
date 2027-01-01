package apperr

import (
	"errors"
)

type Kind int

const (
	KindInternal Kind = iota
	KindInvalid
	KindUnauthorized
	KindForbidden
	KindNotFound
	KindConflict
	KindNone
	KindTooManyRequests
)

type Error struct {
	kind    Kind
	Message string
	Err     error
}

func NewError(msg string, kind Kind, err error) *Error {
	return &Error{
		kind:    kind,
		Message: msg,
		Err:     err,
	}
}
func (e *Error) Error() string {
	if e.Err != nil {
		return e.Message + ":" + e.Err.Error()
	}
	return e.Message
}

func (e *Error) Unwrap() error {
	return e.Err
}

func KindOf(err error) Kind {
	var e *Error
	if err == nil {
		return KindNone
	} else if errors.As(err, &e) {
		return e.kind
	}
	return KindInternal
}
