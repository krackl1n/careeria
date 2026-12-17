package apperr_test

import (
	"context"
	"errors"
	"testing"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain"
	"github.com/krackl1n/careeria/services/assessment/internal/usecase/apperr"
)

func TestDomain(t *testing.T) {
	for _, tc := range []struct {
		name   string
		source error
		kind   apperr.Kind
		code   string
	}{
		{name: "invalid", source: domain.ErrInvalid, kind: apperr.InvalidArgument, code: "assessment_invalid_input"},
		{name: "version", source: domain.ErrVersionConflict, kind: apperr.Aborted, code: "assessment_version_conflict"},
		{name: "expired", source: domain.ErrExpired, kind: apperr.FailedPrecondition, code: "assessment_expired"},
		{name: "not ready", source: domain.ErrNotReady, kind: apperr.FailedPrecondition, code: "assessment_not_ready"},
		{name: "canceled", source: context.Canceled, kind: apperr.Canceled, code: "assessment_canceled"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := apperr.Domain("operation", tc.source)
			var app *apperr.Error
			if !errors.As(err, &app) || app.Category() != string(tc.kind) || app.Code() != tc.code || !errors.Is(err, tc.source) {
				t.Fatalf("error=%v", err)
			}
		})
	}
}

func TestDependency(t *testing.T) {
	for _, tc := range []struct {
		name   string
		source error
		kind   apperr.Kind
	}{
		{name: "unavailable", source: errors.New("private connection detail"), kind: apperr.Unavailable},
		{name: "context timeout", source: context.DeadlineExceeded, kind: apperr.DeadlineExceeded},
		{name: "nested application error preserved", source: apperr.New(apperr.AlreadyExists, "operation_reused", "creation key changed", nil), kind: apperr.AlreadyExists},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := apperr.Dependency("operation", tc.source)
			var app *apperr.Error
			if !errors.As(err, &app) || app.Category() != string(tc.kind) {
				t.Fatalf("error=%v", err)
			}

			if app.Message() == tc.source.Error() {
				t.Fatal("internal error leaked through public message")
			}
		})
	}
}
