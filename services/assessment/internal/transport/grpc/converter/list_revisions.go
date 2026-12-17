package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/assessment/v1"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/readmodel"
)

type ListRevisionsInput struct {
	TemplateID    uuid.UUID
	Limit         int
	BeforeOrdinal uint32
}

func ToListRevisionsInput(req *pb.ListRevisionsRequest, defaultSize int) (ListRevisionsInput, error) {
	var out ListRevisionsInput
	if req == nil {
		return out, status.Error(codes.InvalidArgument, "request is required")
	}

	var err error
	out.TemplateID, err = requestUUID(req.GetTemplateId(), "template_id")
	if err != nil {
		return out, err
	}

	out.Limit = pageSize(req.GetPageSize(), defaultSize)

	out.BeforeOrdinal, err = decodeOrdinal(req.GetPageToken(), out.TemplateID)
	if err != nil {
		return out, err
	}

	return out, nil
}

func FromListRevisionsOutput(value readmodel.RevisionPage, templateID uuid.UUID) (*pb.ListRevisionsResponse, error) {
	items := make([]*pb.RevisionSummary, len(value.Revisions))
	for i, item := range value.Revisions {
		converted, err := protoRevisionSummary(item)
		if err != nil {
			return nil, err
		}

		items[i] = converted
	}

	token, err := encodeOrdinal(value.NextOrdinal, templateID)
	if err != nil {
		return nil, err
	}

	return &pb.ListRevisionsResponse{Revisions: items, NextPageToken: token}, nil
}
