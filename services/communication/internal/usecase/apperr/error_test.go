package apperr

import (
	"context"
	"errors"
	"testing"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain"
)

func TestApplicationErrorTranslation(t *testing.T) {
	for _, tt := range []struct {
		name    string
		convert func(string, error) error
		source  error
		kind    Kind
	}{
		{"invalid domain", Domain, domain.ErrInvalid, InvalidArgument},
		{"version conflict", Dependency, domain.ErrConflict, Aborted},
		{"hidden membership", Access, domain.ErrForbidden, NotFound},
		{"membership boundary", Access, domain.ErrBeforeMembership, NotFound},
		{"operation reused", Dependency, domain.ErrOperationReused, AlreadyExists},
		{"dependency outage", Dependency, errors.New("private dependency detail"), Unavailable},
		{"cancellation", Dependency, context.Canceled, Canceled},
		{"deadline", Dependency, context.DeadlineExceeded, DeadlineExceeded},
		{"invalid state", Domain, domain.ErrState, FailedPrecondition},
	} {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.convert("test operation", tt.source)
			var app *Error
			if !errors.As(err, &app) || app.Category() != string(tt.kind) {
				t.Fatalf("unexpected application error: %v", err)
			}

			if !errors.Is(err, tt.source) {
				t.Fatal("source error was lost")
			}

			wrapped := Dependency("outer operation", err)
			var outer *Error
			if !errors.As(wrapped, &outer) || outer.Code() != app.Code() {
				t.Fatal("nested translation changed category")
			}

			if app.Message() == tt.source.Error() {
				t.Fatal("internal cause exposed as public message")
			}
		})
	}
}
