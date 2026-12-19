package interview

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	accessdomain "github.com/krackl1n/careeria/services/hiring/internal/domain/access"
	a "github.com/krackl1n/careeria/services/hiring/internal/domain/application"
	i "github.com/krackl1n/careeria/services/hiring/internal/domain/interview"
	"github.com/krackl1n/careeria/services/hiring/internal/usecase/apperr"
)

func (s *Service) ScheduleInterview(
	ctx context.Context,
	applicationID, actorID uuid.UUID,
	kind i.InterviewType,
	format i.MeetingFormat,
	start, end time.Time,
	participants []i.Participant,
	location string,
) (result uuid.UUID, resultErr error) {
	if actorID == uuid.Nil {
		return uuid.Nil, apperr.InvalidArgument("interview_invalid_input", "invalid hiring data", a.ErrEmptyActorID)
	}
	if err := s.authorizer.CanManageInterview(ctx, actorID, applicationID); err != nil {
		if errors.Is(err, accessdomain.ErrDenied) {
			return uuid.Nil, apperr.Forbidden("interview_forbidden", "actor cannot perform this action", err)
		}
		return uuid.Nil, apperr.Unavailable("authorization_unavailable", "authorization service is unavailable", err)
	}
	now := s.clock.Now().UTC()
	id := s.idGen.New()
	it, err := i.Schedule(id, applicationID, kind, format, start, end, participants, location, now)
	if err != nil {
		return uuid.Nil, apperr.InvalidArgument("interview_invalid_input", "invalid hiring data", err)
	}
	app, err := s.appChecker.GetByID(ctx, applicationID)
	if err != nil {
		if errors.Is(err, a.ErrNotFound) {
			return uuid.Nil, apperr.NotFound("application_not_found", "application was not found", err)
		}
		if errors.Is(err, a.ErrVersionConflict) {
			return uuid.Nil, apperr.New(apperr.TypeAborted, "application_version_conflict", "resource version changed", err)
		}
		if errors.Is(err, a.ErrActiveApplicationExists) {
			return uuid.Nil, apperr.Conflict("application_already_active", "an active resource already exists", err)
		}
		return uuid.Nil, apperr.Unavailable("interview_storage_failed", "hiring storage operation failed", err)
	}
	if !app.InterviewAllowed() || !app.CurrentStage.CanScheduleInterview() {
		return uuid.Nil, apperr.Conflict(
			"interview_invalid_state",
			"operation is not allowed in the current state",
			a.ErrInvalidStageTransition,
		)
	}
	url, err := s.roomStrategy.Provision(ctx, format, id, applicationID, kind, start, end, location)
	if err != nil {
		return uuid.Nil, apperr.Unavailable("meeting_provision_failed", "meeting provider is unavailable", err)
	}
	it, err = i.Schedule(id, applicationID, kind, format, start, end, participants, url, now)
	if err != nil {
		return uuid.Nil, apperr.InvalidArgument(
			"interview_invalid_input",
			"invalid hiring data",
			errors.Join(err, s.roomStrategy.Teardown(ctx, format, id, url)),
		)
	}
	resultErr = s.txManager.Do(ctx, func(txCtx context.Context) error {
		app, err := s.appChecker.Lock(txCtx, applicationID)
		if err != nil {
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
		if !app.InterviewAllowed() || !app.CurrentStage.CanScheduleInterview() {
			return apperr.Conflict(
				"interview_invalid_state",
				"operation is not allowed in the current state",
				a.ErrInvalidStageTransition,
			)
		}
		if err := s.interviewRepo.Create(txCtx, it); err != nil {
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
				i.EventTypeInterviewScheduled,
				i.AggregateTypeInterview,
				it.ID,
				&it.Version,
				i.InterviewScheduledPayload{
					InterviewID:   it.ID,
					ApplicationID: applicationID,
					InterviewType: kind,
					StartTime:     start,
					EndTime:       end,
					Participants:  it.Participants,
				},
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
	if resultErr != nil {
		cleanupErr := s.roomStrategy.Teardown(ctx, format, id, url)
		if cleanupErr != nil {
			resultErr = errors.Join(resultErr, fmt.Errorf("release uncommitted meeting: %w", cleanupErr))
		}
		var applicationError *apperr.Error
		if !errors.As(resultErr, &applicationError) {
			resultErr = apperr.Unavailable("interview_transaction_failed", "could not save hiring changes", resultErr)
		}
		return uuid.Nil, resultErr
	}
	return id, nil
}
