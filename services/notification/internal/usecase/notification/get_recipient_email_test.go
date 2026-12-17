package notification

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/notification/internal/domain"
	"github.com/krackl1n/careeria/services/notification/internal/domain/recipient"
	"github.com/krackl1n/careeria/services/notification/internal/usecase/apperr"
)

type directoryStub struct {
	email recipient.Email
	err   error
	calls int
}

func (d *directoryStub) GetEmail(context.Context, uuid.UUID) (recipient.Email, error) {
	d.calls++
	return d.email, d.err
}

func TestGetRecipientEmail(t *testing.T) {
	for _, tt := range []struct {
		name      string
		invalidID bool
		err       error
		want      apperr.Kind
	}{
		{name: "resolved"},
		{name: "invalid identity", invalidID: true, want: apperr.InvalidArgument},
		{name: "missing recipient", err: domain.ErrNotFound, want: apperr.NotFound},
		{name: "unverified email", err: domain.ErrEmailUnavailable, want: apperr.FailedPrecondition},
		{name: "dependency failed", err: errors.New("identity directory unavailable"), want: apperr.Unavailable},
	} {
		t.Run(tt.name, func(t *testing.T) {
			id := uuid.New()
			directory := &directoryStub{email: recipient.Email{IdentityID: id, Address: "recipient@example.com"}, err: tt.err}
			service := &Service{recipients: directory}
			if tt.invalidID {
				id = uuid.Nil
			}
			email, err := service.GetRecipientEmail(t.Context(), id)
			if tt.want == "" {
				if err != nil || email != directory.email {
					t.Fatalf("unexpected result %v %v", email, err)
				}
				return
			}
			var appError *apperr.Error
			if !errors.As(err, &appError) || appError.Category() != string(tt.want) {
				t.Fatalf("want %s, got %v", tt.want, err)
			}
			if tt.invalidID && directory.calls != 0 {
				t.Fatal("invalid identity reached directory")
			}
		})
	}
}
