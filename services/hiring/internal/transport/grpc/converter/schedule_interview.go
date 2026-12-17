package converter

import (
	"time"

	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	i "github.com/krackl1n/careeria/services/hiring/internal/domain/interview"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ScheduleInterviewInput struct {
	ApplicationID uuid.UUID
	Type          i.InterviewType
	Format        i.MeetingFormat
	Start         time.Time
	End           time.Time
	Participants  []i.Participant
	Location      string
}

func ToScheduleInterviewInput(req *pb.ScheduleInterviewRequest) (ScheduleInterviewInput, error) {
	var out ScheduleInterviewInput
	if req == nil {
		return out, status.Error(codes.InvalidArgument, "request is required")
	}
	var err error
	out.ApplicationID, err = UUID(req.ApplicationId, "application_id")
	if err != nil {
		return out, err
	}
	out.Type, err = InterviewTypeFromProto(req.InterviewType)
	if err != nil {
		return out, err
	}
	out.Format, err = MeetingFormatFromProto(req.Format)
	if err != nil {
		return out, err
	}
	out.Start, err = requestTime(req.ScheduledStartAt, "scheduled_start_at")
	if err != nil {
		return out, err
	}
	out.End, err = requestTime(req.ScheduledEndAt, "scheduled_end_at")
	if err != nil {
		return out, err
	}
	out.Participants = make([]i.Participant, 0, len(req.Participants))
	for _, item := range req.Participants {
		if item == nil {
			return out, status.Error(codes.InvalidArgument, "participant is required")
		}
		id, err := UUID(item.IdentityId, "participant.identity_id")
		if err != nil {
			return out, err
		}
		role, err := ParticipantRoleFromProto(item.Role)
		if err != nil {
			return out, err
		}
		out.Participants = append(out.Participants, i.Participant{UserID: id, Role: role})
	}
	out.Location = req.Location
	return out, nil
}

func ToScheduleInterviewResponse(value uuid.UUID) (*pb.ScheduleInterviewResponse, error) {
	if value == uuid.Nil {
		return nil, status.Error(codes.Internal, "missing created resource ID")
	}
	return &pb.ScheduleInterviewResponse{InterviewId: value.String()}, nil
}
