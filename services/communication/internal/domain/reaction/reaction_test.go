package reaction

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain"
	"github.com/krackl1n/careeria/services/communication/internal/domain/policy"
)

func TestNew(t *testing.T) {
	for _, tt := range []struct {
		name string
		code string
		want error
	}{
		{"configured", "LIKE", nil},
		{"unconfigured", "NEW_CODE", domain.ErrInvalid},
		{"malformed", "not valid", domain.ErrInvalid},
		{"empty", "", domain.ErrInvalid},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, err := New(uuid.New(), uuid.New(), tt.code, policy.Messaging{EmojiCodes: []string{"LIKE"}}, time.Now())
			if !errors.Is(err, tt.want) {
				t.Fatal(err)
			}
		})
	}
}

func TestRequireOwner(t *testing.T) {
	for _, tt := range []struct {
		name string
		own  bool
		want error
	}{
		{"own", true, nil},
		{"other", false, domain.ErrForbidden},
	} {
		t.Run(tt.name, func(t *testing.T) {
			actor := uuid.New()
			r := Reaction{IdentityID: uuid.New()}
			if tt.own {
				r.IdentityID = actor
			}

			if err := r.RequireOwner(actor); !errors.Is(err, tt.want) {
				t.Fatal(err)
			}
		})
	}
}
