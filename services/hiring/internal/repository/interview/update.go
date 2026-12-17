package interview

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/hiring/internal/domain/interview"
	"github.com/krackl1n/careeria/services/hiring/internal/repository"
)

func (r *PostgresRepository) Update(ctx context.Context, entity *domain.Interview, expected int64) error {
	if entity == nil || expected < 1 {
		return fmt.Errorf("interview.Update: %w", repository.ErrInvalid)
	}
	if entity.Version-1 != expected {
		return fmt.Errorf("interview.Update: %w", domain.ErrVersionConflict)
	}
	authors := make([]uuid.UUID, len(entity.Feedbacks))
	scores := make([]int64, len(entity.Feedbacks))
	notes := make([]string, len(entity.Feedbacks))
	times := make([]time.Time, len(entity.Feedbacks))
	for index, feedback := range entity.Feedbacks {
		authors[index] = feedback.InterviewerUserID
		scores[index] = int64(feedback.Score)
		notes[index] = feedback.Notes
		times[index] = feedback.SubmittedAt
	}
	const query = `
WITH updated AS (
 UPDATE public.interviews
 SET status=$3,meeting_room_url=$4,version=$5,updated_at=$7
 WHERE id=$1 AND application_id=$2 AND created_at=$6 AND version=$8
 RETURNING id
), saved AS (
 INSERT INTO public.interview_feedback (interview_id,author_id,score,notes,submitted_at)
 SELECT updated.id,feedback.author_id,feedback.score,feedback.notes,feedback.submitted_at
 FROM updated
 CROSS JOIN UNNEST($9::uuid[],$10::bigint[],$11::text[],$12::timestamptz[]) AS feedback(author_id,score,notes,submitted_at)
 ON CONFLICT (interview_id,author_id) DO NOTHING
)
SELECT EXISTS(SELECT 1 FROM updated)
`
	var updated bool
	err := r.client.Executor(ctx).QueryRow(
		ctx,
		query,
		entity.ID,
		entity.ApplicationID,
		string(entity.Status),
		entity.MeetingRoomURL,
		entity.Version,
		entity.CreatedAt,
		entity.UpdatedAt,
		expected,
		authors,
		scores,
		notes,
		times,
	).Scan(&updated)
	if err != nil {
		return databaseErrors.Translate("interview.Update", err)
	}
	if !updated {
		return fmt.Errorf("interview.Update: %w", domain.ErrVersionConflict)
	}
	return nil
}
