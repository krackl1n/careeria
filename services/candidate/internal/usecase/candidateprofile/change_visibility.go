package candidateprofile

import (
	"context"

	"github.com/krackl1n/careeria/services/candidate/internal/domain/command"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
)

func (s *Service) ChangeVisibility(ctx context.Context, in command.ChangeVisibility) (*profile.Profile, error) {
	return s.changeProfile(ctx, in.Target, "CandidateVisibilityChanged", func(p *profile.Profile) error {
		return p.ChangeVisibility(in.ExpectedProfileVersion, in.Visibility, in.Contacts, s.deps.Core.Now())
	})
}
