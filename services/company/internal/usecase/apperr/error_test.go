package apperr

import (
	"context"
	"errors"
	"fmt"
	"testing"

	domain "github.com/krackl1n/careeria/services/company/internal/domain"
)

func TestDomain(t *testing.T) {
	for _, tc := range []struct {
		name  string
		cause error
		want  Kind
	}{
		{name: "invalid", cause: domain.ErrInvalid, want: InvalidArgument},
		{name: "forbidden", cause: domain.ErrForbidden, want: Forbidden},
		{name: "version", cause: domain.ErrVersionConflict, want: Aborted},
		{name: "last owner", cause: domain.ErrLastOwner, want: FailedPrecondition},
		{name: "state", cause: domain.ErrState, want: FailedPrecondition},
		{name: "missing", cause: domain.ErrNotFound, want: NotFound},
		{name: "duplicate", cause: domain.ErrAlreadyExists, want: AlreadyExists},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := Domain("operation", fmt.Errorf("domain transition: %w", tc.cause))
			var app *Error
			if !errors.As(err, &app) || app.Category() != string(tc.want) || !errors.Is(err, tc.cause) || app.Code() == "" || app.Message() == "" {
				t.Fatalf("unexpected application error %v", err)
			}
		})
	}
}

func TestPersistence(t *testing.T) {
	for _, tc := range []struct {
		name  string
		cause error
		want  Kind
	}{
		{name: "version conflict", cause: domain.ErrVersionConflict, want: Aborted},
		{name: "not found", cause: domain.ErrNotFound, want: NotFound},
		{name: "already exists", cause: domain.ErrAlreadyExists, want: AlreadyExists},
		{
			name:  "application error is preserved",
			cause: New(FailedPrecondition, "code", "message", nil),
			want:  FailedPrecondition,
		},
		{name: "connection failure", cause: errors.New("connection failed"), want: Unavailable},
		{name: "cancel", cause: context.Canceled, want: Canceled},
		{name: "deadline", cause: context.DeadlineExceeded, want: DeadlineExceeded},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := Persistence("save operation", tc.cause)
			var app *Error
			if !errors.As(err, &app) || app.Category() != string(tc.want) || !errors.Is(err, tc.cause) {
				t.Fatalf("unexpected persistence error %v", err)
			}
		})
	}
}

func TestAuthorization(t *testing.T) {
	for _, tc := range []struct {
		name  string
		cause error
		want  Kind
	}{
		{name: "permission denied", cause: domain.ErrForbidden, want: Forbidden},
		{name: "dependency unavailable", cause: errors.New("identity offline"), want: Unavailable},
		{name: "canceled", cause: context.Canceled, want: Canceled},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := Authorization("authorize operation", tc.cause)
			var app *Error
			if !errors.As(err, &app) || app.Category() != string(tc.want) {
				t.Fatalf("unexpected authorization error %v", err)
			}
		})
	}
}
