package testutil

import (
	"context"
	"errors"

	"github.com/google/uuid"
	a "github.com/krackl1n/careeria/services/hiring/internal/domain/application"
)

type Authorization struct{ Err error }

func (a *Authorization) check(ctx context.Context) error {
	if InTransaction(ctx) {
		return errors.New("authorization made a network call inside transaction")
	}
	return a.Err
}

func (a *Authorization) CanApplyVacancy(ctx context.Context, _, _, _ uuid.UUID) error {
	return a.check(ctx)
}

func (a *Authorization) CanManageApplication(ctx context.Context, _, _ uuid.UUID) error {
	return a.check(ctx)
}

func (a *Authorization) CanWithdrawApplication(ctx context.Context, _, _ uuid.UUID) error {
	return a.check(ctx)
}

func (a *Authorization) CanViewApplication(ctx context.Context, _, _ uuid.UUID) error {
	return a.check(ctx)
}

func (a *Authorization) CanManageOffer(ctx context.Context, _, _ uuid.UUID) error {
	return a.check(ctx)
}

func (a *Authorization) CanRespondToOffer(ctx context.Context, _, _ uuid.UUID) error {
	return a.check(ctx)
}

func (a *Authorization) CanViewOffer(ctx context.Context, _, _ uuid.UUID) error { return a.check(ctx) }
func (a *Authorization) CanManageInterview(ctx context.Context, _, _ uuid.UUID) error {
	return a.check(ctx)
}

func (a *Authorization) CanSubmitFeedback(ctx context.Context, _, _ uuid.UUID) error {
	return a.check(ctx)
}

func (a *Authorization) CanAccessInterview(ctx context.Context, _, _ uuid.UUID) error {
	return a.check(ctx)
}

type Eligibility struct{}

func (Eligibility) RequireApplicable(context.Context, uuid.UUID, uuid.UUID, uuid.UUID) (a.VacancySnapshot, error) {
	return a.VacancySnapshot{}, nil
}

func (Eligibility) ResumeTitle(context.Context, uuid.UUID, uuid.UUID, string, string) (string, error) {
	return "CV.pdf", nil
}
