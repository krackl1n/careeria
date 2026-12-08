package fingerprint

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/vacancy/internal/domain/vacancy"
)

type Fingerprints struct{}

func (Fingerprints) Draft(requestID, companyID, authorID uuid.UUID, details domain.JobDescription) (string, error) {
	data, err := json.Marshal(struct {
		RequestID uuid.UUID
		CompanyID uuid.UUID
		AuthorID  uuid.UUID
		Details   domain.JobDescription
	}{
		requestID,
		companyID,
		authorID,
		details,
	})
	if err != nil {
		return "", fmt.Errorf("encode vacancy fingerprint: %w", err)
	}
	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:]), nil
}
