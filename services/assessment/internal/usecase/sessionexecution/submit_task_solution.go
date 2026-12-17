package sessionexecution

import (
	"context"
	"errors"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/access"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/event"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/runnerjob"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/submission"
	"github.com/krackl1n/careeria/services/assessment/internal/usecase/apperr"
)

func (s *Service) SubmitTaskSolution(
	ctx context.Context,
	actorID, sessionID, taskID, requestID uuid.UUID,
	expected int64,
	language, sourceCode string,
) (readmodel.SubmissionResult, int64, error) {
	if actorID == uuid.Nil {
		return readmodel.SubmissionResult{}, 0, apperr.New(apperr.Unauthorized, "assessment_identity_required", "trusted identity is required", nil)
	}

	scope, err := s.view.GetScope(ctx, sessionID)
	if err != nil {
		return readmodel.SubmissionResult{}, 0, apperr.Dependency("load session scope", err)
	}

	if err := s.authorizer.Authorize(ctx, actorID, scope, access.ExecuteSession); err != nil {
		return readmodel.SubmissionResult{}, 0, apperr.Access("authorize session", err)
	}

	candidateID, err := s.candidates.OwnedCandidateID(ctx, actorID)
	if err != nil {
		return readmodel.SubmissionResult{}, 0, apperr.Access("resolve candidate identity", err)
	}

	if requestID == uuid.Nil {
		return readmodel.SubmissionResult{}, 0, apperr.Domain("submission request ID", domain.ErrInvalid)
	}

	hash, err := s.hasher.HashSubmission(actorID, sessionID, taskID, language, sourceCode)
	if err != nil {
		return readmodel.SubmissionResult{}, 0, apperr.New(apperr.Internal, "assessment_request_hash_failed", "could not hash solution attributes", err)
	}

	var result readmodel.SubmissionResult
	var version int64
	err = s.creationRetry.Do(ctx, func(attempt context.Context) error {
		return s.transactions.Do(attempt, func(tx context.Context) error {
			current, err := s.sessions.Lock(tx, sessionID)
			if err != nil {
				return apperr.Dependency("lock session", err)
			}

			if err := current.RequireCandidate(candidateID); err != nil {
				return apperr.Access("session candidate", err)
			}

			id, stored, err := s.requests.GetSubmission(tx, requestID)
			if err == nil {
				if stored != hash {
					return apperr.New(apperr.AlreadyExists, "assessment_request_reused", "creation key was used with different attributes", nil)
				}

				entity, err := s.submissions.GetByID(tx, sessionID, id)
				if err != nil {
					return apperr.Dependency("read created submission", err)
				}

				result, version = readmodel.SubmissionView(entity), current.Version
				return nil
			}

			if !errors.Is(err, domain.ErrNotFound) {
				return apperr.Dependency("read submission receipt", err)
			}

			if err := current.ExpectVersion(expected); err != nil {
				return apperr.Domain("session version", err)
			}

			source, err := s.revisions.GetByID(tx, current.RevisionID)
			if err != nil {
				return apperr.Dependency("read submission revision", err)
			}

			now := s.clock.Now().UTC()
			entity, err := submission.New(s.ids.New(), s.ids.New(), current, source, taskID, language, sourceCode, now)
			if err != nil {
				return apperr.Domain("accept solution", err)
			}

			job, err := runnerjob.New(entity, now)
			if err != nil {
				return apperr.Domain("create runner job", err)
			}

			if err := current.RecordSubmission(now); err != nil {
				return apperr.Domain("record submission", err)
			}

			if err := s.sessions.Update(tx, current, expected); err != nil {
				return apperr.Dependency("save submission guard", err)
			}

			if err := s.submissions.Create(tx, entity, requestID, hash); err != nil {
				return apperr.Dependency("save submission", err)
			}

			if err := s.jobs.Create(tx, job); err != nil {
				return apperr.Dependency("save runner job", err)
			}

			payload, err := s.encoder.Encode(event.TaskSolutionSubmitted{
				SessionID:    current.ID,
				SubmissionID: entity.ID,
				TaskID:       taskID,
				Version:      entity.Version,
			})
			if err != nil {
				return apperr.New(apperr.Internal, "assessment_event_encoding_failed", "could not encode TaskSolutionSubmitted", err)
			}

			if err := s.outbox.Create(
				tx, s.ids.New(), s.ids.New(), entity.ID,
				"TaskSubmission", "TaskSolutionSubmitted",
				entity.Version, payload, now,
			); err != nil {
				return apperr.Dependency("save TaskSolutionSubmitted event", err)
			}

			result, version = readmodel.SubmissionView(entity), current.Version
			return nil
		})
	})
	if err != nil {
		return readmodel.SubmissionResult{}, 0, apperr.Dependency("submit solution transaction", err)
	}

	return result, version, nil
}
