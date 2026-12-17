package runnerdispatch

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/assessment/internal/domain/event"
	"github.com/krackl1n/careeria/services/assessment/internal/usecase/apperr"
)

type completionBatch []event.TaskSubmissionCompleted

func (batch completionBatch) Save(
	ctx context.Context,
	outbox OutboxRepository,
	encoder EventEncoder,
	ids IDGenerator,
	now time.Time,
) error {
	if len(batch) == 0 {
		return nil
	}

	rows := make([]uuid.UUID, len(batch))
	eventIDs := make([]uuid.UUID, len(batch))
	submissionIDs := make([]uuid.UUID, len(batch))
	versions := make([]int64, len(batch))
	payloads := make([][]byte, len(batch))

	for i, completed := range batch {
		payload, err := encoder.Encode(completed)
		if err != nil {
			return apperr.New(apperr.Internal, "assessment_event_encoding_failed", "could not encode TaskSubmissionCompleted", err)
		}

		rows[i] = ids.New()
		eventIDs[i] = ids.New()
		submissionIDs[i] = completed.SubmissionID
		versions[i] = completed.Version
		payloads[i] = payload
	}

	err := outbox.CreateMany(
		ctx, rows, eventIDs, submissionIDs,
		"TaskSubmission", "TaskSubmissionCompleted",
		versions, payloads, now,
	)

	return apperr.Dependency("save runner result events", err)
}
