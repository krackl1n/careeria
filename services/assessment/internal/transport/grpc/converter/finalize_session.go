package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/assessment/v1"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/session"
)

type FinalizeSessionInput struct {
	SessionID       uuid.UUID
	ExpectedVersion int64
}

func ToFinalizeSessionInput(req *pb.FinalizeSessionRequest) (FinalizeSessionInput, error) {
	var out FinalizeSessionInput
	if req == nil {
		return out, status.Error(codes.InvalidArgument, "request is required")
	}

	var err error
	out.SessionID, err = requestUUID(req.GetSessionId(), "session_id")
	if err != nil {
		return out, err
	}

	out.ExpectedVersion = req.GetExpectedVersion()

	return out, nil
}

func FromFinalizeSessionOutput(value *session.Session) (*pb.FinalizeSessionResponse, error) {
	resultSession, err := protoSession(value)
	if err != nil {
		return nil, err
	}

	return &pb.FinalizeSessionResponse{
		Session: resultSession,
	}, nil
}
