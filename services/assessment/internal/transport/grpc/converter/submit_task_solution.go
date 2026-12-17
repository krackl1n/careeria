package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/assessment/v1"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/readmodel"
)

type SubmitTaskSolutionInput struct {
	SessionID              uuid.UUID
	TaskID                 uuid.UUID
	RequestID              uuid.UUID
	ExpectedSessionVersion int64
	Language               string
	SourceCode             string
}

func ToSubmitTaskSolutionInput(req *pb.SubmitTaskSolutionRequest) (SubmitTaskSolutionInput, error) {
	var out SubmitTaskSolutionInput
	if req == nil {
		return out, status.Error(codes.InvalidArgument, "request is required")
	}

	var err error
	out.SessionID, err = requestUUID(req.GetSessionId(), "session_id")
	if err != nil {
		return out, err
	}

	out.TaskID, err = requestUUID(req.GetTaskId(), "task_id")
	if err != nil {
		return out, err
	}

	out.RequestID, err = requestUUID(req.GetCreateRequestId(), "create_request_id")
	if err != nil {
		return out, err
	}

	out.ExpectedSessionVersion = req.GetExpectedSessionVersion()
	out.Language = req.GetLanguage()
	out.SourceCode = req.GetSourceCode()

	return out, nil
}

func FromSubmitTaskSolutionOutput(value readmodel.SubmissionResult, version int64) (*pb.SubmitTaskSolutionResponse, error) {
	resultSubmission, err := protoSubmission(value)
	if err != nil {
		return nil, err
	}

	return &pb.SubmitTaskSolutionResponse{
		Submission:     resultSubmission,
		SessionVersion: version,
	}, nil
}
