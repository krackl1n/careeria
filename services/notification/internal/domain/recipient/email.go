package recipient

import (
	"fmt"
	"net/mail"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/notification/internal/domain"
)

type Email struct {
	IdentityID uuid.UUID
	Address    string
}

func NewEmail(identityID uuid.UUID, address string) (Email, error) {
	parsed, err := mail.ParseAddress(address)
	if identityID == uuid.Nil || err != nil || parsed.Address != address || len(address) > 320 {
		return Email{}, fmt.Errorf("%w: invalid recipient email", domain.ErrInvalid)
	}
	return Email{IdentityID: identityID, Address: address}, nil
}
