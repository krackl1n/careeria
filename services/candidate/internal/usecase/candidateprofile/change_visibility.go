package candidateprofile

import (
	"context"

	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	dto "github.com/krackl1n/careeria/services/candidate/internal/dto"
	events "github.com/krackl1n/careeria/services/candidate/internal/event"
)

func (s *Service) ChangeVisibility(ctx context.Context, in dto.ChangeVisibility) (*profile.Profile, error) {
	return s.changeProfile(ctx, in.Target, events.NewCandidateVisibilityChanged, func(p *profile.Profile) error {
		return p.ChangeVisibility(in.Visibility, in.Contacts, s.now())
	})
}
