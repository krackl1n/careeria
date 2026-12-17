package identity

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestRecipientEmail(t *testing.T) {
	for _, tt := range []struct {
		name            string
		status          Status
		verified        bool
		primary         bool
		deleted         bool
		identityDeleted bool
		want            error
	}{
		{name: "active primary", status: StatusActive, verified: true, primary: true},
		{name: "unverified", status: StatusActive, primary: true, want: ErrEmailUnverified},
		{name: "secondary", status: StatusActive, verified: true, want: ErrEmailNotFound},
		{name: "deleted email", status: StatusActive, verified: true, primary: true, deleted: true, want: ErrEmailNotFound},
		{name: "pending", status: StatusPending, verified: true, primary: true, want: ErrInvalidStatus},
		{name: "disabled", status: StatusDisabled, verified: true, primary: true, want: ErrInvalidStatus},
		{name: "deleted identity", status: StatusActive, verified: true, primary: true, identityDeleted: true, want: ErrNotFound},
	} {
		t.Run(tt.name, func(t *testing.T) {
			now := time.Now()
			entity := &Identity{ID: ID(uuid.New()), Status: tt.status, Emails: []Email{{Address: EmailAddress("recipient@example.com"), IsPrimary: tt.primary}}}
			if tt.verified {
				entity.Emails[0].VerifiedAt = &now
			}
			if tt.deleted {
				entity.Emails[0].DeletedAt = &now
			}
			if tt.identityDeleted {
				entity.DeletedAt = &now
			}
			address, err := entity.RecipientEmail()
			if !errors.Is(err, tt.want) {
				t.Fatalf("want %v, got %v", tt.want, err)
			}
			if err == nil && address != "recipient@example.com" {
				t.Fatal("wrong address")
			}
		})
	}
}
