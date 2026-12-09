package converter

import (
	"context"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/vacancy/v1"
	"github.com/krackl1n/careeria/ctxmeta"
	domain "github.com/krackl1n/careeria/services/vacancy/internal/domain/vacancy"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type VacancyCreateDraftInput struct {
	RequestID uuid.UUID
	CompanyID uuid.UUID
	AuthorID  uuid.UUID
	Details   domain.JobDescription
}

func ToCreateDraftInput(ctx context.Context, req *pb.CreateDraftVacancyRequest) (VacancyCreateDraftInput, error) {
	principal, _ := ctxmeta.PrincipalFromContext(ctx)
	author, _ := uuid.Parse(principal.SubjectID)

	requestID, err := uuid.Parse(req.GetCreateRequestId())
	if err != nil {
		return VacancyCreateDraftInput{}, apperr.New(apperr.TypeInvalidArgument, "vacancy_rpc_invalid_input", "invalid request id", nil)
	}

	companyID, err := uuid.Parse(req.GetCompanyId())
	if err != nil {
		return VacancyCreateDraftInput{}, apperr.New(apperr.TypeInvalidArgument, "vacancy_rpc_invalid_input", "invalid company id", nil)
	}

	content, err := details(req.GetDetails())
	if err != nil {
		return VacancyCreateDraftInput{}, apperr.Wrap("converter.ToCreateDraftInput", err)
	}

	return VacancyCreateDraftInput{
		RequestID: requestID,
		CompanyID: companyID,
		AuthorID:  author,
		Details:   content,
	}, nil
}

func ToCreateDraftResponse(entity *domain.Vacancy) *pb.CreateDraftVacancyResponse {
	state := (*entity)
	return &pb.CreateDraftVacancyResponse{
		VacancyId: state.ID.String(),
		Status:    statusValue(state.Status),
		Version:   state.Version,
		CreatedAt: timestamppb.New(state.CreatedAt),
	}
}
