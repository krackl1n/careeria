package vacancy

import (
	"context"

	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/vacancy/v1"
	"github.com/krackl1n/careeria/services/vacancy/internal/transport/grpc/vacancy/converter"
)

func (h *Handler) UpdateVacancyDetails(ctx context.Context, req *pb.UpdateVacancyDetailsRequest) (*pb.UpdateVacancyDetailsResponse, error) {
	id, fields, values, err := converter.ToUpdateDetailsInput(req)
	if err != nil {
		return nil, apperr.Wrap("vacancy.UpdateVacancyDetails", err)
	}

	result, err := h.service.UpdateDetails(ctx, id, req.ExpectedVersion, fields, values)
	if err != nil {
		return nil, apperr.Wrap("vacancy.UpdateVacancyDetails", err)
	}

	return converter.ToUpdateDetailsResponse(result), nil
}
