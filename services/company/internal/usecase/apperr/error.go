package apperr

import (
	"fmt"
)

type Kind string

const (
	InvalidArgument    Kind = "invalid_argument"
	Unauthorized       Kind = "unauthorized"
	Forbidden          Kind = "forbidden"
	NotFound           Kind = "not_found"
	AlreadyExists      Kind = "already_exists"
	Aborted            Kind = "aborted"
	FailedPrecondition Kind = "failed_precondition"
	Unavailable        Kind = "unavailable"
	Internal           Kind = "internal"
	Canceled           Kind = "canceled"
	DeadlineExceeded   Kind = "deadline_exceeded"
)

type Error struct {
	kind    Kind
	code    string
	message string
	cause   error
}

func New(kind Kind, code, message string, cause error) *Error {
	return &Error{kind: kind, code: code, message: message, cause: cause}
}

func (e *Error) Error() string {
	if e.cause != nil {
		return fmt.Sprintf("%s: %s: %v", e.code, e.message, e.cause)
	}

	return e.code + ": " + e.message
}

func (e *Error) Unwrap() error    { return e.cause }
func (e *Error) Category() string { return string(e.kind) }
func (e *Error) Code() string     { return e.code }
func (e *Error) Message() string  { return e.message }
