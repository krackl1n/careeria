package apperr

import "fmt"

type Type uint8

const (
	TypeUnknown Type = iota
	TypeInvalidArgument
	TypeUnauthorized
	TypeForbidden
	TypeNotFound
	TypeConflict
	TypeUnavailable
	TypeInternal
	TypeAborted
	TypeAlreadyExists
	TypeCanceled
	TypeDeadlineExceeded
)

func (t Type) String() string {
	switch t {
	case TypeCanceled:
		return "canceled"
	case TypeDeadlineExceeded:
		return "deadline_exceeded"
	case TypeAborted:
		return "aborted"
	case TypeAlreadyExists:
		return "already_exists"
	case TypeInvalidArgument:
		return "invalid_argument"
	case TypeUnauthorized:
		return "unauthorized"
	case TypeForbidden:
		return "forbidden"
	case TypeNotFound:
		return "not_found"
	case TypeConflict:
		return "conflict"
	case TypeUnavailable:
		return "unavailable"
	case TypeInternal:
		return "internal"
	default:
		return "unknown"
	}
}

func (t Type) Valid() bool {
	switch t {
	case TypeCanceled, TypeDeadlineExceeded, TypeAborted, TypeAlreadyExists, TypeInvalidArgument,
		TypeUnauthorized,
		TypeForbidden,
		TypeNotFound,
		TypeConflict,
		TypeUnavailable,
		TypeInternal:
		return true
	default:
		return false
	}
}

func (t Type) GoString() string {
	return fmt.Sprintf("apperr.Type(%q)", t.String())
}
