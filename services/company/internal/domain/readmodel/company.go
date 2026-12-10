package readmodel

import (
	"time"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/company/internal/domain/company"
	"github.com/krackl1n/careeria/services/company/internal/domain/verification"
)

type Company struct {
	Company                     *company.Company
	VerificationState           verification.State
	VerifiedAt                  time.Time
	LatestVerificationRequestID uuid.UUID
}
