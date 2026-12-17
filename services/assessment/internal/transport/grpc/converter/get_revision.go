package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/assessment/v1"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/revision"
)

type GetRevisionInput struct {
	TemplateID uuid.UUID
	RevisionID uuid.UUID
}

func ToGetRevisionInput(req *pb.GetRevisionRequest) (GetRevisionInput, error) {
	var out GetRevisionInput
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

	return out, nil
}

func FromGetRevisionOutput(value *revision.Revision) (*pb.GetRevisionResponse, error) {
	resultRevision, err := protoRevision(value)
	if err != nil {
		return nil, err
	}

	return &pb.GetRevisionResponse{
		Revision: resultRevision,
	}, nil
}
