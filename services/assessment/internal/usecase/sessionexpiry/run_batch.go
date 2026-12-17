package sessionexpiry

import (
	"context"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/assessment/internal/domain/event"
	"github.com/krackl1n/careeria/services/assessment/internal/usecase/apperr"
)

func (s *Service) RunBatch(ctx context.Context, limit int) (int, error) {
	count := 0
	err := s.transactions.Do(ctx, func(tx context.Context) error {
		now := s.clock.Now().UTC()
		sessions, err := s.sessions.LockExpired(tx, now, limit)
		if err != nil {
			return apperr.Dependency("lock expired sessions", err)
		}

		versions := make([]int64, len(sessions))
		ids := make([]uuid.UUID, 0, len(sessions))
		eventIDs := make([]uuid.UUID, 0, len(sessions))
		aggregateIDs := make([]uuid.UUID, 0, len(sessions))
		eventVersions := make([]int64, 0, len(sessions))
		payloads := make([][]byte, 0, len(sessions))
		for i, current := range sessions {
			versions[i] = current.Version
			if err := current.Expire(now); err != nil {
				return apperr.Domain("expire session", err)
			}

			payload, err := s.encoder.Encode(event.AssessmentExpired{
				SessionID:     current.ID,
				CandidateID:   current.CandidateID,
				ApplicationID: current.ApplicationID,
				Version:       current.Version,
				ExpiredAt:     now,
			})
			if err != nil {
				return apperr.New(apperr.Internal, "assessment_event_encoding_failed", "could not encode AssessmentExpired", err)
			}

			ids = append(ids, s.ids.New())
			eventIDs = append(eventIDs, s.ids.New())
			aggregateIDs = append(aggregateIDs, current.ID)
			eventVersions = append(eventVersions, current.Version)
			payloads = append(payloads, payload)
		}

		if err := s.sessions.UpdateMany(tx, sessions, versions); err != nil {
			return apperr.Dependency("save expired sessions", err)
		}

		if err := s.outbox.CreateMany(
			tx, ids, eventIDs, aggregateIDs,
			"AssessmentSession", "AssessmentExpired",
			eventVersions, payloads, now,
		); err != nil {
			return apperr.Dependency("save expiry events", err)
		}

		count = len(sessions)
		return nil
	})
	if err != nil {
		return 0, apperr.Dependency("expire sessions transaction", err)
	}

	return count, nil
}
