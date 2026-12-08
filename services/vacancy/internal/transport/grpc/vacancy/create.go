package vacancy

import (
	"context"

	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/vacancy/v1"
	"github.com/krackl1n/careeria/services/vacancy/internal/transport/grpc/vacancy/converter"
)

func (h *Handler) CreateDraftVacancy(ctx context.Context, req *pb.CreateDraftVacancyRequest) (*pb.CreateDraftVacancyResponse, error) {
	input, err := converter.ToCreateDraftInput(ctx, req)
	if err != nil {
		return nil, apperr.Wrap("vacancy.CreateDraftVacancy", err)
	}

	entity, err := h.service.CreateDraft(ctx, input.RequestID, input.CompanyID, input.AuthorID, input.Details)
	if err != nil {
		return nil, apperr.Wrap("vacancy.CreateDraftVacancy", err)
	}

	return converter.ToCreateDraftResponse(entity), nil
}
