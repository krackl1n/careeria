package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/assessment/v1"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/readmodel"
)

type ListCompanyTemplatesInput struct {
	CompanyID uuid.UUID
	Limit     int
	Cursor    *readmodel.TimeCursor
}

func ToListCompanyTemplatesInput(req *pb.ListCompanyTemplatesRequest, defaultSize int) (ListCompanyTemplatesInput, error) {
	var out ListCompanyTemplatesInput
	if req == nil {
		return out, status.Error(codes.InvalidArgument, "request is required")
	}

	var err error
	out.CompanyID, err = requestUUID(req.GetCompanyId(), "company_id")
	if err != nil {
		return out, err
	}

	out.Limit = pageSize(req.GetPageSize(), defaultSize)

	out.Cursor, err = decodeCursor(req.GetPageToken(), pageScope{Collection: "templates", ResourceID: out.CompanyID})
	if err != nil {
		return out, err
	}

	return out, nil
}

func FromListCompanyTemplatesOutput(value readmodel.TemplatePage, companyID uuid.UUID) (*pb.ListCompanyTemplatesResponse, error) {
	items := make([]*pb.AssessmentTemplate, len(value.Templates))
	for i, item := range value.Templates {
		converted, err := protoTemplate(item)
		if err != nil {
			return nil, err
		}

		items[i] = converted
	}

	token, err := encodeCursor(value.Next, pageScope{Collection: "templates", ResourceID: companyID})
	if err != nil {
		return nil, err
	}

	return &pb.ListCompanyTemplatesResponse{Templates: items, NextPageToken: token}, nil
}
