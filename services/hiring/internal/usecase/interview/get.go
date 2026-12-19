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
	if own, err := s.forCandidate(ctx, actor, it); err != nil || own != nil {
		return own, err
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
	managerErr := s.authorizer.CanManageInterview(ctx, actor, id)
	if managerErr != nil && !errors.Is(managerErr, accessdomain.ErrDenied) {
		return nil, apperr.Unavailable("authorization_unavailable", "authorization service is unavailable", managerErr)
	}
	if managerErr != nil {
		if err := s.authorizer.CanViewApplication(ctx, actor, id); err != nil {
			if errors.Is(err, accessdomain.ErrDenied) {
				return nil, apperr.Forbidden("interview_forbidden", "actor cannot perform this action", err)
			}
			return nil, apperr.Unavailable("authorization_unavailable", "authorization service is unavailable", err)
		}
	}
	value, err := s.interviewRepo.ListByApplicationID(ctx, id)
	if err != nil {
		if errors.Is(err, d.ErrNotFound) {
			return nil, apperr.NotFound("interview_not_found", "interview was not found", err)
		}
		return nil, apperr.Unavailable("interview_storage_failed", "hiring storage operation failed", err)
	}
	if managerErr != nil {
		var own []*d.Interview
		for _, it := range value {
			candidateView, err := s.forCandidate(ctx, actor, it)
			if err != nil {
				return nil, err
			}
			if candidateView != nil {
				own = append(own, candidateView)
			}
		}
		return own, nil
	}
	return value, nil
}

// Candidate calendars and direct links must never expose the panel's private notes.
func (s *Service) forCandidate(ctx context.Context, actor uuid.UUID, it *d.Interview) (*d.Interview, error) {
	for _, p := range it.Participants {
		if p.UserID != actor || p.Role != d.RoleCandidate {
			continue
		}
		if err := s.authorizer.CanAccessInterview(ctx, actor, it.ID); err != nil {
			if errors.Is(err, accessdomain.ErrDenied) {
				return nil, apperr.Forbidden("interview_forbidden", "actor cannot access this interview", err)
			}
			return nil, apperr.Unavailable("authorization_unavailable", "authorization service is unavailable", err)
		}
		view := *it
		view.Feedbacks = nil
		return &view, nil
	}
	return nil, nil
}
