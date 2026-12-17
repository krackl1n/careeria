package identity

import (
	"context"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/notification/internal/domain/recipient"
)

type UnavailableDirectory struct{}

func (UnavailableDirectory) GetEmail(context.Context, uuid.UUID) (recipient.Email, error) {
	return recipient.Email{}, ErrUnavailable
}
