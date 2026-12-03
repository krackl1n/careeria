package candidateprofile

import (
	"context"

	"github.com/krackl1n/careeria/services/candidate/internal/domain/command"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
)

func (s *Service) changeProfile(ctx context.Context, target command.Target, event string, change func(*profile.Profile) error) (*profile.Profile, error) {
	var result *profile.Profile
	err := s.deps.Core.Transactions.Do(ctx, func(tx context.Context) error {
		p, err := s.deps.Core.OwnedProfile(tx, target.ActorID, target.CandidateID)
		if err != nil {
			return err
		}
		before := p.Snapshot().Version
		if err := change(p); err != nil {
			return err
		}
		if p.Snapshot().Version != before {
			if err := s.deps.Core.Profiles.Update(tx, p, target.ExpectedProfileVersion); err != nil {
				return err
			}
			if err := s.deps.Core.Event(tx, event, "CandidateProfile", target.CandidateID, p.Snapshot().Version); err != nil {
				return err
			}
		}
		result = p
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}
