package recipient

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/identity/internal/domain/identity"
	"github.com/krackl1n/careeria/services/identity/internal/usecase/apperr"
)

type repositoryStub struct {
	entity *identity.Identity
	err    error
	calls  int
}

func (r *repositoryStub) Get(context.Context, identity.ID) (*identity.Identity, error) {
	r.calls++
	return r.entity, r.err
}

func TestGetEmail(t *testing.T) {
	for _, tt := range []struct {
		name            string
		invalidID       bool
		repositoryError error
		inactive        bool
		want            apperr.Kind
	}{
		{name: "success"}, {name: "invalid identity", invalidID: true, want: apperr.InvalidArgument}, {name: "not found", repositoryError: identity.ErrNotFound, want: apperr.NotFound}, {name: "storage unavailable", repositoryError: errors.New("private storage details"), want: apperr.Unavailable}, {name: "inactive", inactive: true, want: apperr.FailedPrecondition}, {name: "canceled", repositoryError: context.Canceled, want: apperr.Canceled},
	} {
		t.Run(tt.name, func(t *testing.T) {
			now := time.Now()
			id := identity.ID(uuid.New())
			repo := &repositoryStub{
				entity: &identity.Identity{
					ID:     id,
					Status: identity.StatusActive,
					Emails: []identity.Email{{Address: identity.EmailAddress("recipient@example.com"), IsPrimary: true, VerifiedAt: &now}},
				},
				err: tt.repositoryError,
			}
			if tt.inactive {
				repo.entity.Status = identity.StatusDisabled
			}
			service, err := NewService(repo)
			if err != nil {
				t.Fatal(err)
			}
			if tt.invalidID {
				id = identity.ID{}
			}
			address, err := service.GetEmail(t.Context(), id)
			if tt.want == "" {
				if err != nil || address != "recipient@example.com" {
					t.Fatalf("%s %v", address, err)
				}
				return
			}
			var appError *apperr.Error
			if !errors.As(err, &appError) || appError.Category() != string(tt.want) {
				t.Fatalf("want %s, got %v", tt.want, err)
			}
			if tt.invalidID && repo.calls != 0 {
				t.Fatal("invalid identity reached storage")
			}
		})
	}
}
