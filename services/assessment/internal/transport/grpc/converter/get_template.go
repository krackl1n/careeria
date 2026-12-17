package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/assessment/v1"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/template"
)

type GetTemplateInput struct {
	TemplateID uuid.UUID
}

func ToGetTemplateInput(req *pb.GetTemplateRequest) (GetTemplateInput, error) {
	var out GetTemplateInput
	if req == nil {
		return out, status.Error(codes.InvalidArgument, "request is required")
	}

	var err error
	out.TemplateID, err = requestUUID(req.GetTemplateId(), "template_id")
	if err != nil {
		return out, err
	}

	return out, nil
}

func FromGetTemplateOutput(value *template.Template) (*pb.GetTemplateResponse, error) {
	resultTemplate, err := protoTemplate(value)
	if err != nil {
		return nil, err
	}

	return &pb.GetTemplateResponse{
		Template: resultTemplate,
	}, nil
}
