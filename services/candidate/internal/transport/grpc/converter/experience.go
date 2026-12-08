package converter

import (
	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/experience"
)

func experienceInput(d *pb.ExperienceDetailsInput) (experience.Employment, error) {
	if d == nil {
		return experience.Employment{}, apperr.New(apperr.TypeInvalidArgument, "candidate_rpc_invalid_input", "invalid request data", nil)
	}

	company, err := companyID(d.CompanyId)
	if err != nil {
		return experience.Employment{}, apperr.Wrap("converter.experienceInput", err)
	}

	start, err := calendar(d.StartedOn)
	if err != nil {
		return experience.Employment{}, apperr.Wrap("converter.experienceInput", err)
	}

	if start.IsZero() {
		return experience.Employment{}, apperr.New(apperr.TypeInvalidArgument, "candidate_rpc_invalid_input", "invalid request data", nil)
	}

	end, err := calendar(d.EndedOn)
	if err != nil {
		return experience.Employment{}, apperr.Wrap("converter.experienceInput", err)
	}

	return experience.Employment{
		CompanyName: d.CompanyName,
		CompanyID:   company,
		Title:       d.Title,
		Description: d.Description,
		StartedOn:   start,
		EndedOn:     end,
	}, nil
}

func experienceDetails(d experience.Employment) *pb.ExperienceDetails {
	return &pb.ExperienceDetails{
		CompanyName: d.CompanyName,
		CompanyId:   companyIDString(d.CompanyID),
		Title:       d.Title,
		Description: d.Description,
		StartedOn:   date(d.StartedOn),
		EndedOn:     date(d.EndedOn),
	}
}

func ExperienceValue(s experience.Experience) *pb.WorkExperience {
	return &pb.WorkExperience{
		ExperienceId: s.ID.String(),
		CandidateId:  s.CandidateID.String(),
		Details:      experienceDetails(s.Employment),
		Version:      s.Version,
		CreatedAt:    stamp(s.CreatedAt),
		UpdatedAt:    stamp(s.UpdatedAt),
	}
}

func Experience(e *experience.Experience) *pb.WorkExperience {
	if e == nil {
		return nil
	}

	return ExperienceValue((*e))
}
