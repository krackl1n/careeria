package session

import (
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/assessmenttype"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/evaluation"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/revision"
)

type Session struct {
	ID                  uuid.UUID
	RevisionID          uuid.UUID
	CandidateID         uuid.UUID
	ApplicationID       uuid.UUID
	ReviewerIdentityIDs []uuid.UUID
	Status              Status
	ValidUntil          time.Time
	StartedAt           time.Time
	ExpiresAt           time.Time
	SubmittedAt         time.Time
	Result              *evaluation.Result
	Version             int64
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

func Assign(id uuid.UUID, source *revision.Revision, candidateID, applicationID uuid.UUID, reviewers []uuid.UUID, validUntil, now time.Time) (*Session, error) {
	if id == uuid.Nil || candidateID == uuid.Nil || applicationID == uuid.Nil || now.IsZero() || !validUntil.After(now) {
		return nil, fmt.Errorf("%w: assignment needs identifiers and a future start deadline", domain.ErrInvalid)
	}
	if err := source.RequirePublished(); err != nil {
		return nil, fmt.Errorf("assign assessment: %w", err)
	}
	if now.Before(source.UpdatedAt) {
		return nil, fmt.Errorf("%w: assignment cannot precede revision publication", domain.ErrInvalid)
	}
	seen := make(map[uuid.UUID]bool, len(reviewers))
	for _, id := range reviewers {
		if id == uuid.Nil || seen[id] {
			return nil, fmt.Errorf("%w: reviewers must be valid and unique identity IDs", domain.ErrInvalid)
		}
		seen[id] = true
	}
	if source.Configuration.ScoringPolicy.ManualWeight() > 0 && len(reviewers) == 0 {
		return nil, fmt.Errorf("%w: manual scoring needs at least one assigned reviewer", domain.ErrNotReady)
	}
	return &Session{
		ID:                  id,
		RevisionID:          source.ID,
		CandidateID:         candidateID,
		ApplicationID:       applicationID,
		ReviewerIdentityIDs: slices.Clone(reviewers),
		Status:              Scheduled,
		ValidUntil:          validUntil.UTC(),
		Version:             1,
		CreatedAt:           now.UTC(),
		UpdatedAt:           now.UTC(),
	}, nil
}

func (s *Session) Start(source *revision.Revision, now time.Time) error {
	if err := s.checkChange(now); err != nil {
		return err
	}
	if s.Status == Expired {
		return fmt.Errorf("start session: %w", domain.ErrExpired)
	}
	if s.Status != Scheduled {
		return fmt.Errorf("%w: only scheduled sessions can start", domain.ErrState)
	}
	if !now.Before(s.ValidUntil) {
		return fmt.Errorf("start session: %w", domain.ErrExpired)
	}
	if err := s.RequireRevision(source); err != nil {
		return err
	}
	s.Status = InProgress
	s.StartedAt = now.UTC()
	s.ExpiresAt = now.Add(source.Configuration.TimeLimit).UTC()
	s.Version++
	s.UpdatedAt = now.UTC()
	return nil
}

func (s *Session) RequireRevision(source *revision.Revision) error {
	if s == nil || source == nil || s.RevisionID != source.ID {
		return fmt.Errorf("%w: session revision differs", domain.ErrScope)
	}
	return source.RequirePublished()
}

func (s *Session) RequireSubmissionWindow(now time.Time) error {
	if err := s.checkTime(now); err != nil {
		return err
	}
	if s.Status == Expired {
		return fmt.Errorf("submit to session: %w", domain.ErrExpired)
	}
	if s.Status != InProgress {
		return fmt.Errorf("%w: submissions require an in-progress session", domain.ErrState)
	}
	if s.StartedAt.IsZero() || s.ExpiresAt.IsZero() || !s.ExpiresAt.After(s.StartedAt) {
		return fmt.Errorf("%w: session execution interval is invalid", domain.ErrInvalid)
	}
	if !now.Before(s.ExpiresAt) {
		return fmt.Errorf("submit to session: %w", domain.ErrExpired)
	}
	return nil
}

func (s *Session) RecordSubmission(now time.Time) error {
	if err := s.RequireSubmissionWindow(now); err != nil {
		return err
	}
	if err := s.checkChange(now); err != nil {
		return err
	}
	s.Version++
	s.UpdatedAt = now.UTC()
	return nil
}

func (s *Session) Finalize(now time.Time) error {
	if err := s.RequireSubmissionWindow(now); err != nil {
		return err
	}
	if err := s.checkChange(now); err != nil {
		return err
	}
	s.Status = Submitted
	s.SubmittedAt = now.UTC()
	s.Version++
	s.UpdatedAt = now.UTC()
	return nil
}

func (s *Session) RequireReviewer(reviewerID uuid.UUID, now time.Time) error {
	if err := s.checkTime(now); err != nil {
		return err
	}
	if s.Status != Submitted {
		return fmt.Errorf("%w: manual reviews require a submitted, unevaluated session", domain.ErrState)
	}
	if !s.IsReviewer(reviewerID) {
		return fmt.Errorf("%w: reviewer does not belong to session", domain.ErrReviewerNotAssigned)
	}
	return nil
}

func (s *Session) RecordReview(reviewerID uuid.UUID, now time.Time) error {
	if err := s.RequireReviewer(reviewerID, now); err != nil {
		return err
	}
	if err := s.checkChange(now); err != nil {
		return err
	}
	s.Version++
	s.UpdatedAt = now.UTC()
	return nil
}

func (s *Session) RequireLiveCoding(source *revision.Revision, now time.Time) error {
	if err := s.RequireSubmissionWindow(now); err != nil {
		return err
	}
	if err := s.RequireRevision(source); err != nil {
		return err
	}
	if source.Configuration.AssessmentType != assessmenttype.LiveCoding {
		return fmt.Errorf("%w: Live Coding access requires LIVE_CODING assessment", domain.ErrState)
	}
	return nil
}

func (s *Session) ApplyEvaluation(source *revision.Revision, result evaluation.Result, now time.Time) error {
	if err := s.checkChange(now); err != nil {
		return err
	}
	if err := s.RequireEvaluation(); err != nil {
		return err
	}
	if err := s.RequireRevision(source); err != nil {
		return err
	}
	if result.SessionID() != s.ID || result.RevisionID() != s.RevisionID {
		return fmt.Errorf("%w: evaluation belongs to another assessment", domain.ErrScope)
	}
	if err := s.ExpectVersion(result.SessionVersion()); err != nil {
		return err
	}
	if result.AlgorithmVersion() != source.Configuration.ScoringPolicy.AlgorithmVersion() {
		return fmt.Errorf("%w: evaluation algorithm differs from published revision", domain.ErrInvalid)
	}
	if result.EvaluatedAt().Before(s.UpdatedAt) || result.EvaluatedAt().After(now) {
		return fmt.Errorf("%w: evaluation time is outside the current session version", domain.ErrInvalid)
	}
	s.Result = &result
	s.Status = Evaluated
	s.Version++
	s.UpdatedAt = now.UTC()
	return nil
}

func (s *Session) Expire(now time.Time) error {
	if err := s.checkTime(now); err != nil {
		return err
	}
	if s.Status == Expired {
		return nil
	}
	var deadline time.Time
	switch s.Status {
	case Scheduled:
		deadline = s.ValidUntil
	case InProgress:
		deadline = s.ExpiresAt
	default:
		return fmt.Errorf("%w: submitted and evaluated sessions do not expire", domain.ErrState)
	}
	if deadline.IsZero() {
		return fmt.Errorf("%w: session deadline is missing", domain.ErrInvalid)
	}
	if now.Before(deadline) {
		return fmt.Errorf("expire session: %w", domain.ErrNotExpired)
	}
	if err := s.checkChange(now); err != nil {
		return err
	}
	s.Status = Expired
	s.Version++
	s.UpdatedAt = now.UTC()
	return nil
}

func (s *Session) ExpectVersion(expected int64) error {
	if s == nil || expected < 1 || s.Version != expected {
		return fmt.Errorf("%w: session version differs", domain.ErrVersionConflict)
	}
	return nil
}

func (s *Session) checkTime(now time.Time) error {
	if s == nil || s.ID == uuid.Nil || now.IsZero() || now.Before(s.UpdatedAt) || s.Version < 1 {
		return fmt.Errorf("%w: invalid session change time or version", domain.ErrInvalid)
	}
	return nil
}

func (s *Session) checkChange(now time.Time) error {
	if err := s.checkTime(now); err != nil {
		return err
	}
	if s.Version == math.MaxInt64 {
		return fmt.Errorf("%w: session version overflow", domain.ErrInvalid)
	}
	return nil
}

func (s *Session) RequireCandidate(candidateID uuid.UUID) error {
	if s == nil || candidateID == uuid.Nil || s.CandidateID != candidateID {
		return fmt.Errorf("session scope: %w", domain.ErrForbidden)
	}
	return nil
}

func (s *Session) LiveCodingExpiry(ttl time.Duration, now time.Time) (time.Time, error) {
	if err := s.RequireSubmissionWindow(now); err != nil {
		return time.Time{}, err
	}
	if ttl <= 0 {
		return time.Time{}, fmt.Errorf("live coding token TTL: %w", domain.ErrInvalid)
	}
	expires := now.Add(ttl)
	if s.ExpiresAt.Before(expires) {
		expires = s.ExpiresAt
	}
	return expires.UTC(), nil
}

func (s *Session) RequireEvaluation() error {
	if s == nil {
		return fmt.Errorf("evaluation session: %w", domain.ErrInvalid)
	}
	if s.Status == Evaluated {
		return fmt.Errorf("evaluation cannot be recalculated: %w", domain.ErrImmutable)
	}
	if s.Status != Submitted {
		return fmt.Errorf("evaluation requires submitted session: %w", domain.ErrState)
	}
	return nil
}

func (s *Session) IsReviewer(identityID uuid.UUID) bool {
	return s != nil && identityID != uuid.Nil && slices.Contains(s.ReviewerIdentityIDs, identityID)
}

func (s *Session) TasksVisible() bool {
	return s != nil && !s.StartedAt.IsZero()
}
