package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/assessment/v1"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/readmodel"
)

type StartSessionInput struct {
	SessionID       uuid.UUID
	ExpectedVersion int64
}

func ToStartSessionInput(req *pb.StartSessionRequest) (StartSessionInput, error) {
	var out StartSessionInput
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

func FromStartSessionOutput(value readmodel.SessionDetails) (*pb.StartSessionResponse, error) {
	resultSession, err := protoSession(value.Session)
	if err != nil {
		return nil, err
	}

	resultOverview, err := protoOverview(value.Overview)
	if err != nil {
		return nil, err
	}

	return &pb.StartSessionResponse{
		Session:  resultSession,
		Tasks:    protoSessionTasks(value.Tasks),
		Overview: resultOverview,
	}, nil
}
