package filecheck

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/file/internal/domain"
	"github.com/krackl1n/careeria/services/file/internal/domain/check"
	"github.com/krackl1n/careeria/services/file/internal/domain/file"
	"github.com/krackl1n/careeria/services/file/internal/domain/storage"
	"github.com/krackl1n/careeria/services/file/internal/usecase/apperr"
)

func (s *Service) CheckFile(ctx context.Context, sessionID uuid.UUID) (*file.File, error) {
	session, err := s.sessions.GetByID(ctx, sessionID)
	if err != nil {
		return nil, apperr.Dependency("read check session", err)
	}
	f, err := s.files.GetByID(ctx, session.FileID)
	if err != nil {
		return nil, apperr.Dependency("read check file", err)
	}
	p, err := s.policies.ForPurpose(f.Purpose)
	if err != nil {
		return nil, apperr.Domain("resolve inspection policy", err)
	}
	if err := p.Validate(); err != nil {
		return nil, apperr.Domain("validate inspection policy", err)
	}
	var running []*check.Check
	err = s.transactions.Do(ctx, func(tx context.Context) error {
		current, err := s.files.Lock(tx, f.ID)
		if err != nil {
			return err
		}
		session, err := s.sessions.Lock(tx, sessionID)
		if err != nil {
			return err
		}
		b, err := s.bindings.Lock(tx, session.InitialBindingID)
		if err != nil {
			return err
		}
		if err := session.RequireCompleted(); err != nil {
			return err
		}
		if current.State == file.Ready || current.State == file.Rejected {
			f = current
			return nil
		}
		if err := current.RequireChecking(); err != nil {
			return err
		}
		if err := b.RequireOwner(current.ID, session.CallerService); err != nil {
			return err
		}
		if err := b.RequirePending(); err != nil {
			return err
		}
		beforeInspection := current.Version
		if err := current.RecordInspection(s.clock.Now()); err != nil {
			return err
		}
		if err := s.files.Update(tx, current, beforeInspection); err != nil {
			return err
		}
		latest, err := s.checks.ListLatest(tx, current.ID, current.StorageVersionID)
		if err != nil {
			return err
		}
		byType := make(map[check.Type]*check.Check, len(latest))
		for _, c := range latest {
			byType[c.Type] = c
		}
		var created, started []*check.Check
		var expected []check.Status
		now := s.clock.Now()
		for _, kind := range p.RequiredChecks() {
			c := byType[kind]
			if c == nil || c.Status == check.Error {
				c, err = check.New(s.ids.New(), current.ID, s.ids.New(), kind, current.StorageVersionID, now)
				if err != nil {
					return err
				}
				if err := c.Start(now); err != nil {
					return err
				}
				created = append(created, c)
			} else if c.Status == check.Pending {
				if err := c.Start(now); err != nil {
					return err
				}
				started = append(started, c)
				expected = append(expected, check.Pending)
			}
			running = append(running, c)
		}
		if err := s.checks.CreateMany(tx, created); err != nil {
			return err
		}
		if err := s.checks.UpdateMany(tx, started, expected); err != nil {
			return err
		}
		f = current
		return nil
	})
	if err != nil {
		return nil, apperr.Dependency("start file checks", err)
	}
	if f.State == file.Ready {
		return f, nil
	}
	if f.State == file.Rejected {
		return f, apperr.Domain("file rejected by checks", domain.ErrContentRejected)
	}
	inspectionCtx, cancel := context.WithTimeout(ctx, s.cfg.InspectionTimeout)
	defer cancel()
	object := storage.Object{Key: f.StorageObjectKey, VersionID: f.StorageVersionID}
	actual, inspectionErr := s.inspector.Inspect(inspectionCtx, object)
	if inspectionErr == nil {
		inspectionErr = actual.Validate()
	}
	outcomes := make(map[uuid.UUID]check.Outcome, len(running))
	var dependencyErrors []error
	if inspectionErr != nil {
		dependencyErrors = append(dependencyErrors, fmt.Errorf("inspect pinned content: %w", inspectionErr))
	}
	for _, c := range running {
		if c.Status != check.Running {
			continue
		}
		outcome := check.Outcome{Status: check.Error, Code: "INSPECTION_UNAVAILABLE"}
		if errors.Is(inspectionErr, domain.ErrContentRejected) && c.Type == check.Size {
			outcome = check.Outcome{Status: check.Failed, Code: "SIZE_NOT_ALLOWED"}
		}
		if inspectionErr == nil {
			if c.Type.ContentCheck() {
				status, code, err := p.Evaluate(c.Type, actual, f.Declared)
				if err != nil {
					return nil, apperr.Domain("evaluate content evidence", err)
				}
				outcome = check.Outcome{Status: status, Code: code}
			} else {
				var scanErr error
				outcome, scanErr = s.scanner.Check(inspectionCtx, object, c.Type, c.OperationID)
				if scanErr != nil {
					dependencyErrors = append(dependencyErrors, fmt.Errorf("scan %s: %w", c.Type, scanErr))
					outcome = check.Outcome{Status: check.Error, Code: "SCANNER_UNAVAILABLE"}
				} else if err := outcome.Validate(); err != nil {
					dependencyErrors = append(dependencyErrors, err)
					outcome = check.Outcome{Status: check.Error, Code: "SCANNER_INVALID_RESULT"}
				}
			}
		}
		outcomes[c.ID] = outcome
	}
	err = s.transactions.Do(ctx, func(tx context.Context) error {
		current, err := s.files.Lock(tx, f.ID)
		if err != nil {
			return err
		}
		session, err := s.sessions.Lock(tx, sessionID)
		if err != nil {
			return err
		}
		b, err := s.bindings.Lock(tx, session.InitialBindingID)
		if err != nil {
			return err
		}
		if err := session.RequireCompleted(); err != nil {
			return err
		}
		if current.State == file.Ready || current.State == file.Rejected {
			f = current
			return nil
		}
		if err := current.RequireChecking(); err != nil {
			return err
		}
		if current.StorageVersionID != object.VersionID {
			return domain.ErrObjectVersion
		}
		if err := b.RequirePending(); err != nil {
			return err
		}
		latest, err := s.checks.ListLatest(tx, current.ID, current.StorageVersionID)
		if err != nil {
			return err
		}
		var completed []*check.Check
		var expected []check.Status
		now := s.clock.Now()
		for _, c := range latest {
			if c.Status != check.Running {
				continue
			}
			outcome, ok := outcomes[c.ID]
			if !ok {
				return fmt.Errorf("%w: newer check attempt is running", domain.ErrConflict)
			}
			if err := c.Finish(outcome.Status, outcome.Code, now); err != nil {
				return err
			}
			completed = append(completed, c)
			expected = append(expected, check.Running)
		}
		if err := s.checks.UpdateMany(tx, completed, expected); err != nil {
			return err
		}
		beforeFile, beforeBinding := current.Version, b.Version
		changed, err := current.ConcludeChecks(actual, latest, p, now)
		if err != nil {
			return err
		}
		if changed {
			if current.State == file.Ready {
				if err := b.Activate(now); err != nil {
					return err
				}
				if err := s.bindings.Update(tx, b, beforeBinding); err != nil {
					return err
				}
			}
			if err := s.files.Update(tx, current, beforeFile); err != nil {
				return err
			}
		}
		f = current
		return nil
	})
	if err != nil {
		return nil, apperr.Dependency("conclude file checks", err)
	}
	if f.State == file.Rejected {
		return f, apperr.Domain("file rejected by checks", domain.ErrContentRejected)
	}
	if f.State != file.Ready {
		if len(dependencyErrors) > 0 {
			return f, apperr.New(apperr.Unavailable, "file_inspection_unavailable", "file inspection could not be completed", errors.Join(dependencyErrors...))
		}
		return f, apperr.Domain("file checks incomplete", domain.ErrChecksIncomplete)
	}
	return f, nil
}
