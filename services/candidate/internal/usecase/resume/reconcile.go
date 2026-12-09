package resume

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	cleanup "github.com/krackl1n/careeria/services/candidate/internal/domain/resumecleanup"
)

func (s *Service) Reconcile(ctx context.Context, before time.Time, limit int) error {
	versions, err := s.deps.Versions.FindUnfinished(ctx, before, limit)
	if err != nil {
		return apperr.Wrap("resume.Reconcile", err)
	}

	if len(versions) == 0 {
		return nil
	}
	ids := make([]uuid.UUID, len(versions))
	for i, v := range versions {
		ids[i] = v.ID
	}
	bindings, err := s.deps.Bindings.GetMany(ctx, ids)
	if err != nil {
		return fmt.Errorf("read reconciliation bindings: %w", err)
	}
	byVersion := make(map[uuid.UUID]cleanup.Binding, len(bindings))
	for _, b := range bindings {
		byVersion[b.ResumeVersionID] = b
	}
	var failures []error
	for _, v := range versions {
		binding, found := byVersion[v.ID]
		if !found {
			failures = append(failures, fmt.Errorf("reconcile upload: %w", domain.ErrNotFound))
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
			if err := s.deps.Uploads.Expire(ctx, binding.CandidateID, (*v)); err != nil {
				failures = append(failures, err)
			}

			continue
		}

		_, err = s.deps.Uploads.Apply(ctx, binding.IdentityID, binding.CandidateID, 0, v.ID, 0, o, true)
		if err != nil && !errors.Is(err, domain.ErrState) {
			failures = append(failures, err)
		}
	}

	return errors.Join(failures...)
}
