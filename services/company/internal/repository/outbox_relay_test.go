package repository_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/krackl1n/careeria/services/company/internal/repository/outbox"
)

func TestRelayClaimPending(t *testing.T) {
	for _, tc := range []struct {
		name  string
		crash bool
	}{
		{name: "retry after publish failure"},
		{name: "reclaim after crash", crash: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := newDatabase(t)
			ctx := t.Context()
			id, eventID, aggregateID := uuid.New(), uuid.New(), uuid.New()
			err := db.outbox.Create(ctx, id, eventID, aggregateID, "Invitation", "InvitationCreated", 1, []byte(`{"schema_version":1}`), db.now)
			require.NoError(t, err)
			relay := outbox.NewRelay(db.client, time.Minute, time.Minute)
			first, err := relay.ClaimPending(ctx, 10)
			require.NoError(t, err)
			require.Len(t, first, 1)
			require.Equal(t, eventID, first[0].Message.EventID)
			require.Equal(t, aggregateID, first[0].Message.AggregateID)
			if !tc.crash {
				require.NoError(t, relay.MarkFailed(ctx, first[0], errors.New("temporary outage")))
			}
			held, err := relay.ClaimPending(ctx, 10)
			require.NoError(t, err)
			require.Empty(t, held)
			_, err = db.client.Executor(ctx).Exec(ctx, `
    UPDATE public.outbox_messages SET processing_started_at=now()-interval '2 minutes',
     next_attempt_at=now()-interval '1 minute' WHERE id=$1`, id)
			require.NoError(t, err)
			second, err := relay.ClaimPending(ctx, 10)
			require.NoError(t, err)
			require.Len(t, second, 1)
			require.NotEqual(t, first[0].ClaimToken, second[0].ClaimToken)
			require.NoError(t, relay.MarkPublished(ctx, first))
			require.NoError(t, relay.MarkFailed(ctx, first[0], errors.New("late failure")))
			var status string
			require.NoError(t, db.client.Executor(ctx).QueryRow(ctx, "SELECT status FROM public.outbox_messages WHERE id=$1", id).Scan(&status))
			require.Equal(t, "PROCESSING", status)
			require.NoError(t, relay.MarkPublished(ctx, second))
			require.NoError(t, db.client.Executor(ctx).QueryRow(ctx, "SELECT status FROM public.outbox_messages WHERE id=$1", id).Scan(&status))
			require.Equal(t, "PUBLISHED", status)
		})
	}
}
