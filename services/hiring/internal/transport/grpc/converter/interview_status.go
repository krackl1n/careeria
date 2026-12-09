package converter

import (
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	domain "github.com/krackl1n/careeria/services/hiring/internal/domain/interview"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func InterviewStatusToProto(value domain.InterviewStatus) (pb.InterviewStatus, error) {
	switch value {
	case domain.StatusScheduled:
		return pb.InterviewStatus_INTERVIEW_STATUS_SCHEDULED, nil
	case domain.StatusCompleted:
		return pb.InterviewStatus_INTERVIEW_STATUS_COMPLETED, nil
	case domain.StatusCancelled:
		return pb.InterviewStatus_INTERVIEW_STATUS_CANCELLED, nil
	default:
		return 0, status.Error(codes.Internal, "invalid hiring resource interview_status")
	}
}
