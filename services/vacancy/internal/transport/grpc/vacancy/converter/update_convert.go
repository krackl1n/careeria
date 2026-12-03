package converter

import (
	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/vacancy/v1"
	"github.com/krackl1n/careeria/services/vacancy/internal/dto"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func ToUpdateDetailsInput(req *pb.UpdateVacancyDetailsRequest) (uuid.UUID, dto.DetailsPatch, error) {
	id, err := uuid.Parse(req.VacancyId)
	if err != nil {
		return uuid.Nil, dto.DetailsPatch{}, status.Error(codes.InvalidArgument, "invalid vacancy id")
	}

	var patch dto.DetailsPatch
	for _, path := range req.UpdateMask.Paths {
		switch path {
		case "title":
			patch.Title.Set, patch.Title.Value = true, req.GetTitle()
		case "description":
			patch.Description.Set, patch.Description.Value = true, req.GetDescription()
		case "work_format":
			patch.WorkFormat.Set = true
			patch.WorkFormat.Value, err = workFormat(req.GetWorkFormat())
		case "location":
			patch.Location.Set, patch.Location.Value = true, req.Location
		case "required_experience":
			patch.RequiredExperience.Set, patch.RequiredExperience.Value = true, req.RequiredExperience
		case "employment_type":
			patch.EmploymentType.Set, patch.EmploymentType.Value = true, req.EmploymentType
		case "compensation":
			patch.Compensation.Set = true
			patch.Compensation.Value, err = compensation(req.Compensation)
		case "skills":
			patch.Skills.Set = true
			patch.Skills.Value, err = skills(req.Skills)
		}

		if err != nil {
			return uuid.Nil, dto.DetailsPatch{}, err
		}
	}

	return id, patch, nil
}
