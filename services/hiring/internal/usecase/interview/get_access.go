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

func (s *Service) GetMeetingAccess(ctx context.Context, id, actorID uuid.UUID) (result *i.MeetingAccess, resultErr error) {
	if id == uuid.Nil {
		return nil, apperr.InvalidArgument("interview_invalid_input", "invalid hiring data", i.ErrEmptyID)
	}
	if actorID == uuid.Nil {
		return nil, apperr.InvalidArgument("interview_invalid_input", "invalid hiring data", a.ErrEmptyActorID)
	}
	if err := s.authorizer.CanAccessInterview(ctx, actorID, id); err != nil {
		if errors.Is(err, accessdomain.ErrDenied) {
			return nil, apperr.Forbidden("interview_forbidden", "actor cannot perform this action", err)
		}
		return nil, apperr.Unavailable("authorization_unavailable", "authorization service is unavailable", err)
	}
	it, err := s.interviewRepo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, i.ErrNotFound) {
			return nil, apperr.NotFound("interview_not_found", "interview was not found", err)
		}
		if errors.Is(err, i.ErrVersionConflict) {
			return nil, apperr.New(apperr.TypeAborted, "interview_version_conflict", "resource version changed", err)
		}
		return nil, apperr.Unavailable("interview_storage_failed", "hiring storage operation failed", err)
	}
	role, err := it.RoleFor(actorID)
	if err != nil {
		if errors.Is(err, i.ErrNotParticipant) || errors.Is(err, i.ErrParticipantCannotEvaluate) {
			return nil, apperr.Forbidden("interview_forbidden", "actor cannot perform this interview action", err)
		}
		return nil, apperr.Conflict("interview_invalid_state", "operation is not allowed in the current interview state", err)
	}
	access, err := s.roomStrategy.Access(ctx, it.Format, id, actorID, role, it.MeetingRoomURL)
	if err != nil {
		return nil, apperr.Unavailable("meeting_access_failed", "meeting access is unavailable", err)
	}
	current, err := s.interviewRepo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, i.ErrNotFound) {
			return nil, apperr.NotFound("interview_not_found", "interview was not found", err)
		}
		if errors.Is(err, i.ErrVersionConflict) {
			return nil, apperr.New(apperr.TypeAborted, "interview_version_conflict", "resource version changed", err)
		}
		return nil, apperr.Unavailable("interview_storage_failed", "hiring storage operation failed", err)
	}
	if _, err := current.RoleFor(actorID); err != nil {
		if errors.Is(err, i.ErrNotParticipant) || errors.Is(err, i.ErrParticipantCannotEvaluate) {
			return nil, apperr.Forbidden("interview_forbidden", "actor cannot perform this interview action", err)
		}
		return nil, apperr.Conflict("interview_invalid_state", "operation is not allowed in the current interview state", err)
	}
	if err := s.authorizer.CanAccessInterview(ctx, actorID, id); err != nil {
		if errors.Is(err, accessdomain.ErrDenied) {
			return nil, apperr.Forbidden("interview_forbidden", "actor cannot perform this action", err)
		}
		return nil, apperr.Unavailable("authorization_unavailable", "authorization service is unavailable", err)
	}
	return &access, nil
}
