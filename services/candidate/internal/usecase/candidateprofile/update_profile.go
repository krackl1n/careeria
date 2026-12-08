package candidateprofile

import (
	"context"
	"fmt"
	"time"

	uuid "github.com/google/uuid"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
)

func (s *Service) UpdateProfile(
	ctx context.Context,
	actorID uuid.UUID,
	candidateID uuid.UUID,
	expectedProfileVersion int64,
	fields []profile.PresentationField,
	values profile.Presentation,
) (*profile.Profile, error) {
	var p *profile.Profile
	err := s.deps.Transactions.Do(ctx, func(txCtx context.Context) error {
		var err error
		p, err = s.deps.Profiles.Get(txCtx, candidateID)
		if err != nil {
			return err
		}
		if err := p.RequireOwner(actorID); err != nil {
			return err
		}
		if err := p.ExpectVersion(expectedProfileVersion); err != nil {
			return err
		}

		if err := p.ReviseFields(fields, values, s.deps.Clock.Now().UTC().Truncate(time.Microsecond)); err != nil {
			return err
		}
		if err := s.deps.Profiles.Update(txCtx, p, expectedProfileVersion); err != nil {
			return err
		}
		return s.deps.Events.Publish(txCtx, "CandidateProfileChanged", p.ID, p.Version)
	})
	if err != nil {
		return nil, fmt.Errorf("update profile: %w", err)
	}
	return p, nil
}
