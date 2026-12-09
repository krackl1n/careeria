package vacancy

import (
	"context"

	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/vacancy/v1"
	"github.com/krackl1n/careeria/services/vacancy/internal/transport/grpc/vacancy/converter"
)

func (h *Handler) CloseVacancy(ctx context.Context, req *pb.CloseVacancyRequest) (*pb.CloseVacancyResponse, error) {
	id, err := converter.ParseVacancyID(req.VacancyId)
	if err != nil {
		return nil, apperr.Wrap("vacancy.CloseVacancy", err)
	}

	result, err := h.service.Close(ctx, id, req.ExpectedVersion)
	if err != nil {
		return nil, apperr.Wrap("vacancy.CloseVacancy", err)
	}

	return converter.ToCloseResponse(result), nil
}
