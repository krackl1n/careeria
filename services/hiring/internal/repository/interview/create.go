package interview

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/hiring/internal/domain/interview"
	"github.com/krackl1n/careeria/services/hiring/internal/repository"
)

func (r *PostgresRepository) Create(ctx context.Context, entity *domain.Interview) error {
	if entity == nil || entity.Version != 1 || len(entity.Participants) == 0 || len(entity.Feedbacks) > 0 {
		return fmt.Errorf("interview.Create: %w", repository.ErrInvalid)
	}
	ids := make([]uuid.UUID, len(entity.Participants))
	roles := make([]string, len(entity.Participants))
	for index, participant := range entity.Participants {
		ids[index] = participant.UserID
		roles[index] = string(participant.Role)
	}
	const query = `
WITH inserted AS (
 INSERT INTO public.interviews (
  id,application_id,interview_type,meeting_format,status,scheduled_start_at,scheduled_end_at,meeting_room_url,version,created_at,updated_at
 ) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
 RETURNING id
)
INSERT INTO public.interview_participants (interview_id,identity_id,role)
SELECT inserted.id,participant.identity_id,participant.role
FROM inserted
CROSS JOIN UNNEST($12::uuid[],$13::text[]) AS participant(identity_id,role)
`
	_, err := r.client.Executor(ctx).Exec(
		ctx,
		query,
		entity.ID,
		entity.ApplicationID,
		string(entity.InterviewType),
		string(entity.Format),
		string(entity.Status),
		entity.ScheduledStartTime,
		entity.ScheduledEndTime,
		entity.MeetingRoomURL,
		entity.Version,
		entity.CreatedAt,
		entity.UpdatedAt,
		ids,
		roles,
	)
	return databaseErrors.Translate("interview.Create", err)
}
