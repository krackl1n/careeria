package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/assessment/v1"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/revision"
)

type PublishRevisionInput struct {
	TemplateID      uuid.UUID
	RevisionID      uuid.UUID
	ExpectedVersion int64
}

func ToPublishRevisionInput(req *pb.PublishRevisionRequest) (PublishRevisionInput, error) {
	var out PublishRevisionInput
	if req == nil {
		return out, status.Error(codes.InvalidArgument, "request is required")
	}

	var err error
	out.TemplateID, err = requestUUID(req.GetTemplateId(), "template_id")
	if err != nil {
		return out, err
	}

	out.RevisionID, err = requestUUID(req.GetRevisionId(), "revision_id")
	if err != nil {
		return out, err
	}

	out.ExpectedVersion = req.GetExpectedVersion()

	return out, nil
}

func FromPublishRevisionOutput(value *revision.Revision) (*pb.PublishRevisionResponse, error) {
	resultRevision, err := protoRevision(value)
	if err != nil {
		return nil, err
	}

	return &pb.PublishRevisionResponse{
		Revision: resultRevision,
	}, nil
}
