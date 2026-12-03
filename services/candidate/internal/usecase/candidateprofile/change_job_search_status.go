package candidateprofile

import (
	"context"

	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	dto "github.com/krackl1n/careeria/services/candidate/internal/dto"
	events "github.com/krackl1n/careeria/services/candidate/internal/event"
)

func (s *Service) ChangeJobSearchStatus(ctx context.Context, in dto.ChangeSearchStatus) (*profile.Profile, error) {
	return s.changeProfile(ctx, in.Target, events.NewCandidateProfileChanged, func(p *profile.Profile) error {
		return p.ChangeSearchStatus(in.Status, s.now())
	})
}
