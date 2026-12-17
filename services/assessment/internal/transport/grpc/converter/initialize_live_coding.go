package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/assessment/v1"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/readmodel"
)

type InitializeLiveCodingInput struct {
	SessionID uuid.UUID
}

func ToInitializeLiveCodingInput(req *pb.InitializeLiveCodingRequest) (InitializeLiveCodingInput, error) {
	var out InitializeLiveCodingInput
	if req == nil {
		return out, status.Error(codes.InvalidArgument, "request is required")
	}

	var err error
	out.SessionID, err = requestUUID(req.GetSessionId(), "session_id")
	if err != nil {
		return out, err
	}

	return out, nil
}

func FromInitializeLiveCodingOutput(value readmodel.LiveCodingAccess) (*pb.InitializeLiveCodingResponse, error) {
	resultAccess, err := protoLiveCodingAccess(value)
	if err != nil {
		return nil, err
	}

	return &pb.InitializeLiveCodingResponse{
		Access: resultAccess,
	}, nil
}
