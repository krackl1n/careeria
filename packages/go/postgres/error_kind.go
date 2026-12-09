package postgres

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5"
)

type ErrorKind uint8

const (
	ErrorUnknown ErrorKind = iota
	ErrorNotFound
	ErrorAlreadyExists
	ErrorReference
	ErrorConstraint
	ErrorSerialization
	ErrorCanceled
	ErrorDeadline
)

func ClassifyError(err error) ErrorKind {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrorNotFound
	}
	if errors.Is(err, context.Canceled) {
		return ErrorCanceled
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return ErrorDeadline
	}
	if pg := AsPgError(err); pg != nil {
		switch pg.Code {
		case "23505":
			return ErrorAlreadyExists
		case "23503":
			return ErrorReference
		case "23514", "23502", "22003", "22001", "22P02":
			return ErrorConstraint
		case "40001", "40P01":
			return ErrorSerialization
		}
	}
	return ErrorUnknown
}
