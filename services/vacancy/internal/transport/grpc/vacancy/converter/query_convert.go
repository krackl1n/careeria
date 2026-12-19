package converter

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/vacancy/v1"
	"github.com/krackl1n/careeria/services/vacancy/internal/domain/readmodel"
	domain "github.com/krackl1n/careeria/services/vacancy/internal/domain/vacancy"
	querycase "github.com/krackl1n/careeria/services/vacancy/internal/usecase/vacancyquery"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type QueryListInput struct {
	CompanyID uuid.UUID
	View      querycase.View
	PageSize  int
	Cursor    *readmodel.Cursor
}

func view(value pb.VacancyView) (querycase.View, error) {
	switch value {
	case pb.VacancyView_VACANCY_VIEW_UNSPECIFIED, pb.VacancyView_VACANCY_VIEW_PUBLIC:
		return querycase.ViewPublic, nil
	case pb.VacancyView_VACANCY_VIEW_COMPANY:
		return querycase.ViewCompany, nil
	default:
		return 0, apperr.New(apperr.TypeInvalidArgument, "vacancy_rpc_invalid_input", "invalid view", nil)
	}
}

func timestamp(t time.Time) *timestamppb.Timestamp {
	if t.IsZero() {
		return nil
	}

	return timestamppb.New(t)
}

func money(value *domain.Amount) *string {
	if value == nil {
		return nil
	}

	result := fmt.Sprintf("%d.%02d", int64(*value)/100, int64(*value)%100)
	return &result
}

func toProtoDetails(d domain.JobDescription) *pb.VacancyDetails {
	result := &pb.VacancyDetails{
		Seniority: d.Seniority, Specialization: d.Specialization,
		Title:              d.Title,
		Description:        d.Description,
		Location:           d.Location,
		RequiredExperience: d.RequiredExperience,
		EmploymentType:     d.EmploymentType,
	}
	result.WorkFormat = pb.WorkFormat(pb.WorkFormat_value["WORK_FORMAT_"+string(d.WorkFormat)])

	for _, skill := range d.Skills {
		result.Skills = append(result.Skills, &pb.VacancySkill{
			SkillKey:    skill.Key,
			DisplayName: skill.DisplayName,
		})
	}

	if c := d.Compensation; c != nil {
		comp := &pb.Compensation{
			Minimum: money(c.Minimum),
			Maximum: money(c.Maximum),
			Bonus:   c.Bonus,
		}
		if c.Currency != "" {
			comp.Currency = &c.Currency
		}

		if c.Period != "" {
			comp.Period = &c.Period
		}

		comp.TaxBasis = pb.TaxBasis(pb.TaxBasis_value["TAX_BASIS_"+string(c.TaxBasis)])

		result.Compensation = comp
	}

	return result
}

func vacancy(entity *domain.Vacancy, mode querycase.View) *pb.Vacancy {
	if entity == nil {
		return nil
	}

	s := entity
	if mode == querycase.ViewPublic {
		return &pb.Vacancy{Representation: &pb.Vacancy_PublicVacancy{PublicVacancy: &pb.VacancyCard{
			VacancyId:   s.ID.String(),
			CompanyId:   s.CompanyID.String(),
			CompanyName: s.CompanyName,
			Details:     toProtoDetails(s.JobDescription),
			PublishedAt: timestamp(s.PublishedAt),
		}}}
	}

	var state pb.VacancyStatus
	switch s.Status {
	case domain.StatusDraft:
		state = pb.VacancyStatus_VACANCY_STATUS_DRAFT
	case domain.StatusPublished:
		state = pb.VacancyStatus_VACANCY_STATUS_PUBLISHED
	case domain.StatusArchived:
		state = pb.VacancyStatus_VACANCY_STATUS_ARCHIVED
	case domain.StatusClosed:
		state = pb.VacancyStatus_VACANCY_STATUS_CLOSED
	}

	return &pb.Vacancy{Representation: &pb.Vacancy_CompanyVacancy{CompanyVacancy: &pb.CompanyVacancy{
		Card: &pb.VacancyCard{
			VacancyId:   s.ID.String(),
			CompanyId:   s.CompanyID.String(),
			CompanyName: s.CompanyName,
			Details:     toProtoDetails(s.JobDescription),
			PublishedAt: timestamp(s.PublishedAt),
		},
		AuthorId:         s.AuthorID.String(),
		Status:           state,
		Version:          s.Version,
		CreatedAt:        timestamp(s.CreatedAt),
		UpdatedAt:        timestamp(s.UpdatedAt),
		FirstPublishedAt: timestamp(s.FirstPublishedAt),
		ClosedAt:         timestamp(s.ClosedAt),
	}}}
}

func ToGetVacancyInput(req *pb.GetVacancyByIDRequest) (uuid.UUID, querycase.View, error) {
	id, err := ParseVacancyID(req.GetVacancyId())
	if err != nil {
		return uuid.Nil, 0, apperr.Wrap("converter.ToGetVacancyInput", err)
	}

	mode, err := view(req.GetView())
	if err != nil {
		return uuid.Nil, 0, apperr.Wrap("converter.ToGetVacancyInput", err)
	}

	return id, mode, nil
}

func ToListCompanyInput(req *pb.ListCompanyVacanciesRequest) (QueryListInput, error) {
	id, err := uuid.Parse(req.GetCompanyId())
	if err != nil {
		return QueryListInput{}, apperr.New(apperr.TypeInvalidArgument, "vacancy_rpc_invalid_input", "invalid company id", nil)
	}

	mode, err := view(req.GetView())
	if err != nil {
		return QueryListInput{}, apperr.Wrap("converter.ToListCompanyInput", err)
	}

	pageSize := int(req.GetPageSize())
	if pageSize == 0 {
		pageSize = 20
	}

	cursor, err := decodePageToken(req.GetPageToken(), id, mode)
	if err != nil {
		return QueryListInput{}, apperr.Wrap("converter.ToListCompanyInput", err)
	}

	return QueryListInput{
		CompanyID: id,
		View:      mode,
		PageSize:  pageSize,
		Cursor:    cursor,
	}, nil
}

func ToListCompanyResponse(result readmodel.Page, input QueryListInput) (*pb.ListCompanyVacanciesResponse, error) {
	nextPageToken, err := encodePageToken(result.Next, input.CompanyID, input.View)
	if err != nil {
		return nil, apperr.Wrap("converter.ToListCompanyResponse", err)
	}

	response := &pb.ListCompanyVacanciesResponse{NextPageToken: nextPageToken}
	for _, item := range result.Vacancies {
		response.Vacancies = append(response.Vacancies, vacancy(item, input.View))
	}

	return response, nil
}

func ToGetVacancyResponse(entity *domain.Vacancy, mode querycase.View) *pb.GetVacancyByIDResponse {
	return &pb.GetVacancyByIDResponse{Vacancy: vacancy(entity, mode)}
}
