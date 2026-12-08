package vacancy

import (
	"context"

	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/vacancy/v1"
	"github.com/krackl1n/careeria/services/vacancy/internal/transport/grpc/vacancy/converter"
)

func (h *QueryHandler) GetVacancyByID(ctx context.Context, req *pb.GetVacancyByIDRequest) (*pb.GetVacancyByIDResponse, error) {
	id, mode, err := converter.ToGetVacancyInput(req)
	if err != nil {
		return nil, apperr.Wrap("vacancy.GetVacancyByID", err)
	}

	result, err := h.service.Get(ctx, id, mode)
	if err != nil {
		return nil, apperr.Wrap("vacancy.GetVacancyByID", err)
	}

	return converter.ToGetVacancyResponse(result, mode), nil
}
