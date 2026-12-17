package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/assessment/v1"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/revision"
)

type CreateRevisionInput struct {
	TemplateID              uuid.UUID
	RequestID               uuid.UUID
	ExpectedTemplateVersion int64
	Configuration           revision.Configuration
}

func ToCreateRevisionInput(req *pb.CreateRevisionRequest) (CreateRevisionInput, error) {
	var out CreateRevisionInput
	if req == nil {
		return out, status.Error(codes.InvalidArgument, "request is required")
	}

	var err error
	out.TemplateID, err = requestUUID(req.GetTemplateId(), "template_id")
	if err != nil {
		return out, err
	}

	out.RequestID, err = requestUUID(req.GetCreateRequestId(), "create_request_id")
	if err != nil {
		return out, err
	}

	out.ExpectedTemplateVersion = req.GetExpectedTemplateVersion()

	out.Configuration, err = configuration(req.GetConfiguration())
	if err != nil {
		return out, err
	}

	return out, nil
}

func FromCreateRevisionOutput(value *revision.Revision, version int64) (*pb.CreateRevisionResponse, error) {
	resultRevision, err := protoRevision(value)
	if err != nil {
		return nil, err
	}

	return &pb.CreateRevisionResponse{
		Revision:        resultRevision,
		TemplateVersion: version,
	}, nil
}
