package application

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	a "github.com/krackl1n/careeria/services/hiring/internal/domain/application"
	"github.com/krackl1n/careeria/services/hiring/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/hiring/internal/transport/grpc/principal"
)

func (h *Handler) ApplyVacancy(ctx context.Context, req *pb.ApplyVacancyRequest) (*pb.ApplyVacancyResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("application.ApplyVacancy principal: %w", err)
	}
	input, err := converter.ToApplyVacancyInput(req)
	if err != nil {
		return nil, fmt.Errorf("application.ApplyVacancy request: %w", err)
	}
	result, err := h.service.ApplyVacancy(ctx, input.VacancyID, input.CandidateID, actor, a.Submission{
		ResumeID:        req.ResumeId,
		ResumeVersionID: req.ResumeVersionId,
		CoverLetter:     req.CoverLetter,
	})
	if err != nil {
		return nil, fmt.Errorf("application.ApplyVacancy: %w", err)
	}
	return converter.ToApplyVacancyResponse(result)
}
