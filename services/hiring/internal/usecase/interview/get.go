package interview

import (
	"context"
	"errors"

	"github.com/google/uuid"
	accessdomain "github.com/krackl1n/careeria/services/hiring/internal/domain/access"
	a "github.com/krackl1n/careeria/services/hiring/internal/domain/application"
	d "github.com/krackl1n/careeria/services/hiring/internal/domain/interview"
	"github.com/krackl1n/careeria/services/hiring/internal/usecase/apperr"
)

func (s *Service) GetInterview(ctx context.Context, id, actor uuid.UUID) (result *d.Interview, resultErr error) {
	if id == uuid.Nil {
		return nil, apperr.InvalidArgument("interview_invalid_input", "invalid hiring data", d.ErrEmptyID)
	}
	if actor == uuid.Nil {
		return nil, apperr.InvalidArgument("interview_invalid_input", "invalid hiring data", a.ErrEmptyActorID)
	}
	it, err := s.interviewRepo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, d.ErrNotFound) {
			return nil, apperr.NotFound("interview_not_found", "interview was not found", err)
		}
		if errors.Is(err, d.ErrVersionConflict) {
			return nil, apperr.New(apperr.TypeAborted, "interview_version_conflict", "resource version changed", err)
		}
		return nil, apperr.Unavailable("interview_storage_failed", "hiring storage operation failed", err)
	}
	if err := s.authorizer.CanManageInterview(ctx, actor, it.ApplicationID); err != nil {
		if errors.Is(err, accessdomain.ErrDenied) {
			return nil, apperr.Forbidden("interview_forbidden", "actor cannot perform this action", err)
		}
		return nil, apperr.Unavailable("authorization_unavailable", "authorization service is unavailable", err)
	}
	return it, nil
}

func (s *Service) ListInterviewsByApplication(ctx context.Context, id, actor uuid.UUID) (result []*d.Interview, resultErr error) {
	if id == uuid.Nil {
		return nil, apperr.InvalidArgument("interview_invalid_input", "invalid hiring data", d.ErrEmptyApplicationID)
	}
	if actor == uuid.Nil {
		return nil, apperr.InvalidArgument("interview_invalid_input", "invalid hiring data", a.ErrEmptyActorID)
	}
	permission := s.authorizer.CanManageInterview(ctx, actor, id)
	participantOnly := errors.Is(permission, accessdomain.ErrDenied)
	if participantOnly {
		permission = s.authorizer.CanViewApplication(ctx, actor, id)
	}
	if err := permission; err != nil {
		if errors.Is(err, accessdomain.ErrDenied) {
			return nil, apperr.Forbidden("interview_forbidden", "actor cannot perform this action", err)
		}
		return nil, apperr.Unavailable("authorization_unavailable", "authorization service is unavailable", err)
	}
	value, err := s.interviewRepo.ListByApplicationID(ctx, id)
	if err != nil {
		if errors.Is(err, d.ErrNotFound) {
			return nil, apperr.NotFound("interview_not_found", "interview was not found", err)
		}
		return nil, apperr.Unavailable("interview_storage_failed", "hiring storage operation failed", err)
	}
	if participantOnly {
		visible := make([]*d.Interview, 0, len(value))
		for _, interview := range value {
			if summary := interview.ParticipantSchedule(actor); summary != nil {
				visible = append(visible, summary)
			}
		}
		return visible, nil
	}
	return value, nil
}
