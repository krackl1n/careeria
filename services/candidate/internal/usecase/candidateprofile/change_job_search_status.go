package candidateprofile

import (
	"context"

	"github.com/krackl1n/careeria/services/candidate/internal/domain/command"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
)

func (s *Service) ChangeJobSearchStatus(ctx context.Context, in command.ChangeSearchStatus) (*profile.Profile, error) {
	return s.changeProfile(ctx, in.Target, "CandidateProfileChanged", func(p *profile.Profile) error {
		return p.ChangeSearchStatus(in.ExpectedProfileVersion, in.Status, s.deps.Core.Now())
	})
}
