package directory

import (
	"context"
	"errors"
	"fmt"
	"github.com/krackl1n/careeria/services/identity/internal/domain/identity"
	"github.com/krackl1n/careeria/services/identity/internal/usecase/apperr"
)

type IdentityRepository interface {
	CountActive(context.Context, []identity.ID) (int, error)
}
type Service struct{ identities IdentityRepository }

func NewService(r IdentityRepository) (*Service, error) {
	if r == nil {
		return nil, fmt.Errorf("directory identity repository is required")
	}
	return &Service{identities: r}, nil
}
func (s *Service) RequireActive(ctx context.Context, ids []identity.ID) error {
	if len(ids) == 0 {
		return apperr.New(apperr.InvalidArgument, "identity_directory_invalid", "identity IDs are required", nil)
	}
	seen := make(map[identity.ID]struct{}, len(ids))
	for _, id := range ids {
		if !id.IsValid() {
			return apperr.New(apperr.InvalidArgument, "identity_directory_invalid", "invalid identity ID", nil)
		}
		seen[id] = struct{}{}
	}
	if len(seen) != len(ids) {
		return apperr.New(apperr.InvalidArgument, "identity_directory_invalid", "identity IDs must be unique", nil)
	}
	count, err := s.identities.CountActive(ctx, ids)
	if err != nil {
		kind := apperr.Unavailable
		if errors.Is(err, context.Canceled) {
			kind = apperr.Canceled
		}
		if errors.Is(err, context.DeadlineExceeded) {
			kind = apperr.DeadlineExceeded
		}
		return apperr.New(kind, "identity_directory_unavailable", "identity lookup failed", fmt.Errorf("count active identities: %w", err))
	}
	if count != len(ids) {
		return apperr.New(apperr.NotFound, "identity_directory_not_found", "one or more identities are not active", nil)
	}
	return nil
}
