package candidateprofile

import (
	"context"

	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	dto "github.com/krackl1n/careeria/services/candidate/internal/dto"
	events "github.com/krackl1n/careeria/services/candidate/internal/event"
)

func (s *Service) ArchiveProfile(ctx context.Context, in dto.Target) (*profile.Profile, error) {
	return s.changeProfile(ctx, in, events.NewCandidateProfileArchived, func(p *profile.Profile) error { return p.Archive(s.now()) })
}
