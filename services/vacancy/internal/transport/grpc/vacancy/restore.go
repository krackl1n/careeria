package vacancy

import (
	"context"

	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/vacancy/v1"
	"github.com/krackl1n/careeria/services/vacancy/internal/transport/grpc/vacancy/converter"
)

func (h *Handler) RestoreVacancy(ctx context.Context, req *pb.RestoreVacancyRequest) (*pb.RestoreVacancyResponse, error) {
	id, err := converter.ParseVacancyID(req.VacancyId)
	if err != nil {
		return nil, apperr.Wrap("vacancy.RestoreVacancy", err)
	}

	result, err := h.service.Reactivate(ctx, id, req.ExpectedVersion)
	if err != nil {
		return nil, apperr.Wrap("vacancy.RestoreVacancy", err)
	}

	return converter.ToRestoreResponse(result), nil
}
