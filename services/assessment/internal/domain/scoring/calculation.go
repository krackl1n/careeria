package scoring

import (
	"bytes"
	"fmt"
	"math/big"
	"slices"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/evaluation"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/grading"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/review"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/revision"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/score"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/session"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/submission"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/task"
)

type calculation struct {
	sessionID      uuid.UUID
	revisionID     uuid.UUID
	sessionVersion int64
	policy         grading.Policy
	threshold      score.Percentage
	automatic      *big.Rat
	manual         *big.Rat
	allPassed      bool
	submissionIDs  []uuid.UUID
	reviewIDs      []uuid.UUID
	now            time.Time
}

func prepareCalculation(current *session.Session, source *revision.Revision, attempts []*submission.Submission, reviews []*review.Review, kind grading.Kind, now time.Time) (*calculation, error) {
	if current == nil || source == nil || now.IsZero() || now.Before(current.UpdatedAt) {
		return nil, fmt.Errorf("%w: scoring requires a current session and time", domain.ErrInvalid)
	}
	if current.Status != session.Submitted {
		return nil, fmt.Errorf("%w: scoring requires a submitted session", domain.ErrState)
	}
	if current.ID == uuid.Nil || current.Version < 1 || current.StartedAt.IsZero() || current.SubmittedAt.Before(current.StartedAt) || !current.SubmittedAt.Before(current.ExpiresAt) {
		return nil, fmt.Errorf("%w: submitted session timing or version is invalid", domain.ErrInvalid)
	}
	if err := current.RequireRevision(source); err != nil {
		return nil, err
	}
	policy := source.Configuration.ScoringPolicy
	if policy.Kind() != kind || policy.AlgorithmVersion() != "v1" {
		return nil, fmt.Errorf("%w: strategy does not match revision policy", domain.ErrUnsupportedAlgorithm)
	}
	tasks := slices.Clone(source.Tasks)
	slices.SortFunc(tasks, func(a, b task.Task) int {
		if a.Position() < b.Position() {
			return -1
		}
		if a.Position() > b.Position() {
			return 1
		}
		return 0
	})
	taskByID := make(map[uuid.UUID]task.Task, len(tasks))
	positions := make(map[uint32]bool, len(tasks))
	for _, item := range tasks {
		if item.ID() == uuid.Nil || item.RevisionID() != source.ID || item.MaximumScore() == 0 || positions[item.Position()] {
			return nil, fmt.Errorf("%w: scoring tasks are invalid or duplicated", domain.ErrInvalid)
		}
		if _, ok := taskByID[item.ID()]; ok {
			return nil, fmt.Errorf("%w: scoring task ID repeats", domain.ErrInvalid)
		}
		taskByID[item.ID()] = item
		positions[item.Position()] = true
	}
	if len(tasks) == 0 {
		return nil, fmt.Errorf("%w: scoring revision has no tasks", domain.ErrInvalid)
	}
	latest := make(map[uuid.UUID]*submission.Submission, len(tasks))
	seenAttempts := make(map[uuid.UUID]bool, len(attempts))
	for _, attempt := range attempts {
		if attempt == nil || attempt.ID == uuid.Nil || seenAttempts[attempt.ID] || attempt.RunnerOperationID == uuid.Nil || !attempt.Status.Valid() || attempt.Version < 1 {
			return nil, fmt.Errorf("%w: invalid or duplicated submission evidence", domain.ErrInvalid)
		}
		seenAttempts[attempt.ID] = true
		if attempt.SessionID != current.ID || attempt.RevisionID != source.ID {
			return nil, fmt.Errorf("%w: submission belongs to another assessment", domain.ErrScope)
		}
		item, ok := taskByID[attempt.TaskID]
		if !ok {
			return nil, fmt.Errorf("%w: submission task is not part of revision", domain.ErrScope)
		}
		if err := item.RequireLanguage(attempt.Language); err != nil {
			return nil, err
		}
		if attempt.CreatedAt.Before(current.StartedAt) || attempt.CreatedAt.After(current.SubmittedAt) || attempt.UpdatedAt.Before(attempt.CreatedAt) || attempt.UpdatedAt.After(now) {
			return nil, fmt.Errorf("%w: submission evidence timestamps are inconsistent", domain.ErrInvalid)
		}
		previous := latest[attempt.TaskID]
		if previous == nil || attempt.CreatedAt.After(previous.CreatedAt) || (attempt.CreatedAt.Equal(previous.CreatedAt) && bytes.Compare(attempt.ID[:], previous.ID[:]) > 0) {
			latest[attempt.TaskID] = attempt
		}
	}
	c := &calculation{
		sessionID:      current.ID,
		revisionID:     source.ID,
		sessionVersion: current.Version,
		policy:         policy,
		threshold:      source.Configuration.PassingThreshold,
		manual:         new(big.Rat),
		allPassed:      true,
		now:            now.UTC(),
	}
	earned, total := new(big.Int), new(big.Int)
	for _, item := range tasks {
		maximum := new(big.Int).SetUint64(item.MaximumScore())
		total.Add(total, maximum)
		chosen := latest[item.ID()]
		if chosen == nil {
			c.allPassed = false
			continue
		}
		if !chosen.Status.Terminal() {
			return nil, fmt.Errorf("%w: latest submission for task %s is not terminal", domain.ErrNotReady, item.ID())
		}
		c.submissionIDs = append(c.submissionIDs, chosen.ID)
		if chosen.Status == submission.Passed {
			earned.Add(earned, maximum)
		} else {
			c.allPassed = false
		}
	}
	c.automatic = new(big.Rat).SetFrac(earned, total)
	c.automatic.Mul(c.automatic, new(big.Rat).SetInt64(int64(score.Full)))
	if err := c.prepareReviews(current, reviews); err != nil {
		return nil, err
	}
	return c, nil
}

func (c *calculation) prepareReviews(current *session.Session, reviews []*review.Review) error {
	assigned := make(map[uuid.UUID]bool, len(current.ReviewerIdentityIDs))
	for _, id := range current.ReviewerIdentityIDs {
		if id == uuid.Nil || assigned[id] {
			return fmt.Errorf("%w: assigned reviewers are invalid or duplicated", domain.ErrInvalid)
		}
		assigned[id] = true
	}
	byReviewer := make(map[uuid.UUID]*review.Review, len(reviews))
	seen := make(map[uuid.UUID]bool, len(reviews))
	for _, item := range reviews {
		if item == nil || item.ID == uuid.Nil || item.Version < 1 || seen[item.ID] {
			return fmt.Errorf("%w: invalid or duplicate review evidence", domain.ErrInvalid)
		}
		seen[item.ID] = true
		if item.SessionID != current.ID {
			return fmt.Errorf("%w: review belongs to another session", domain.ErrScope)
		}
		if !assigned[item.ReviewerIdentityID] {
			return fmt.Errorf("scoring review evidence: %w", domain.ErrReviewerNotAssigned)
		}
		if _, ok := byReviewer[item.ReviewerIdentityID]; ok {
			return fmt.Errorf("%w: reviewer has multiple reviews", domain.ErrAlreadyExists)
		}
		if item.CreatedAt.Before(current.SubmittedAt) || item.UpdatedAt.Before(item.CreatedAt) || item.UpdatedAt.After(c.now) {
			return fmt.Errorf("%w: review evidence timestamps are inconsistent", domain.ErrInvalid)
		}
		byReviewer[item.ReviewerIdentityID] = item
	}
	if c.policy.ManualWeight() == 0 {
		return nil
	}
	if len(assigned) == 0 || len(byReviewer) != len(assigned) {
		return fmt.Errorf("%w: every assigned reviewer must submit a review", domain.ErrNotReady)
	}
	identities := slices.Clone(current.ReviewerIdentityIDs)
	slices.SortFunc(identities, func(a, b uuid.UUID) int { return bytes.Compare(a[:], b[:]) })
	numerator := new(big.Int)
	for _, id := range identities {
		item := byReviewer[id]
		value, err := c.policy.ReviewNumerator(item.Scores)
		if err != nil {
			return fmt.Errorf("score review %s: %w", item.ID, err)
		}
		numerator.Add(numerator, new(big.Int).SetUint64(value))
		c.reviewIDs = append(c.reviewIDs, item.ID)
	}
	denominator := new(big.Int).Mul(new(big.Int).SetUint64(uint64(len(identities))), new(big.Int).SetUint64(uint64(score.Full)))
	c.manual.SetFrac(numerator, denominator)
	return nil
}

func (c *calculation) result(value *big.Rat, strict bool) (evaluation.Result, error) {
	if value.Sign() < 0 {
		return evaluation.Result{}, fmt.Errorf("%w: negative assessment score", domain.ErrInvalid)
	}
	whole, remainder := new(big.Int), new(big.Int)
	whole.QuoRem(value.Num(), value.Denom(), remainder)
	if remainder.Mul(remainder, big.NewInt(2)).Cmp(value.Denom()) >= 0 {
		whole.Add(whole, big.NewInt(1))
	}
	if !whole.IsUint64() || whole.Uint64() > uint64(score.Full) {
		return evaluation.Result{}, fmt.Errorf("%w: computed assessment score is outside 0–100 percent", domain.ErrInvalid)
	}
	result := score.Percentage(whole.Uint64())
	passed := result >= c.threshold
	if strict {
		passed = c.allPassed
	}
	return evaluation.New(c.sessionID, c.revisionID, c.sessionVersion, result, passed, c.policy.AlgorithmVersion(), c.submissionIDs, c.reviewIDs, c.now)
}
