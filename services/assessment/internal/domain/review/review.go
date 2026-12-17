package review

import (
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/grading"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/revision"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/session"
)

type Review struct {
	ID                 uuid.UUID
	SessionID          uuid.UUID
	ReviewerIdentityID uuid.UUID
	Scores             []grading.ReviewScore
	Feedback           string
	Version            int64
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

func New(id uuid.UUID, current *session.Session, source *revision.Revision, reviewerID uuid.UUID, scores []grading.ReviewScore, feedback string, now time.Time) (*Review, error) {
	if id == uuid.Nil {
		return nil, fmt.Errorf("%w: review identifier is required", domain.ErrInvalid)
	}
	if err := current.RequireReviewer(reviewerID, now); err != nil {
		return nil, fmt.Errorf("create manual review: %w", err)
	}
	if err := current.RequireRevision(source); err != nil {
		return nil, fmt.Errorf("review revision: %w", err)
	}
	if _, err := source.Configuration.ScoringPolicy.ReviewNumerator(scores); err != nil {
		return nil, fmt.Errorf("review rubric: %w", err)
	}
	return &Review{
		ID:                 id,
		SessionID:          current.ID,
		ReviewerIdentityID: reviewerID,
		Scores:             slices.Clone(scores),
		Feedback:           feedback,
		Version:            1,
		CreatedAt:          now.UTC(),
		UpdatedAt:          now.UTC(),
	}, nil
}

func (r *Review) ExpectVersion(expected int64) error {
	if r == nil || expected < 1 || r.Version != expected {
		return fmt.Errorf("%w: manual review version differs", domain.ErrVersionConflict)
	}
	return nil
}
