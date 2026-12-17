package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/assessment/v1"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/revision"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/task"
)

type UpdateRevisionInput struct {
	TemplateID      uuid.UUID
	RevisionID      uuid.UUID
	ExpectedVersion int64
	Configuration   revision.Configuration
	Tasks           []task.Task
}

func ToUpdateRevisionInput(req *pb.UpdateRevisionRequest) (UpdateRevisionInput, error) {
	var out UpdateRevisionInput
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

	if req.GetConfiguration() == nil {
		return out, status.Error(codes.InvalidArgument, "configuration is required")
	}

	out.Configuration, err = configuration(req.GetConfiguration())
	if err != nil {
		return out, err
	}

	out.Tasks, err = assessmentTasks(req.GetTasks(), out.RevisionID)
	if err != nil {
		return out, err
	}

	return out, nil
}

func FromUpdateRevisionOutput(value *revision.Revision) (*pb.UpdateRevisionResponse, error) {
	resultRevision, err := protoRevision(value)
	if err != nil {
		return nil, err
	}

	return &pb.UpdateRevisionResponse{
		Revision: resultRevision,
	}, nil
}
