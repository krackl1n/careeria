package evaluation

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/score"
)

type Result struct {
	sessionID        uuid.UUID
	revisionID       uuid.UUID
	sessionVersion   int64
	score            score.Percentage
	passed           bool
	algorithmVersion string
	submissionIDs    []uuid.UUID
	reviewIDs        []uuid.UUID
	evaluatedAt      time.Time
}

func New(sessionID, revisionID uuid.UUID, sessionVersion int64, value score.Percentage, passed bool, algorithmVersion string, submissionIDs, reviewIDs []uuid.UUID, now time.Time) (Result, error) {
	if sessionID == uuid.Nil || revisionID == uuid.Nil || sessionVersion < 1 || strings.TrimSpace(algorithmVersion) == "" || now.IsZero() {
		return Result{}, fmt.Errorf("%w: evaluation requires scope, version, algorithm and time", domain.ErrInvalid)
	}
	if err := value.Validate(); err != nil {
		return Result{}, fmt.Errorf("evaluation score: %w", err)
	}
	for _, ids := range [][]uuid.UUID{submissionIDs, reviewIDs} {
		seen := make(map[uuid.UUID]bool, len(ids))
		for _, id := range ids {
			if id == uuid.Nil || seen[id] {
				return Result{}, fmt.Errorf("%w: evaluation references must be nonempty and unique", domain.ErrInvalid)
			}
			seen[id] = true
		}
	}
	return Result{
		sessionID:        sessionID,
		revisionID:       revisionID,
		sessionVersion:   sessionVersion,
		score:            value,
		passed:           passed,
		algorithmVersion: algorithmVersion,
		submissionIDs:    slices.Clone(submissionIDs),
		reviewIDs:        slices.Clone(reviewIDs),
		evaluatedAt:      now.UTC(),
	}, nil
}

func (r Result) SessionID() uuid.UUID       { return r.sessionID }
func (r Result) RevisionID() uuid.UUID      { return r.revisionID }
func (r Result) SessionVersion() int64      { return r.sessionVersion }
func (r Result) Score() score.Percentage    { return r.score }
func (r Result) Passed() bool               { return r.passed }
func (r Result) AlgorithmVersion() string   { return r.algorithmVersion }
func (r Result) SubmissionIDs() []uuid.UUID { return slices.Clone(r.submissionIDs) }
func (r Result) ReviewIDs() []uuid.UUID     { return slices.Clone(r.reviewIDs) }
func (r Result) EvaluatedAt() time.Time     { return r.evaluatedAt }
