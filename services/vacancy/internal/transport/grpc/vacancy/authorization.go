package vacancy

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	"github.com/krackl1n/careeria/ctxmeta"
	"github.com/krackl1n/careeria/services/vacancy/internal/domain/readmodel"
	domain "github.com/krackl1n/careeria/services/vacancy/internal/domain/vacancy"
	querycase "github.com/krackl1n/careeria/services/vacancy/internal/usecase/vacancyquery"
)

type Access struct {
	UserID     uuid.UUID
	CompanyID  uuid.UUID
	ResourceID uuid.UUID
	Resource   string
	Permission string
}

type Authorizer interface {
	Require(context.Context, Access) error
}

type CommandService interface {
	CreateDraft(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, domain.JobDescription) (*domain.Vacancy, error)
	UpdateDetails(context.Context, uuid.UUID, int64, []domain.DescriptionField, domain.JobDescription) (*domain.Vacancy, error)
	Publish(context.Context, uuid.UUID, int64) (*domain.Vacancy, error)
	Archive(context.Context, uuid.UUID, int64) (*domain.Vacancy, error)
	Reactivate(context.Context, uuid.UUID, int64) (*domain.Vacancy, error)
	Close(context.Context, uuid.UUID, int64) (*domain.Vacancy, error)
}

type QueryService interface {
	Get(context.Context, uuid.UUID, querycase.View) (*domain.Vacancy, error)
	ListCompany(context.Context, uuid.UUID, querycase.View, int, *readmodel.Cursor) (readmodel.Page, error)
}

type AuthorizedService struct {
	commands   CommandService
	queries    QueryService
	authorizer Authorizer
}

func NewAuthorizedService(commands CommandService, queries QueryService, authorizer Authorizer) (*AuthorizedService, error) {
	if commands == nil || queries == nil || authorizer == nil {
		return nil, errors.New("vacancy authorization dependencies are required")
	}

	return &AuthorizedService{
		commands:   commands,
		queries:    queries,
		authorizer: authorizer,
	}, nil
}

func (s *AuthorizedService) require(ctx context.Context, companyID uuid.UUID, kind string, resourceID uuid.UUID, permission string) error {
	principal, ok := ctxmeta.PrincipalFromContext(ctx)
	if !ok || principal.SubjectID == "" {
		return apperr.New(apperr.TypeUnauthorized, "vacancy_rpc_actor_required", "authenticated principal is required", nil)
	}

	userID, err := uuid.Parse(principal.SubjectID)
	if err != nil || userID == uuid.Nil {
		return apperr.New(apperr.TypeUnauthorized, "vacancy_rpc_actor_required", "authenticated principal is required", nil)
	}

	err = s.authorizer.Require(ctx, Access{
		UserID:     userID,
		CompanyID:  companyID,
		ResourceID: resourceID,
		Resource:   kind,
		Permission: permission,
	})
	switch {
	case errors.Is(err, domain.ErrPermissionDenied):
		return apperr.New(apperr.TypeForbidden, "vacancy_permission_denied", "actor cannot perform this action", err)
	case apperr.IsType(err, apperr.TypeForbidden):
		return apperr.Wrap("vacancy.require", err)
	case err != nil:
		return apperr.New(apperr.TypeUnavailable, "vacancy_authorization_unavailable", "authorization service unavailable", err)
	default:
		return nil
	}
}

func (s *AuthorizedService) requireVacancy(ctx context.Context, id uuid.UUID, permission string) (*domain.Vacancy, error) {
	entity, err := s.queries.Get(ctx, id, querycase.ViewCompany)
	if err != nil {
		return nil, fmt.Errorf("load vacancy for authorization: %w", err)
	}

	if err := s.require(ctx, entity.CompanyID, "vacancy", id, permission); err != nil {
		return nil, apperr.Wrap("vacancy.requireVacancy", err)
	}

	return entity, nil
}

func (s *AuthorizedService) CreateDraft(ctx context.Context, requestID uuid.UUID, companyID uuid.UUID, authorID uuid.UUID, details domain.JobDescription) (*domain.Vacancy, error) {

	if err := s.require(ctx, companyID, "company", companyID, "can_create_vacancy"); err != nil {
		return nil, apperr.Wrap("vacancy.CreateDraft", err)
	}

	return s.commands.CreateDraft(ctx, requestID, companyID, authorID, details)
}

func (s *AuthorizedService) UpdateDetails(ctx context.Context, id uuid.UUID, version int64, fields []domain.DescriptionField, values domain.JobDescription) (*domain.Vacancy, error) {
	if _, err := s.requireVacancy(ctx, id, "can_edit"); err != nil {
		return nil, apperr.Wrap("vacancy.UpdateDetails", err)
	}

	return s.commands.UpdateDetails(ctx, id, version, fields, values)
}

func (s *AuthorizedService) Publish(ctx context.Context, id uuid.UUID, version int64) (*domain.Vacancy, error) {
	if _, err := s.requireVacancy(ctx, id, "can_publish"); err != nil {
		return nil, apperr.Wrap("vacancy.Publish", err)
	}

	return s.commands.Publish(ctx, id, version)
}

func (s *AuthorizedService) Archive(ctx context.Context, id uuid.UUID, version int64) (*domain.Vacancy, error) {
	if _, err := s.requireVacancy(ctx, id, "can_archive"); err != nil {
		return nil, apperr.Wrap("vacancy.Archive", err)
	}

	return s.commands.Archive(ctx, id, version)
}

func (s *AuthorizedService) Reactivate(ctx context.Context, id uuid.UUID, version int64) (*domain.Vacancy, error) {
	if _, err := s.requireVacancy(ctx, id, "can_restore"); err != nil {
		return nil, apperr.Wrap("vacancy.Restore", err)
	}

	return s.commands.Reactivate(ctx, id, version)
}

func (s *AuthorizedService) Close(ctx context.Context, id uuid.UUID, version int64) (*domain.Vacancy, error) {
	if _, err := s.requireVacancy(ctx, id, "can_close"); err != nil {
		return nil, apperr.Wrap("vacancy.Close", err)
	}

	return s.commands.Close(ctx, id, version)
}

func (s *AuthorizedService) Get(ctx context.Context, id uuid.UUID, view querycase.View) (*domain.Vacancy, error) {
	if view == querycase.ViewCompany {
		return s.requireVacancy(ctx, id, "can_view")
	}

	return s.queries.Get(ctx, id, view)
}

func (s *AuthorizedService) ListCompany(ctx context.Context, companyID uuid.UUID, view querycase.View, pageSize int, cursor *readmodel.Cursor) (readmodel.Page, error) {

	if view == querycase.ViewCompany {
		if err := s.require(ctx, companyID, "company", companyID, "can_view_vacancies"); err != nil {
			return readmodel.Page{}, apperr.Wrap("vacancy.ListCompany", err)
		}
	}

	return s.queries.ListCompany(ctx, companyID, view, pageSize, cursor)
}
