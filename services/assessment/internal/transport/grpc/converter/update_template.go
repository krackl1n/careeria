package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/assessment/v1"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/template"
)

type UpdateTemplateInput struct {
	TemplateID      uuid.UUID
	ExpectedVersion int64
	Title           string
}

func ToUpdateTemplateInput(req *pb.UpdateTemplateRequest) (UpdateTemplateInput, error) {
	var out UpdateTemplateInput
	if req == nil {
		return out, status.Error(codes.InvalidArgument, "request is required")
	}

	var err error
	out.TemplateID, err = requestUUID(req.GetTemplateId(), "template_id")
	if err != nil {
		return out, err
	}

	out.ExpectedVersion = req.GetExpectedVersion()
	out.Title = req.GetTitle()

	return out, nil
}

func FromUpdateTemplateOutput(value *template.Template) (*pb.UpdateTemplateResponse, error) {
	resultTemplate, err := protoTemplate(value)
	if err != nil {
		return nil, err
	}

	return &pb.UpdateTemplateResponse{
		Template: resultTemplate,
	}, nil
}
