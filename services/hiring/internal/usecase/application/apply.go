package application

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	accessdomain "github.com/krackl1n/careeria/services/hiring/internal/domain/access"
	a "github.com/krackl1n/careeria/services/hiring/internal/domain/application"
	"github.com/krackl1n/careeria/services/hiring/internal/usecase/apperr"
)

func (s *Service) ApplyVacancy(ctx context.Context, vacancyID, candidateID, actorID uuid.UUID, submission a.Submission) (result uuid.UUID, resultErr error) {
	if actorID == uuid.Nil {
		return uuid.Nil, apperr.InvalidArgument("application_invalid_input", "invalid hiring data", a.ErrEmptyActorID)
	}
	if vacancyID == uuid.Nil {
		return uuid.Nil, apperr.InvalidArgument("application_invalid_input", "invalid hiring data", a.ErrEmptyVacancyID)
	}
	if candidateID == uuid.Nil {
		return uuid.Nil, apperr.InvalidArgument("application_invalid_input", "invalid hiring data", a.ErrEmptyCandidateID)
	}
	if err := s.authorizer.CanApplyVacancy(ctx, actorID, candidateID, vacancyID); err != nil {
		if errors.Is(err, accessdomain.ErrDenied) {
			return uuid.Nil, apperr.Forbidden("application_forbidden", "actor cannot perform this action", err)
		}
		return uuid.Nil, apperr.Unavailable("authorization_unavailable", "authorization service is unavailable", err)
	}
	snapshot, err := s.eligibility.RequireApplicable(ctx, actorID, candidateID, vacancyID)
	if err != nil {
		if errors.Is(err, a.ErrNotFound) {
			return uuid.Nil, apperr.NotFound("application_source_not_found", "candidate or published vacancy was not found", err)
		}
		if errors.Is(err, a.ErrIneligible) {
			return uuid.Nil, apperr.InvalidArgument("application_ineligible", "candidate and published vacancy are required", err)
		}
		return uuid.Nil, apperr.Unavailable("application_source_unavailable", "candidate or vacancy service is unavailable", err)
	}
	if (submission.ResumeID == "") != (submission.ResumeVersionID == "") || strings.ContainsRune(submission.CoverLetter, 0) || utf8.RuneCountInString(submission.CoverLetter) > 4000 {
		return uuid.Nil, apperr.InvalidArgument("application_invalid_submission", "invalid resume or cover letter", nil)
	}
	submission.ResumeTitle = ""
	if submission.ResumeID != "" {
		title, err := s.eligibility.ResumeTitle(ctx, actorID, candidateID, submission.ResumeID, submission.ResumeVersionID)
		if errors.Is(err, a.ErrNotFound) || errors.Is(err, a.ErrIneligible) {
			return uuid.Nil, apperr.Conflict("application_resume_unavailable", "resume version is not available", err)
		}
		if err != nil {
			return uuid.Nil, apperr.Unavailable("resume_unavailable", "resume service unavailable", err)
		}
		submission.ResumeTitle = title
	}
	resultErr = s.txManager.Do(ctx, func(txCtx context.Context) error {
		existing, err := s.appRepo.GetActiveByCandidateAndVacancy(txCtx, candidateID, vacancyID)
		if err != nil && !errors.Is(err, a.ErrNotFound) {
			if errors.Is(err, a.ErrNotFound) {
				return apperr.NotFound(
					"application_not_found",
					"application was not found",
					fmt.Errorf("read active application: %w", err),
				)
			}
			if errors.Is(err, a.ErrVersionConflict) {
				return apperr.New(
					apperr.TypeAborted,
					"application_version_conflict",
					"resource version changed",
					fmt.Errorf("read active application: %w", err),
				)
			}
			if errors.Is(err, a.ErrActiveApplicationExists) {
				return apperr.Conflict(
					"application_already_active",
					"an active resource already exists",
					fmt.Errorf("read active application: %w", err),
				)
			}
			return apperr.Unavailable(
				"application_storage_failed",
				"hiring storage operation failed",
				fmt.Errorf("read active application: %w", err),
			)
		}
		if existing != nil {
			return apperr.Conflict("application_already_active", "an active resource already exists", a.ErrActiveApplicationExists)
		}
		now := s.clock.Now().UTC()
		app, err := a.New(s.idGen.New(), vacancyID, candidateID, actorID, now)
		if err != nil {
			return apperr.InvalidArgument("application_invalid_input", "invalid hiring data", err)
		}
		app.VacancySnapshot = snapshot
		app.SubmissionRevision = 1
		app.Submission = submission
		if err := s.appRepo.Create(txCtx, app); err != nil {
			if errors.Is(err, a.ErrNotFound) {
				return apperr.NotFound("application_not_found", "application was not found", fmt.Errorf("create application: %w", err))
			}
			if errors.Is(err, a.ErrVersionConflict) {
				return apperr.New(
					apperr.TypeAborted,
					"application_version_conflict",
					"resource version changed",
					fmt.Errorf("create application: %w", err),
				)
			}
			if errors.Is(err, a.ErrActiveApplicationExists) {
				return apperr.Conflict(
					"application_already_active",
					"an active resource already exists",
					fmt.Errorf("create application: %w", err),
				)
			}
			return apperr.Unavailable(
				"application_storage_failed",
				"hiring storage operation failed",
				fmt.Errorf("create application: %w", err),
			)
		}
		{
			message, eventErr := s.eventFactory.Create(
				a.EventTypeApplicationApplied,
				a.AggregateTypeJobApplication,
				app.ID,
				&app.Version,
				a.ApplicationAppliedPayload{
					ApplicationID: app.ID,
					VacancyID:     vacancyID,
					CandidateID:   candidateID,
					InitialStage:  app.CurrentStage,
					AppliedAt:     now,
				},
				now,
			)
			if eventErr != nil {
				return apperr.Internal(
					"application_event_failed",
					"could not prepare hiring event",
					fmt.Errorf("create event: %w", eventErr),
				)
			}
			if err := s.outboxRepo.Save(txCtx, message); err != nil {
				return apperr.Unavailable("application_storage_failed", "hiring storage operation failed", fmt.Errorf("save event: %w", err))
			}
		}

		result = app.ID
		return nil
	})
	if resultErr != nil {
		var applicationError *apperr.Error
		if !errors.As(resultErr, &applicationError) {
			resultErr = apperr.Unavailable("application_transaction_failed", "could not save hiring changes", resultErr)
		}
		return uuid.Nil, resultErr
	}
	return result, nil
}
