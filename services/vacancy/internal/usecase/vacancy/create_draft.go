package vacancy

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	domain "github.com/krackl1n/careeria/services/vacancy/internal/domain/vacancy"
)

func (s *Service) CreateDraft(ctx context.Context, requestID uuid.UUID, companyID uuid.UUID, authorID uuid.UUID, details domain.JobDescription) (*domain.Vacancy, error) {
	if requestID == uuid.Nil || companyID == uuid.Nil || authorID == uuid.Nil {
		return nil, apperr.Wrap("vacancy.CreateDraft", ErrInvalidInput)
	}

	hash, err := s.fingerprints.Draft(requestID, companyID, authorID, details)
	if err != nil {
		return nil, fmt.Errorf("fingerprint vacancy creation: %w", err)
	}
	existing, storedHash, err := s.creations.Get(ctx, requestID)
	if err == nil {
		return existing.Creation(details, storedHash, hash)
	}

	if !errors.Is(err, domain.ErrNotFound) {
		return nil, fmt.Errorf("check create request: %w", err)
	}

	companyName, err := s.companies.ActiveCompanyName(ctx, authorID, companyID)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrNotFound):
			return nil, apperr.New(apperr.TypeNotFound, "vacancy_company_not_found", "company was not found", err)
		case errors.Is(err, domain.ErrInvalidTransition):
			return nil, apperr.New(apperr.TypeConflict, "vacancy_company_inactive", "company is not active", err)
		default:
			return nil, apperr.New(apperr.TypeUnavailable, "vacancy_company_unavailable", "company service is unavailable", err)
		}
	}

	entity, err := domain.NewDraft(s.ids.New(), companyID, authorID, details, s.clock.Now().UTC().Truncate(time.Microsecond))
	if err != nil {
		return nil, apperr.Wrap("vacancy.CreateDraft", err)
	}

	entity.CompanyName = companyName
	err = s.transactions.Do(ctx, func(txCtx context.Context) error {
		if err := s.repository.Create(txCtx, entity, requestID, hash); err != nil {
			return err
		}

		return s.events.Publish(txCtx, "vacancy.draft_created", entity)
	})
	if errors.Is(err, domain.ErrConflict) {
		existing, storedHash, lookupErr := s.creations.Get(ctx, requestID)
		if lookupErr == nil {
			return existing.Creation(details, storedHash, hash)
		}

		if !errors.Is(lookupErr, domain.ErrNotFound) {
			return nil, fmt.Errorf("resolve create conflict: %w", lookupErr)
		}
	}

	if err != nil {
		return nil, fmt.Errorf("create vacancy: %w", err)
	}

	return entity.Creation(details, hash, hash)
}
