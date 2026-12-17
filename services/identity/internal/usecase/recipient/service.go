package recipient

import (
	"context"
	"fmt"

	"github.com/krackl1n/careeria/services/identity/internal/domain/identity"
)

type IdentityRepository interface {
	Get(context.Context, identity.ID) (*identity.Identity, error)
}

type Service struct{ identities IdentityRepository }

func NewService(identities IdentityRepository) (*Service, error) {
	if identities == nil {
		return nil, fmt.Errorf("recipient identity repository is required")
	}
	return &Service{identities: identities}, nil
}
