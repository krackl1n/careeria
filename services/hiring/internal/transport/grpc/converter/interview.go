package converter

import (
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	i "github.com/krackl1n/careeria/services/hiring/internal/domain/interview"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func Interview(value *i.Interview) (*pb.Interview, error) {
	if value == nil {
		return nil, status.Error(codes.Internal, "missing interview")
	}
	kind, err := InterviewTypeToProto(value.InterviewType)
	if err != nil {
		return nil, err
	}
	format, err := MeetingFormatToProto(value.Format)
	if err != nil {
		return nil, err
	}
	state, err := InterviewStatusToProto(value.Status)
	if err != nil {
		return nil, err
	}
	start, err := responseTime(value.ScheduledStartTime)
	if err != nil {
		return nil, err
	}
	end, err := responseTime(value.ScheduledEndTime)
	if err != nil {
		return nil, err
	}
	created, err := responseTime(value.CreatedAt)
	if err != nil {
		return nil, err
	}
	updated, err := responseTime(value.UpdatedAt)
	if err != nil {
		return nil, err
	}
	participants := make([]*pb.InterviewParticipant, 0, len(value.Participants))
	for _, item := range value.Participants {
		role, err := ParticipantRoleToProto(item.Role)
		if err != nil {
			return nil, err
		}
		participants = append(participants, &pb.InterviewParticipant{IdentityId: item.UserID.String(), Role: role})
	}
	feedback := make([]*pb.InterviewFeedback, 0, len(value.Feedbacks))
	for _, item := range value.Feedbacks {
		at, err := responseTime(item.SubmittedAt)
		if err != nil {
			return nil, err
		}
		feedback = append(
			feedback,
			&pb.InterviewFeedback{
				InterviewerIdentityId: item.InterviewerUserID.String(),
				Score:                 int32(item.Score),
				Notes:                 item.Notes,
				SubmittedAt:           at,
			},
		)
	}
	return &pb.Interview{
		Id:               value.ID.String(),
		ApplicationId:    value.ApplicationID.String(),
		InterviewType:    kind,
		Format:           format,
		Status:           state,
		ScheduledStartAt: start,
		ScheduledEndAt:   end,
		MeetingRoomUrl:   value.MeetingRoomURL,
		Participants:     participants,
		Feedback:         feedback,
		Version:          value.Version,
		CreatedAt:        created,
		UpdatedAt:        updated,
	}, nil
}
