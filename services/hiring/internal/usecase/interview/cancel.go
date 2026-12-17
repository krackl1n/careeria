package interview

import (
	"context"
	"errors"

	"github.com/google/uuid"
	accessdomain "github.com/krackl1n/careeria/services/hiring/internal/domain/access"
	a "github.com/krackl1n/careeria/services/hiring/internal/domain/application"
	i "github.com/krackl1n/careeria/services/hiring/internal/domain/interview"
	"github.com/krackl1n/careeria/services/hiring/internal/usecase/apperr"
)

func (s *Service) CancelInterview(ctx context.Context, id, actorID uuid.UUID, expected int64, reason string) (resultErr error) {
	if id == uuid.Nil {
		return apperr.InvalidArgument("interview_invalid_input", "invalid hiring data", i.ErrEmptyID)
	}
	if actorID == uuid.Nil {
		return apperr.InvalidArgument("interview_invalid_input", "invalid hiring data", a.ErrEmptyActorID)
	}
	existing, err := s.interviewRepo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, i.ErrNotFound) {
			return apperr.NotFound("interview_not_found", "interview was not found", err)
		}
		if errors.Is(err, i.ErrVersionConflict) {
			return apperr.New(apperr.TypeAborted, "interview_version_conflict", "resource version changed", err)
		}
		return apperr.Unavailable("interview_storage_failed", "hiring storage operation failed", err)
	}
	if err := s.authorizer.CanManageInterview(ctx, actorID, existing.ApplicationID); err != nil {
		if errors.Is(err, accessdomain.ErrDenied) {
			return apperr.Forbidden("interview_forbidden", "actor cannot perform this action", err)
		}
		return apperr.Unavailable("authorization_unavailable", "authorization service is unavailable", err)
	}
	resultErr = s.txManager.Do(ctx, func(txCtx context.Context) error {
		if _, err := s.appChecker.LockStage(txCtx, existing.ApplicationID); err != nil {
			if errors.Is(err, a.ErrNotFound) {
				return apperr.NotFound("application_not_found", "application was not found", err)
			}
			if errors.Is(err, a.ErrVersionConflict) {
				return apperr.New(apperr.TypeAborted, "application_version_conflict", "resource version changed", err)
			}
			if errors.Is(err, a.ErrActiveApplicationExists) {
				return apperr.Conflict("application_already_active", "an active resource already exists", err)
			}
			return apperr.Unavailable("interview_storage_failed", "hiring storage operation failed", err)
		}
		it, err := s.interviewRepo.Lock(txCtx, id)
		if err != nil {
			if errors.Is(err, i.ErrNotFound) {
				return apperr.NotFound("interview_not_found", "interview was not found", err)
			}
			if errors.Is(err, i.ErrVersionConflict) {
				return apperr.New(apperr.TypeAborted, "interview_version_conflict", "resource version changed", err)
			}
			return apperr.Unavailable("interview_storage_failed", "hiring storage operation failed", err)
		}
		if it.ApplicationID != existing.ApplicationID {
			return apperr.InvalidArgument("interview_invalid_input", "invalid hiring data", i.ErrEmptyApplicationID)
		}
		if err := it.ExpectVersion(expected); err != nil {
			return apperr.New(apperr.TypeAborted, "interview_version_conflict", "resource version changed", err)
		}
		now := s.clock.Now().UTC()
		if it.Status == i.StatusCancelled {
			return nil
		}
		if err := it.Cancel(reason, now); err != nil {
			return apperr.Conflict("interview_invalid_state", "operation is not allowed in the current state", err)
		}
		if err := s.interviewRepo.Update(txCtx, it, expected); err != nil {
			if errors.Is(err, i.ErrNotFound) {
				return apperr.NotFound("interview_not_found", "interview was not found", err)
			}
			if errors.Is(err, i.ErrVersionConflict) {
				return apperr.New(apperr.TypeAborted, "interview_version_conflict", "resource version changed", err)
			}
			return apperr.Unavailable("interview_storage_failed", "hiring storage operation failed", err)
		}
		{
			message, eventErr := s.eventFactory.Create(
				i.EventTypeInterviewCancelled,
				i.AggregateTypeInterview,
				it.ID,
				&it.Version,
				i.InterviewCancelledPayload{InterviewID: it.ID, Reason: reason, CancelledAt: now},
				now,
			)
			if eventErr != nil {
				return apperr.Internal("interview_event_failed", "could not prepare hiring event", eventErr)
			}
			if err := s.outboxRepo.Save(txCtx, message); err != nil {
				return apperr.Unavailable("interview_storage_failed", "hiring storage operation failed", err)
			}
		}
		return nil
	})
	if resultErr == nil {
		if err := s.roomStrategy.Teardown(ctx, existing.Format, id, existing.MeetingRoomURL); err != nil {
			return apperr.Unavailable("meeting_cleanup_failed", "interview is cancelled; meeting cleanup needs retry", err)
		}
	}
	if resultErr != nil {
		var applicationError *apperr.Error
		if !errors.As(resultErr, &applicationError) {
			resultErr = apperr.Unavailable("interview_transaction_failed", "could not save hiring changes", resultErr)
		}
	}
	return resultErr
}
