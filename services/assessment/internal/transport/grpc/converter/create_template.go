package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/assessment/v1"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/revision"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/template"
)

type CreateTemplateInput struct {
	CompanyID     uuid.UUID
	RequestID     uuid.UUID
	Title         string
	Configuration revision.Configuration
}

func ToCreateTemplateInput(req *pb.CreateTemplateRequest) (CreateTemplateInput, error) {
	var out CreateTemplateInput
	if req == nil {
		return out, status.Error(codes.InvalidArgument, "request is required")
	}

	var err error
	out.CompanyID, err = requestUUID(req.GetCompanyId(), "company_id")
	if err != nil {
		return out, err
	}

	out.RequestID, err = requestUUID(req.GetCreateRequestId(), "create_request_id")
	if err != nil {
		return out, err
	}

	out.Title = req.GetTitle()

	out.Configuration, err = configuration(req.GetInitialRevision())
	if err != nil {
		return out, err
	}

	return out, nil
}

func FromCreateTemplateOutput(value *template.Template, first *revision.Revision) (*pb.CreateTemplateResponse, error) {
	resultTemplate, err := protoTemplate(value)
	if err != nil {
		return nil, err
	}

	resultRevision, err := protoRevision(first)
	if err != nil {
		return nil, err
	}

	return &pb.CreateTemplateResponse{
		Template: resultTemplate,
		Revision: resultRevision,
	}, nil
}
