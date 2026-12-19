package application

import (
	"context"

	"github.com/google/uuid"
	a "github.com/krackl1n/careeria/services/hiring/internal/domain/application"
	"github.com/krackl1n/careeria/services/hiring/internal/usecase/apperr"
)

type ReviewStore interface {
	EditSubmission(context.Context, uuid.UUID, int64, a.Submission, bool) (bool, error)
	ListReviews(context.Context, uuid.UUID, uuid.UUID, int) ([]*a.JobApplication, error)
	SaveReview(context.Context, uuid.UUID, uuid.UUID, int64, string, string, string) (bool, error)
}

type ReviewDirectory interface {
	IsManager(context.Context, uuid.UUID, string) (bool, error)
	ReviewVacancy(context.Context, uuid.UUID, uuid.UUID) (string, string, error)
	ApplicationRole(context.Context, uuid.UUID, uuid.UUID) (string, error)
}

func (s *Service) ConfigureReviews(store ReviewStore, directory ReviewDirectory) {
	s.reviews, s.directory = store, directory
}

func (s *Service) ListReviews(ctx context.Context, actor, company, after uuid.UUID) ([]*a.JobApplication, uuid.UUID, error) {
	ok, err := s.directory.IsManager(ctx, actor, company.String())
	if err != nil {
		return nil, uuid.Nil, apperr.Unavailable("company_unavailable", "cannot verify membership", err)
	}
	if !ok {
		return nil, uuid.Nil, apperr.Forbidden("review_forbidden", "manager role required", nil)
	}
	const size = 50
	items, err := s.reviews.ListReviews(ctx, company, after, size+1)
	if err != nil {
		return nil, uuid.Nil, apperr.Unavailable("review_unavailable", "cannot load reviews", err)
	}
	if len(items) > size {
		return items[:size], items[size-1].ID, nil
	}
	return items, uuid.Nil, nil
}

func (s *Service) ReviewApplication(ctx context.Context, actor, id uuid.UUID, expected int64, decision string) error {
	app, err := s.GetApplication(ctx, id, actor)
	if err != nil {
		return err
	}
	company, title := app.ReviewCompanyID, app.ReviewVacancyTitle
	switch decision {
	case "REQUESTED":
		if err = s.authorizer.CanManageApplication(ctx, actor, id); err != nil {
			return apperr.Forbidden("review_forbidden", "vacancy author required", err)
		}
		company, title, err = s.directory.ReviewVacancy(ctx, actor, app.VacancyID)
		if err != nil {
			return apperr.Unavailable("vacancy_unavailable", "cannot verify vacancy", err)
		}
	case "APPROVED", "DECLINED":
		role, err := s.directory.ApplicationRole(ctx, actor, id)
		if err != nil {
			return apperr.Unavailable("company_unavailable", "cannot verify reviewer", err)
		}
		if role != "reviewer" || company == "" {
			return apperr.Forbidden("review_forbidden", "manager role required", nil)
		}
	default:
		return apperr.InvalidArgument("review_invalid", "invalid decision", nil)
	}
	ok, err := s.reviews.SaveReview(ctx, id, actor, expected, decision, company, title)
	if err != nil {
		return apperr.Unavailable("review_unavailable", "cannot save review", err)
	}
	if !ok {
		return apperr.New(apperr.TypeAborted, "review_conflict", "review or stage changed", nil)
	}
	return nil
}

func (s *Service) EditSubmission(ctx context.Context, actor, id uuid.UUID, revision int64, submission a.Submission, hide bool) error {
	role, err := s.directory.ApplicationRole(ctx, actor, id)
	if err != nil || role != "applicant" {
		return apperr.Forbidden("submission_forbidden", "only applicant can change submission", err)
	}
	app, err := s.GetApplication(ctx, id, actor)
	if err != nil {
		return err
	}
	if (submission.ResumeID == "") != (submission.ResumeVersionID == "") {
		return apperr.InvalidArgument("resume_invalid", "resume and version required", nil)
	}
	if submission.ResumeID == "" {
		submission.ResumeID, submission.ResumeVersionID, submission.ResumeTitle = app.ResumeID, app.ResumeVersionID, app.ResumeTitle
	} else if !hide {
		title, err := s.eligibility.ResumeTitle(ctx, actor, app.CandidateID, submission.ResumeID, submission.ResumeVersionID)
		if err != nil {
			return apperr.Conflict("application_resume_unavailable", "resume version unavailable", err)
		}
		submission.ResumeTitle = title
	}
	ok, err := s.reviews.EditSubmission(ctx, id, revision, submission, hide)
	if err != nil {
		return apperr.Unavailable("submission_unavailable", "cannot save submission", err)
	}
	if !ok {
		return apperr.New(apperr.TypeAborted, "submission_changed", "Отклик изменился. Обновите страницу.", nil)
	}
	return nil
}
