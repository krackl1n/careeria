package interview

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	i "github.com/krackl1n/careeria/services/hiring/internal/domain/interview"
)

type Service interface {
	ScheduleInterview(
		ctx context.Context,
		applicationID uuid.UUID,
		actorID uuid.UUID,
		kind i.InterviewType,
		format i.MeetingFormat,
		start time.Time,
		end time.Time,
		participants []i.Participant,
		location string,
	) (uuid.UUID, error)
	CompleteInterview(ctx context.Context, interviewID uuid.UUID, actorID uuid.UUID, expectedVersion int64) error
	CancelInterview(
		ctx context.Context,
		interviewID uuid.UUID,
		actorID uuid.UUID,
		expectedVersion int64,
		reason string,
	) error
	SubmitFeedback(
		ctx context.Context,
		interviewID uuid.UUID,
		actorID uuid.UUID,
		expectedVersion int64,
		score int,
		notes string,
	) error
	GetInterview(ctx context.Context, interviewID uuid.UUID, actorID uuid.UUID) (*i.Interview, error)
	ListInterviewsByApplication(ctx context.Context, applicationID uuid.UUID, actorID uuid.UUID) ([]*i.Interview, error)
	GetMeetingAccess(ctx context.Context, interviewID uuid.UUID, actorID uuid.UUID) (*i.MeetingAccess, error)
}

type Handler struct {
	pb.UnimplementedInterviewServiceServer
	service Service
}

func NewHandler(service Service) (*Handler, error) {
	if service == nil {
		return nil, errors.New("interview service is required")
	}
	return &Handler{service: service}, nil
}
