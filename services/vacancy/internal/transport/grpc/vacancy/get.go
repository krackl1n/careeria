package vacancy

import (
	"context"

	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/vacancy/v1"
	"github.com/krackl1n/careeria/ctxmeta"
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

func (h *QueryHandler) GetVacancyContact(ctx context.Context, req *pb.GetVacancyContactRequest) (*pb.GetVacancyContactResponse, error) {
	principal, ok := ctxmeta.PrincipalFromContext(ctx)
	if !ok || principal.SubjectID == "" {
		return nil, apperr.New(apperr.TypeUnauthorized, "vacancy_rpc_actor_required", "authenticated principal is required", nil)
	}
	id, mode, err := converter.ToGetVacancyInput(&pb.GetVacancyByIDRequest{VacancyId: req.GetVacancyId(), View: pb.VacancyView_VACANCY_VIEW_PUBLIC})
	if err != nil {
		return nil, apperr.Wrap("vacancy.GetVacancyContact", err)
	}
	published, err := h.service.Get(ctx, id, mode)
	if err != nil {
		return nil, apperr.Wrap("vacancy.GetVacancyContact", err)
	}
	return &pb.GetVacancyContactResponse{PeerIdentityId: published.AuthorID.String()}, nil
}
