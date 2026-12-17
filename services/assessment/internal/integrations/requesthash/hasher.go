package requesthash

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/assessment/internal/domain/grading"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/revision"
)

type Hasher struct{}

func (Hasher) HashTemplate(actorID, companyID uuid.UUID, title string, config revision.Configuration) (string, error) {
	return hashConfiguration(config, actorID, companyID, title)
}

func (Hasher) HashRevision(actorID, templateID uuid.UUID, config revision.Configuration) (string, error) {
	return hashConfiguration(config, actorID, templateID)
}

func hashConfiguration(config revision.Configuration, attributes ...any) (string, error) {
	policy := config.ScoringPolicy
	criteria := policy.Criteria()
	if len(criteria) == 0 {
		criteria = nil
	}

	return digest(append(attributes,
		config.AssessmentType,
		policy.Kind(),
		policy.AlgorithmVersion(),
		policy.AutomaticWeight(),
		policy.ManualWeight(),
		criteria,
		config.TimeLimit,
		config.PassingThreshold,
		config.HasPassingThreshold,
	)...)
}

func (Hasher) HashAssignment(
	actorID, revisionID, candidateID, applicationID uuid.UUID,
	reviewers []uuid.UUID,
	validUntil time.Time,
) (string, error) {
	if len(reviewers) == 0 {
		reviewers = nil
	}

	return digest(actorID, revisionID, candidateID, applicationID, reviewers, validUntil.UTC())
}

func (Hasher) HashSubmission(actorID, sessionID, taskID uuid.UUID, language, sourceCode string) (string, error) {
	return digest(actorID, sessionID, taskID, language, sourceCode)
}

func (Hasher) HashReview(actorID, sessionID uuid.UUID, scores []grading.ReviewScore, feedback string) (string, error) {
	return digest(actorID, sessionID, scores, feedback)
}

func digest(attributes ...any) (string, error) {
	raw, err := json.Marshal(attributes)
	if err != nil {
		return "", fmt.Errorf("encode assessment request attributes: %w", err)
	}

	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}
