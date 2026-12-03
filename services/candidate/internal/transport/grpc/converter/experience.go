package converter

import (
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/experience"
)

func experienceInput(d *pb.ExperienceDetails) (experience.Employment, error) {
	if d == nil {
		return experience.Employment{}, domain.ErrInvalid
	}

	company, err := optionalUUID(d.CompanyId)
	if err != nil {
		return experience.Employment{}, err
	}

	start, err := calendar(d.StartedOn)
	if err != nil {
		return experience.Employment{}, err
	}

	if start == nil {
		return experience.Employment{}, domain.ErrInvalid
	}

	end, err := calendar(d.EndedOn)
	if err != nil {
		return experience.Employment{}, err
	}

	return experience.Employment{
		CompanyName: d.CompanyName,
		CompanyID:   company,
		Title:       d.Title,
		Description: d.Description,
		StartedOn:   *start,
		EndedOn:     end,
	}, nil
}

func experienceDetails(d experience.Employment) *pb.ExperienceDetails {
	return &pb.ExperienceDetails{
		CompanyName: d.CompanyName,
		CompanyId:   idString(d.CompanyID),
		Title:       d.Title,
		Description: d.Description,
		StartedOn:   date(&d.StartedOn),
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
