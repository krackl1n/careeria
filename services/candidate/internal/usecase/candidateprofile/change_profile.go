package candidateprofile

import (
	"context"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	dto "github.com/krackl1n/careeria/services/candidate/internal/dto"
	events "github.com/krackl1n/careeria/services/candidate/internal/event"
)

func (s *Service) changeProfile(ctx context.Context, target dto.Target, factory events.Factory, change func(*profile.Profile) error) (*profile.Profile, error) {
	var result *profile.Profile
	err := s.deps.Transactions.Do(ctx, func(txCtx context.Context) error {
		p, err := s.ownedProfile(txCtx, target.ActorID, target.CandidateID)
		if err != nil {
			return err
		}

		before := p.Version
		if before != target.ExpectedProfileVersion {
			return domain.ErrConflict
		}

		if err := change(p); err != nil {
			return err
		}

		if p.Version != before {
			if err := s.deps.Profiles.Update(txCtx, p, target.ExpectedProfileVersion); err != nil {
				return err
			}

			if err := s.recordEvent(txCtx, factory, target.CandidateID, p.Version); err != nil {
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
