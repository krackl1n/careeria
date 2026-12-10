package interview

import (
	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/hiring/internal/domain/interview"
)

func toDomain(models []row) []*domain.Interview {
	result := make([]*domain.Interview, 0)
	byID := make(map[uuid.UUID]*domain.Interview)
	for _, m := range models {
		entity, ok := byID[m.ID]
		if !ok {
			entity = &domain.Interview{
				ID:                 m.ID,
				ApplicationID:      m.ApplicationID,
				InterviewType:      domain.InterviewType(m.InterviewType),
				Format:             domain.MeetingFormat(m.Format),
				Status:             domain.InterviewStatus(m.Status),
				ScheduledStartTime: m.Start,
				ScheduledEndTime:   m.End,
				MeetingRoomURL:     m.Room.String,
				Version:            m.Version,
				CreatedAt:          m.CreatedAt,
				UpdatedAt:          m.UpdatedAt,
				Participants:       make([]domain.Participant, 0),
				Feedbacks:          make([]domain.Feedback, 0),
			}
			result = append(result, entity)
			byID[m.ID] = entity
		}
		if m.ParticipantID.Valid {
			actor := uuid.UUID(m.ParticipantID.Bytes)
			entity.Participants = append(
				entity.Participants,
				domain.Participant{UserID: actor, Role: domain.ParticipantRole(m.Role.String)},
			)
			if m.Score.Valid {
				entity.Feedbacks = append(
					entity.Feedbacks,
					domain.Feedback{
						InterviewerUserID: actor,
						Score:             int(m.Score.Int32),
						Notes:             m.Notes.String,
						SubmittedAt:       m.SubmittedAt.Time,
					},
				)
			}
		}
	}
	return result
}
