package uploadsession

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/file/internal/domain"
)

type Session struct {
	ID                     uuid.UUID
	FileID                 uuid.UUID
	InitialBindingID       uuid.UUID
	CallerService          string
	BeginOperationID       uuid.UUID
	RequestHash            string
	State                  State
	MultipartUploadID      string
	ExpiresAt              time.Time
	LastUploadURLExpiresAt time.Time
	Version                int64
	CreatedAt              time.Time
	UpdatedAt              time.Time
}

func New(id, fileID, initialBindingID, operationID uuid.UUID, callerService, requestHash string, expiresAt, now time.Time) (*Session, error) {
	if id == uuid.Nil || fileID == uuid.Nil || initialBindingID == uuid.Nil || operationID == uuid.Nil || strings.TrimSpace(callerService) == "" || strings.TrimSpace(requestHash) == "" || now.IsZero() || !expiresAt.After(now) {
		return nil, fmt.Errorf("%w: invalid upload identity, initiator, hash or expiry", domain.ErrInvalid)
	}
	return &Session{
		ID:               id,
		FileID:           fileID,
		InitialBindingID: initialBindingID,
		CallerService:    callerService,
		BeginOperationID: operationID,
		RequestHash:      requestHash,
		State:            Initializing,
		ExpiresAt:        expiresAt.UTC(),
		Version:          1,
		CreatedAt:        now.UTC(),
		UpdatedAt:        now.UTC(),
	}, nil
}

func (s *Session) ExpectVersion(expected int64) error {
	if expected < 1 || s.Version != expected {
		return fmt.Errorf("%w: expected upload version %d, actual %d", domain.ErrConflict, expected, s.Version)
	}
	return nil
}

func (s *Session) MatchBegin(callerService string, operationID uuid.UUID, requestHash string) error {
	if callerService != s.CallerService {
		return fmt.Errorf("%w: upload caller differs", domain.ErrForbidden)
	}
	if operationID != s.BeginOperationID || requestHash != s.RequestHash {
		return fmt.Errorf("%w: begin attributes differ", domain.ErrOperationReused)
	}
	return nil
}

func (s *Session) checkChange(now time.Time) error {
	if now.IsZero() || now.Before(s.UpdatedAt) || s.Version < 1 || s.Version == math.MaxInt64 {
		return fmt.Errorf("%w: invalid upload change time or version", domain.ErrInvalid)
	}
	return nil
}

func (s *Session) RequireUnexpired(now time.Time) error {
	if !now.Before(s.ExpiresAt) {
		return fmt.Errorf("%w: upload deadline reached", domain.ErrExpired)
	}
	return nil
}

func (s *Session) Initialize(multipartUploadID string, now time.Time) error {
	if s.State != Initializing {
		return fmt.Errorf("%w: upload is no longer initializing", domain.ErrState)
	}
	if strings.TrimSpace(multipartUploadID) == "" {
		return fmt.Errorf("%w: multipart upload ID is required", domain.ErrInvalid)
	}
	if err := s.checkChange(now); err != nil {
		return err
	}
	if err := s.RequireUnexpired(now); err != nil {
		return err
	}
	s.MultipartUploadID = multipartUploadID
	s.State = Uploading
	s.Version++
	s.UpdatedAt = now.UTC()
	return nil
}

func (s *Session) RecordWriteGrant(expiresAt, now time.Time) error {
	if s.State != Uploading {
		return fmt.Errorf("%w: upload no longer accepts write grants", domain.ErrState)
	}
	if err := s.checkChange(now); err != nil {
		return err
	}
	if err := s.RequireUnexpired(now); err != nil {
		return err
	}
	if !expiresAt.After(now) || expiresAt.After(s.ExpiresAt) {
		return fmt.Errorf("%w: write grant must expire within the session", domain.ErrInvalid)
	}
	if expiresAt.After(s.LastUploadURLExpiresAt) {
		s.LastUploadURLExpiresAt = expiresAt.UTC()
	}
	s.Version++
	s.UpdatedAt = now.UTC()
	return nil
}

func (s *Session) StartCompletion(now time.Time) error {
	if s.State != Uploading || s.MultipartUploadID == "" {
		return fmt.Errorf("%w: upload is not ready to complete", domain.ErrState)
	}
	if err := s.checkChange(now); err != nil {
		return err
	}
	if err := s.RequireUnexpired(now); err != nil {
		return err
	}
	s.State = Completing
	s.Version++
	s.UpdatedAt = now.UTC()
	return nil
}

func (s *Session) Complete(now time.Time) error {
	if s.State != Completing {
		return fmt.Errorf("%w: upload is not completing", domain.ErrState)
	}
	if err := s.checkChange(now); err != nil {
		return err
	}
	if err := s.RequireUnexpired(now); err != nil {
		return err
	}
	s.State = Completed
	s.Version++
	s.UpdatedAt = now.UTC()
	return nil
}

func (s *Session) Cancel(now time.Time) error {
	if !s.State.Open() {
		return fmt.Errorf("%w: upload is terminal", domain.ErrState)
	}
	if err := s.checkChange(now); err != nil {
		return err
	}
	s.State = Cancelled
	s.Version++
	s.UpdatedAt = now.UTC()
	return nil
}

func (s *Session) Expire(now time.Time) error {
	if !s.State.Open() {
		return fmt.Errorf("%w: upload is terminal", domain.ErrState)
	}
	if err := s.checkChange(now); err != nil {
		return err
	}
	if now.Before(s.ExpiresAt) {
		return fmt.Errorf("%w: upload expiry has not been reached", domain.ErrState)
	}
	s.State = Expired
	s.Version++
	s.UpdatedAt = now.UTC()
	return nil
}

func (s *Session) CleanupNotBefore(grace time.Duration) (time.Time, error) {
	if grace < 0 {
		return time.Time{}, fmt.Errorf("%w: cleanup grace cannot be negative", domain.ErrInvalid)
	}
	deadline := s.ExpiresAt
	if s.LastUploadURLExpiresAt.After(deadline) {
		deadline = s.LastUploadURLExpiresAt
	}
	return deadline.Add(grace).UTC(), nil
}

func (s *Session) RequireCaller(caller string) error {
	if s.CallerService != caller {
		return fmt.Errorf("%w: upload belongs to another service", domain.ErrForbidden)
	}
	return nil
}

func (s *Session) RequireCompleted() error {
	if s.State != Completed {
		return fmt.Errorf("%w: upload is not completed", domain.ErrState)
	}
	return nil
}

func (s *Session) DueToExpire(now time.Time) bool { return s.State.Open() && !now.Before(s.ExpiresAt) }
