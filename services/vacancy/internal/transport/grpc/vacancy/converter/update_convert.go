package converter

import (
	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/vacancy/v1"
	domain "github.com/krackl1n/careeria/services/vacancy/internal/domain/vacancy"
)

func ToUpdateDetailsInput(req *pb.UpdateVacancyDetailsRequest) (uuid.UUID, []domain.DescriptionField, domain.JobDescription, error) {
	id, err := uuid.Parse(req.VacancyId)
	if err != nil {
		return uuid.Nil, nil, domain.JobDescription{}, apperr.New(apperr.TypeInvalidArgument, "vacancy_rpc_invalid_input", "invalid vacancy id", nil)
	}

	var values domain.JobDescription
	fields := make([]domain.DescriptionField, len(req.UpdateMask.Paths))
	for i, path := range req.UpdateMask.Paths {
		fields[i] = domain.DescriptionField(path)
		switch path {
		case "title":
			values.Title = req.GetTitle()
		case "description":
			values.Description = req.GetDescription()
		case "work_format":

			values.WorkFormat, err = workFormat(req.GetWorkFormat())
		case "location":
			values.Location = req.Location
		case "required_experience":
			values.RequiredExperience = req.RequiredExperience
		case "seniority":
			values.Seniority = req.Seniority
		case "specialization":
			values.Specialization = req.Specialization
		case "employment_type":
			values.EmploymentType = req.EmploymentType
		case "compensation":

			values.Compensation, err = compensation(req.Compensation)
		case "skills":

			values.Skills, err = skills(req.Skills)
		}

		if err != nil {
			return uuid.Nil, nil, domain.JobDescription{}, apperr.Wrap("converter.ToUpdateDetailsInput", err)
		}
	}

	return id, fields, values, nil
}
