package candidateprofile

import (
	"context"

	"github.com/krackl1n/careeria/services/candidate/internal/domain/command"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
)

func (s *Service) ArchiveProfile(ctx context.Context, in command.Target) (*profile.Profile, error) {
	return s.changeProfile(ctx, in, "CandidateProfileArchived", func(p *profile.Profile) error { return p.Archive(in.ExpectedProfileVersion, s.deps.Core.Now()) })
}
