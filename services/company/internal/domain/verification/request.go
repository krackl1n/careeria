package verification

import (
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/company/internal/domain"
	"github.com/krackl1n/careeria/services/company/internal/domain/company"
	"github.com/krackl1n/careeria/services/company/internal/domain/registration"
)

type Request struct {
	ID                    uuid.UUID
	CompanyID             uuid.UUID
	SubmittedBy           uuid.UUID
	Ordinal               int64
	Status                Status
	SubmittedRegistration registration.Details
	SubmittedAt           time.Time
	DecidedBy             uuid.UUID
	DecidedAt             time.Time
	DecisionReason        string
	Version               int64
}

func New(id, submittedBy uuid.UUID, company *company.Company, ordinal int64, now time.Time) (*Request, error) {
	if id == uuid.Nil || submittedBy == uuid.Nil || company == nil || company.ID == uuid.Nil || ordinal < 1 || now.IsZero() {
		return nil, fmt.Errorf("%w: verification requires identifiers, ordinal and submission time", domain.ErrInvalid)
	}

	if err := company.RequireActive(); err != nil {
		return nil, err
	}

	if now.Before(company.UpdatedAt) {
		return nil, fmt.Errorf("%w: verification cannot precede current company data", domain.ErrInvalid)
	}

	if err := company.Profile.Registration.RequireComplete(); err != nil {
		return nil, err
	}

	return &Request{
		ID:                    id,
		CompanyID:             company.ID,
		SubmittedBy:           submittedBy,
		Ordinal:               ordinal,
		Status:                Pending,
		SubmittedRegistration: company.Profile.Registration,
		SubmittedAt:           now.UTC(),
		Version:               1,
	}, nil
}

func (r *Request) Approve(reviewerID uuid.UUID, current *company.Company, latestOrdinal int64, now time.Time) error {
	return r.decide(reviewerID, Approved, "", current, latestOrdinal, now)
}

func (r *Request) Reject(reviewerID uuid.UUID, reason string, current *company.Company, latestOrdinal int64, now time.Time) error {
	return r.decide(reviewerID, Rejected, reason, current, latestOrdinal, now)
}

func (r *Request) InvalidateIfRegistrationChanged(current *company.Company, now time.Time) error {
	if current == nil || current.ID != r.CompanyID {
		return fmt.Errorf("%w: verification belongs to another company", domain.ErrInvalid)
	}

	if err := r.checkChange(now); err != nil {
		return err
	}

	if now.Before(current.UpdatedAt) {
		return fmt.Errorf("%w: invalid verification invalidation time", domain.ErrInvalid)
	}

	if current.Profile.Registration == r.SubmittedRegistration {
		return nil
	}
	switch r.Status {
	case Pending:
		r.Status = Cancelled
	case Approved:
		r.Status = Superseded
	default:
		return nil
	}
	r.Version++
	return nil
}

func (r *Request) VerificationState() State {
	if r == nil {
		return Unverified
	}
	switch r.Status {
	case Pending:
		return AwaitingReview
	case Approved:
		return Verified
	case Rejected:
		return Declined
	default:
		return Unverified
	}
}

func (r *Request) VerifiedAt() time.Time {
	if r != nil && r.Status == Approved {
		return r.DecidedAt
	}

	return time.Time{}
}

func (r *Request) ExpectVersion(expected int64) error {
	if expected < 1 || r.Version != expected {
		return fmt.Errorf("%w: expected %d, actual %d", domain.ErrVersionConflict, expected, r.Version)
	}

	return nil
}

func (r *Request) decide(
	reviewerID uuid.UUID,
	status Status,
	reason string,
	current *company.Company,
	latestOrdinal int64,
	now time.Time,
) error {
	if err := r.checkChange(now); err != nil {
		return err
	}

	if reviewerID == uuid.Nil {
		return fmt.Errorf("%w: verification reviewer is required", domain.ErrInvalid)
	}

	if r.Status != Pending {
		return fmt.Errorf("%w: only pending verification requests can be decided", domain.ErrState)
	}

	if current == nil || current.ID != r.CompanyID {
		return fmt.Errorf("%w: request belongs to another company", domain.ErrStaleVerification)
	}

	if latestOrdinal != r.Ordinal {
		return fmt.Errorf("%w: request ordinal %d, latest ordinal %d", domain.ErrStaleVerification, r.Ordinal, latestOrdinal)
	}

	if current.Profile.Registration != r.SubmittedRegistration {
		return fmt.Errorf("%w: submitted registration has changed", domain.ErrStaleVerification)
	}

	if now.Before(current.UpdatedAt) {
		return fmt.Errorf("%w: decision cannot precede current company data", domain.ErrInvalid)
	}
	r.Status = status
	r.DecidedBy = reviewerID
	r.DecidedAt = now.UTC()
	r.DecisionReason = reason
	r.Version++
	return nil
}

func (r *Request) checkChange(now time.Time) error {
	if now.IsZero() || now.Before(r.SubmittedAt) || (!r.DecidedAt.IsZero() && now.Before(r.DecidedAt)) || r.Version < 1 || r.Version == math.MaxInt64 {
		return fmt.Errorf("%w: invalid verification modification time or version", domain.ErrInvalid)
	}

	return nil
}

func (r *Request) NextOrdinal() (int64, error) {
	if r == nil {
		return 1, nil
	}

	if r.Status == Pending {
		return 0, fmt.Errorf("%w: a verification request is already pending", domain.ErrState)
	}

	if r.Ordinal < 1 || r.Ordinal == math.MaxInt64 {
		return 0, fmt.Errorf("%w: verification ordinal cannot advance", domain.ErrInvalid)
	}

	return r.Ordinal + 1, nil
}
