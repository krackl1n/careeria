package converter

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/vacancy/v1"
	domain "github.com/krackl1n/careeria/services/vacancy/internal/domain/vacancy"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func amount(value *string) (*domain.Amount, error) {
	if value == nil {
		return nil, nil
	}

	parts := strings.Split(*value, ".")
	if len(parts) > 2 || parts[0] == "" || len(parts[0]) > 16 {
		return nil, status.Error(codes.InvalidArgument, "invalid compensation")
	}

	fraction := "00"
	if len(parts) == 2 {
		if len(parts[1]) < 1 || len(parts[1]) > 2 {
			return nil, status.Error(codes.InvalidArgument, "invalid compensation")
		}

		fraction = (parts[1] + "0")[:2]
	}

	cents, err := strconv.ParseInt(parts[0]+fraction, 10, 64)
	if err != nil || cents < 0 {
		return nil, status.Error(codes.InvalidArgument, "invalid compensation")
	}

	result := domain.Amount(cents)
	return &result, nil
}

func compensation(c *pb.CompensationInput) (*domain.Compensation, error) {
	if c == nil {
		return nil, nil
	}

	min, err := amount(c.Minimum)
	if err != nil {
		return nil, apperr.Wrap("converter.compensation", err)
	}

	max, err := amount(c.Maximum)
	if err != nil {
		return nil, apperr.Wrap("converter.compensation", err)
	}

	result := &domain.Compensation{
		Minimum:  min,
		Maximum:  max,
		Currency: c.GetCurrency(),
		Period:   c.GetPeriod(),
		Bonus:    c.Bonus,
	}
	if c.GetTaxBasis() != pb.TaxBasis_TAX_BASIS_UNSPECIFIED {
		result.TaxBasis = domain.TaxBasis(strings.TrimPrefix(c.GetTaxBasis().String(), "TAX_BASIS_"))
		if err := result.TaxBasis.Validate(); err != nil {
			return nil, status.Error(codes.InvalidArgument, err.Error())
		}
	}

	return result, nil
}

func workFormat(value pb.WorkFormat) (domain.WorkFormat, error) {
	result := domain.WorkFormat(strings.TrimPrefix(value.String(), "WORK_FORMAT_"))
	if err := result.Validate(); err != nil {
		return "", status.Error(codes.InvalidArgument, err.Error())
	}
	return result, nil
}

func skills(input []*pb.VacancySkillInput) ([]domain.SkillRequirement, error) {
	result := make([]domain.SkillRequirement, 0, len(input))
	for _, item := range input {
		if item == nil {
			return nil, status.Error(codes.InvalidArgument, "invalid skill")
		}

		result = append(result, domain.SkillRequirement{
			Key:         item.SkillKey,
			DisplayName: item.DisplayName,
		})
	}

	return result, nil
}

func details(input *pb.VacancyDetailsInput) (domain.JobDescription, error) {
	if input == nil {
		return domain.JobDescription{}, status.Error(codes.InvalidArgument, "details are required")
	}

	work, err := workFormat(input.WorkFormat)
	if err != nil {
		return domain.JobDescription{}, apperr.Wrap("converter.details", err)
	}

	comp, err := compensation(input.Compensation)
	if err != nil {
		return domain.JobDescription{}, apperr.Wrap("converter.details", err)
	}

	skillSet, err := skills(input.Skills)
	if err != nil {
		return domain.JobDescription{}, apperr.Wrap("converter.details", err)
	}

	return domain.JobDescription{
		Title:              input.Title,
		Description:        input.Description,
		WorkFormat:         work,
		Location:           input.Location,
		RequiredExperience: input.RequiredExperience,
		EmploymentType:     input.EmploymentType,
		Compensation:       comp,
		Skills:             skillSet,
	}, nil
}

func statusValue(value domain.Status) pb.VacancyStatus {
	result, ok := pb.VacancyStatus_value["VACANCY_STATUS_"+string(value)]
	if !ok {
		panic(fmt.Sprintf("unknown vacancy status %q", value))
	}
	return pb.VacancyStatus(result)
}
