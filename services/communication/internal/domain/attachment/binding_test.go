package attachment

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain"
	"github.com/krackl1n/careeria/services/communication/internal/domain/policy"
)

func TestBindingRequireFor(t *testing.T) {
	for _, tt := range []struct {
		name    string
		foreign bool
		purpose string
		ready   bool
		want    error
	}{
		{"valid", false, "message_attachment", true, nil},
		{"foreign owner", true, "message_attachment", true, domain.ErrForbidden},
		{"wrong purpose", false, "candidate_resume", true, domain.ErrInvalid},
		{"not ready", false, "message_attachment", false, domain.ErrState},
	} {
		t.Run(tt.name, func(t *testing.T) {
			sender := uuid.New()
			a, err := New(uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New(), "file.pdf", "application/pdf", 100, time.Now())
			if err != nil {
				t.Fatal(err)
			}
			owner := sender
			if tt.foreign {
				owner = uuid.New()
			}
			b := Binding{Attachment: a, OwnerIdentityID: owner, Purpose: tt.purpose, Ready: tt.ready}
			err = b.RequireFor(sender, policy.Messaging{AllowedFilePurposes: []string{"message_attachment"}})
			if !errors.Is(err, tt.want) {
				t.Fatal(err)
			}
		})
	}
}
