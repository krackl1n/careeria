package postgres

import (
	"errors"
	"fmt"
	"log/slog"
)

type ErrorMapping struct {
	NotFound      error
	AlreadyExists error
	Conflict      error
	Invalid       error
	Canceled      error
	Deadline      error
	Unavailable   error
}

func (m ErrorMapping) Translate(operation string, err error) error {
	if err == nil {
		return nil
	}
	var mapped error
	switch ClassifyError(err) {
	case ErrorNotFound:
		mapped = m.NotFound
	case ErrorAlreadyExists:
		mapped = m.AlreadyExists
	case ErrorSerialization:
		mapped = m.Conflict
	case ErrorReference, ErrorConstraint:
		mapped = m.Invalid
	case ErrorCanceled:
		mapped = m.Canceled
	case ErrorDeadline:
		mapped = m.Deadline
	default:
		for _, known := range []error{m.NotFound, m.AlreadyExists, m.Conflict, m.Invalid, m.Canceled, m.Deadline, m.Unavailable} {
			if known != nil && errors.Is(err, known) {
				mapped = known
				break
			}
		}
	}
	if mapped == nil {
		slog.Error("postgres operation failed", "operation", operation, "error", err)
		mapped = m.Unavailable
		if mapped == nil {
			mapped = ErrOperationFailed
		}
	}
	return fmt.Errorf("%s: %w", operation, mapped)
}

var ErrOperationFailed = errors.New("database operation failed")
