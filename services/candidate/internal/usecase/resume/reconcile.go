package resume

import (
	"context"
	"errors"
	"time"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	dto "github.com/krackl1n/careeria/services/candidate/internal/dto"
)

func (s *Service) Reconcile(ctx context.Context, before time.Time, limit int) error {
	versions, err := s.deps.Versions.FindUnfinished(ctx, before, limit)
	if err != nil {
		return err
	}

	var failures []error
	for _, v := range versions {
		r, err := s.deps.Resumes.Get(ctx, v.ResumeID)
		if err != nil {
			failures = append(failures, err)
			continue
		}

		p, err := s.deps.Profiles.Get(ctx, r.CandidateID)
		if err != nil {
			failures = append(failures, err)
			continue
		}

		o, err := s.deps.Files.Lookup(ctx, v.OperationID)
		if err != nil {
			failures = append(failures, errors.Join(domain.ErrDependency, err))
			continue
		}

		if !o.Resolved {
			continue
		}

		if !o.Exists {
			if err := s.expireAbsent(ctx, (*v)); err != nil {
				failures = append(failures, err)
			}

			continue
		}

		_, err = s.applyObservation(ctx, dto.Target{
			ActorID:     p.IdentityID,
			CandidateID: p.ID,
		}, v.ID, 0, o, true)
		if err != nil && !errors.Is(err, domain.ErrState) {
			failures = append(failures, err)
		}
	}

	return errors.Join(failures...)
}
