package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/assessment/v1"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/template"
)

func protoTemplate(value *template.Template) (*pb.AssessmentTemplate, error) {
	if value == nil || value.ID == uuid.Nil || value.CompanyID == uuid.Nil {
		return nil, status.Error(codes.Internal, "missing template")
	}

	created, err := responseTime(value.CreatedAt)
	if err != nil {
		return nil, err
	}

	updated, err := responseTime(value.UpdatedAt)
	if err != nil {
		return nil, err
	}

	return &pb.AssessmentTemplate{
		Id:        value.ID.String(),
		CompanyId: value.CompanyID.String(),
		Title:     value.Title,
		Version:   value.Version,
		CreatedAt: created,
		UpdatedAt: updated,
	}, nil
}
