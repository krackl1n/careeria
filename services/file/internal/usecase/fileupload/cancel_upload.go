package fileupload

import (
	"context"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/file/internal/domain/access"
	"github.com/krackl1n/careeria/services/file/internal/domain/binding"
	"github.com/krackl1n/careeria/services/file/internal/domain/cleanup"
	"github.com/krackl1n/careeria/services/file/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/file/internal/domain/uploadsession"
	"github.com/krackl1n/careeria/services/file/internal/usecase/apperr"
)

func (s *Service) CancelUpload(ctx context.Context, caller access.Caller, id uuid.UUID, expectedSession, expectedFile int64) (readmodel.Upload, error) {
	if err := caller.RequireTrusted(); err != nil {
		return readmodel.Upload{}, apperr.Domain("check cancellation caller", err)
	}
	result, err := s.readUpload(ctx, id)
	if err != nil {
		return readmodel.Upload{}, err
	}
	if err := result.RequireCaller(caller); err != nil {
		return readmodel.Upload{}, apperr.Domain("check cancellation owner", err)
	}
	if err := s.authorizer.Authorize(ctx, caller, result.Resource(), access.CancelUpload); err != nil {
		return readmodel.Upload{}, apperr.Dependency("authorize upload cancellation", err)
	}
	err = s.transactions.Do(ctx, func(tx context.Context) error {
		f, err := s.files.Lock(tx, result.File.ID)
		if err != nil {
			return err
		}
		session, err := s.sessions.Lock(tx, id)
		if err != nil {
			return err
		}
		b, err := s.bindings.Lock(tx, session.InitialBindingID)
		if err != nil {
			return err
		}
		current := readmodel.Upload{File: f, Session: session, Binding: b}
		if err := current.RequireCaller(caller); err != nil {
			return err
		}
		if session.State == uploadsession.Cancelled {
			result = current
			return nil
		}
		now := s.clock.Now()
		beforeFile, beforeSession, beforeBinding := f.Version, session.Version, b.Version
		if err := f.GuardBindingChange(expectedFile, now); err != nil {
			return err
		}
		if err := session.ExpectVersion(expectedSession); err != nil {
			return err
		}
		if err := session.Cancel(now); err != nil {
			return err
		}
		if b.Status != binding.Released {
			if _, err := b.Release(caller.Service, s.ids.New(), now); err != nil {
				return err
			}
			if err := s.bindings.Update(tx, b, beforeBinding); err != nil {
				return err
			}
		}
		if err := s.sessions.Update(tx, session, beforeSession); err != nil {
			return err
		}
		counts, err := s.bindings.CountHoldingMany(tx, []uuid.UUID{f.ID})
		if err != nil {
			return err
		}
		protected, err := s.sessions.HasOpenMany(tx, []uuid.UUID{f.ID})
		if err != nil {
			return err
		}
		if counts[f.ID] == 0 && !protected[f.ID] {
			if err := f.BeginDeleting(counts[f.ID], protected[f.ID], now); err != nil {
				return err
			}
			horizons, err := s.sessions.WriteHorizons(tx, []uuid.UUID{f.ID})
			if err != nil {
				return err
			}
			deadline := s.retention.NotBefore(horizons[f.ID], now)
			job, err := cleanup.New(s.ids.New(), f.ID, s.ids.New(), "UPLOAD_CANCELLED", deadline, now)
			if err != nil {
				return err
			}
			if err := s.jobs.Create(tx, job); err != nil {
				return err
			}
		}
		if err := s.files.Update(tx, f, beforeFile); err != nil {
			return err
		}
		result = current
		return nil
	})
	if err != nil {
		return readmodel.Upload{}, apperr.Dependency("cancel upload transaction", err)
	}
	return result, nil
}
