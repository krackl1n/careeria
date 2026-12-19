package vacancy

import (
	"context"

	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/vacancy/v1"
	"github.com/krackl1n/careeria/services/vacancy/internal/transport/grpc/vacancy/converter"
)

func (h *QueryHandler) ListCompanyVacancies(ctx context.Context, req *pb.ListCompanyVacanciesRequest) (*pb.ListCompanyVacanciesResponse, error) {
	input, err := converter.ToListCompanyInput(req)
	if err != nil {
		return nil, apperr.Wrap("vacancy.ListCompanyVacancies", err)
	}

	result, err := h.service.ListCompany(ctx, input.CompanyID, input.View, input.PageSize, input.Cursor)
	if err != nil {
		return nil, apperr.Wrap("vacancy.ListCompanyVacancies", err)
	}

	return converter.ToListCompanyResponse(result, input)
}

func (h *QueryHandler) ListPublishedVacancies(ctx context.Context, req *pb.ListPublishedVacanciesRequest) (*pb.ListPublishedVacanciesResponse, error) {
	page, err := h.ListCompanyVacancies(ctx, &pb.ListCompanyVacanciesRequest{CompanyId: "00000000-0000-0000-0000-000000000000", View: pb.VacancyView_VACANCY_VIEW_PUBLIC, PageToken: req.GetPageToken(), PageSize: req.GetPageSize()})
	if err != nil {
		return nil, err
	}
	return &pb.ListPublishedVacanciesResponse{Vacancies: page.Vacancies, NextPageToken: page.NextPageToken}, nil
}
