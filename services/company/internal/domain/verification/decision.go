package verification

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/company/internal/domain"
	"github.com/krackl1n/careeria/services/company/internal/domain/company"
)

type Decision string

const (
	Approve Decision = "APPROVE"
	Reject  Decision = "REJECT"
)

func (d Decision) Apply(
	request *Request,
	reviewerID uuid.UUID,
	reason string,
	current *company.Company,
	latestOrdinal int64,
	now time.Time,
) error {
	if request == nil {
		return fmt.Errorf("%w: verification request is required", domain.ErrInvalid)
	}
	switch d {
	case Approve:
		return request.Approve(reviewerID, current, latestOrdinal, now)
	case Reject:
		return request.Reject(reviewerID, reason, current, latestOrdinal, now)
	default:
		return fmt.Errorf("%w: unknown verification decision", domain.ErrInvalid)
	}
}
