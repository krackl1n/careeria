package apperr

import (
	"context"
	"errors"
	"fmt"
	"testing"

	domain "github.com/krackl1n/careeria/services/file/internal/domain"
)

func TestDomain(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  error
		kind Kind
	}{
		{"invalid", domain.ErrInvalid, InvalidArgument}, {"forbidden", domain.ErrForbidden, Forbidden},
		{"missing", domain.ErrNotFound, NotFound}, {"duplicate", domain.ErrAlreadyExists, AlreadyExists},
		{"operation mismatch", domain.ErrOperationReused, AlreadyExists}, {"version conflict", domain.ErrConflict, Aborted},
		{"lease lost", domain.ErrLeaseLost, Aborted}, {"content rejected", domain.ErrContentRejected, FailedPrecondition},
		{"checks incomplete", domain.ErrChecksIncomplete, FailedPrecondition}, {"expired", domain.ErrExpired, FailedPrecondition},
		{"canceled", context.Canceled, Canceled}, {"deadline", context.DeadlineExceeded, DeadlineExceeded},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := Domain("operation", fmt.Errorf("detail: %w", tc.err))
			var app *Error
			if !errors.As(got, &app) || app.Category() != string(tc.kind) || !errors.Is(got, tc.err) {
				t.Fatalf("error = %v", got)
			}
			if app.Code() == "" || app.Message() == "" {
				t.Fatal("application error has no public reason")
			}
		})
	}
}

func TestDependency(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  error
		kind Kind
	}{
		{"unknown dependency", errors.New("private storage URL"), Unavailable},
		{"preserve domain", domain.ErrInvalid, InvalidArgument},
		{"preserve application", New(Forbidden, "denied", "access denied", nil), Forbidden},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := Dependency("external operation", tc.err)
			var app *Error
			if !errors.As(got, &app) || app.Category() != string(tc.kind) || !errors.Is(got, tc.err) {
				t.Fatalf("error = %v", got)
			}
			if app.Message() == "private storage URL" {
				t.Fatal("internal error exposed as public message")
			}
		})
	}
}
