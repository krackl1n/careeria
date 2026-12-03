package resume

import (
	"context"
	"errors"
	"time"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/command"
)

func (s *Service) Reconcile(ctx context.Context, before time.Time, limit int) error {
	versions, err := s.deps.Versions.FindUnfinished(ctx, before, limit)
	if err != nil {
		return err
	}
	var failures []error
	for _, v := range versions {
		r, err := s.deps.Resumes.Get(ctx, v.Snapshot().ResumeID)
		if err != nil {
			failures = append(failures, err)
			continue
		}
		p, err := s.deps.Core.Profiles.Get(ctx, r.Snapshot().CandidateID)
		if err != nil {
			failures = append(failures, err)
			continue
		}
		o, err := s.deps.Files.Lookup(ctx, v.Snapshot().OperationID)
		if err != nil {
			failures = append(failures, errors.Join(domain.ErrDependency, err))
			continue
		}
		if !o.Resolved {
			continue
		}
		if !o.Exists {
			if err := s.expireAbsent(ctx, v.Snapshot()); err != nil {
				failures = append(failures, err)
			}
			continue
		}
		_, err = s.applyObservation(ctx, command.Target{ActorID: p.Snapshot().IdentityID, CandidateID: p.Snapshot().ID}, v.Snapshot().ID, 0, o, true)
		if err != nil && !errors.Is(err, domain.ErrState) {
			failures = append(failures, err)
		}
	}
	return errors.Join(failures...)
}
