package converter

import (
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/assessment/v1"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/session"
)

func sessionStatus(value pb.SessionStatus) (session.Status, error) {
	switch value {
	case pb.SessionStatus_SESSION_STATUS_SCHEDULED:
		return session.Scheduled, nil
	case pb.SessionStatus_SESSION_STATUS_IN_PROGRESS:
		return session.InProgress, nil
	case pb.SessionStatus_SESSION_STATUS_SUBMITTED:
		return session.Submitted, nil
	case pb.SessionStatus_SESSION_STATUS_EVALUATED:
		return session.Evaluated, nil
	case pb.SessionStatus_SESSION_STATUS_EXPIRED:
		return session.Expired, nil
	default:
		return "", status.Error(codes.InvalidArgument, "unknown session status")
	}
}

func protoSessionStatus(value session.Status) (pb.SessionStatus, error) {
	switch value {
	case session.Scheduled:
		return pb.SessionStatus_SESSION_STATUS_SCHEDULED, nil
	case session.InProgress:
		return pb.SessionStatus_SESSION_STATUS_IN_PROGRESS, nil
	case session.Submitted:
		return pb.SessionStatus_SESSION_STATUS_SUBMITTED, nil
	case session.Evaluated:
		return pb.SessionStatus_SESSION_STATUS_EVALUATED, nil
	case session.Expired:
		return pb.SessionStatus_SESSION_STATUS_EXPIRED, nil
	default:
		return 0, status.Error(codes.Internal, "unknown session status")
	}
}
