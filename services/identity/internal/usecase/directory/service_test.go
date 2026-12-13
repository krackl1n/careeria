package directory

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/services/identity/internal/domain/identity"
	"github.com/krackl1n/careeria/services/identity/internal/usecase/apperr"
)

type repositoryStub struct {
	count int
	err   error
	calls int
}

func (r *repositoryStub) CountActive(context.Context, []identity.ID) (int, error) {
	r.calls++
	return r.count, r.err
}

func TestRequireActive(t *testing.T) {
	for _, tc := range []struct {
		name      string
		count     int
		err       error
		invalid   bool
		duplicate bool
		want      apperr.Kind
	}{
		{name: "active", count: 2},
		{name: "missing or inactive", count: 1, want: apperr.NotFound},
		{name: "cancelled", err: context.Canceled, want: apperr.Canceled},
		{name: "deadline", err: context.DeadlineExceeded, want: apperr.DeadlineExceeded},
		{name: "storage unavailable", err: errors.New("private details"), want: apperr.Unavailable},
		{name: "invalid identity", invalid: true, want: apperr.InvalidArgument},
		{name: "duplicate identity", duplicate: true, want: apperr.InvalidArgument},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &repositoryStub{count: tc.count, err: tc.err}
			service, err := NewService(repo)
			if err != nil {
				t.Fatal(err)
			}
			ids := []identity.ID{identity.ID(uuid.New()), identity.ID(uuid.New())}
			if tc.invalid {
				ids[0] = identity.ID{}
			}
			if tc.duplicate {
				ids[1] = ids[0]
			}
			err = service.RequireActive(t.Context(), ids)
			if tc.want == "" {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			var app *apperr.Error
			if !errors.As(err, &app) || app.Category() != string(tc.want) {
				t.Fatalf("unexpected result %v", err)
			}
			if (tc.invalid || tc.duplicate) && repo.calls != 0 {
				t.Fatal("invalid input reached database")
			}
		})
	}
}
