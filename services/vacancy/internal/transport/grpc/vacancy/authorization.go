package vacancy

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/ctxmeta"
	domain "github.com/krackl1n/careeria/services/vacancy/internal/domain/vacancy"
	"github.com/krackl1n/careeria/services/vacancy/internal/dto"
	"github.com/krackl1n/careeria/services/vacancy/internal/readmodel"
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
	CreateDraft(context.Context, dto.CreateDraftInput) (*domain.Vacancy, error)
	UpdateDetails(context.Context, uuid.UUID, int64, dto.DetailsPatch) (*domain.Vacancy, error)
	Publish(context.Context, uuid.UUID, int64) (*domain.Vacancy, error)
	Archive(context.Context, uuid.UUID, int64) (*domain.Vacancy, error)
	Restore(context.Context, uuid.UUID, int64) (*domain.Vacancy, error)
	Close(context.Context, uuid.UUID, int64) (*domain.Vacancy, error)
}

type QueryService interface {
	Get(context.Context, uuid.UUID, dto.View) (*domain.Vacancy, error)
	ListCompany(context.Context, dto.ListInput) (readmodel.Page, error)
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
		return domain.ErrUnauthenticated
	}

	userID, err := uuid.Parse(principal.SubjectID)
	if err != nil || userID == uuid.Nil {
		return domain.ErrUnauthenticated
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
		return domain.ErrPermissionDenied
	case err != nil:
		return fmt.Errorf("%w: %w", domain.ErrAuthorizationUnavailable, err)
	default:
		return nil
	}
}

func (s *AuthorizedService) requireVacancy(ctx context.Context, id uuid.UUID, permission string) (*domain.Vacancy, error) {
	entity, err := s.queries.Get(ctx, id, dto.ViewCompany)
	if err != nil {
		return nil, fmt.Errorf("load vacancy for authorization: %w", err)
	}

	if err := s.require(ctx, entity.CompanyID, "vacancy", id, permission); err != nil {
		return nil, err
	}

	return entity, nil
}

func (s *AuthorizedService) CreateDraft(ctx context.Context, input dto.CreateDraftInput) (*domain.Vacancy, error) {
	if err := s.require(ctx, input.CompanyID, "company", input.CompanyID, "can_create_vacancy"); err != nil {
		return nil, err
	}

	return s.commands.CreateDraft(ctx, input)
}

func (s *AuthorizedService) UpdateDetails(ctx context.Context, id uuid.UUID, version int64, patch dto.DetailsPatch) (*domain.Vacancy, error) {
	if _, err := s.requireVacancy(ctx, id, "can_edit"); err != nil {
		return nil, err
	}

	return s.commands.UpdateDetails(ctx, id, version, patch)
}

func (s *AuthorizedService) Publish(ctx context.Context, id uuid.UUID, version int64) (*domain.Vacancy, error) {
	if _, err := s.requireVacancy(ctx, id, "can_publish"); err != nil {
		return nil, err
	}

	return s.commands.Publish(ctx, id, version)
}

func (s *AuthorizedService) Archive(ctx context.Context, id uuid.UUID, version int64) (*domain.Vacancy, error) {
	if _, err := s.requireVacancy(ctx, id, "can_archive"); err != nil {
		return nil, err
	}

	return s.commands.Archive(ctx, id, version)
}

func (s *AuthorizedService) Restore(ctx context.Context, id uuid.UUID, version int64) (*domain.Vacancy, error) {
	if _, err := s.requireVacancy(ctx, id, "can_restore"); err != nil {
		return nil, err
	}

	return s.commands.Restore(ctx, id, version)
}

func (s *AuthorizedService) Close(ctx context.Context, id uuid.UUID, version int64) (*domain.Vacancy, error) {
	if _, err := s.requireVacancy(ctx, id, "can_close"); err != nil {
		return nil, err
	}

	return s.commands.Close(ctx, id, version)
}

func (s *AuthorizedService) Get(ctx context.Context, id uuid.UUID, view dto.View) (*domain.Vacancy, error) {
	if view == dto.ViewCompany {
		return s.requireVacancy(ctx, id, "can_view")
	}

	return s.queries.Get(ctx, id, view)
}

func (s *AuthorizedService) ListCompany(ctx context.Context, input dto.ListInput) (readmodel.Page, error) {
	if input.View == dto.ViewCompany {
		if err := s.require(ctx, input.CompanyID, "company", input.CompanyID, "can_view_vacancies"); err != nil {
			return readmodel.Page{}, err
		}
	}

	return s.queries.ListCompany(ctx, input)
}
