package converter

import (
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/experience"
)

func experienceInput(d *pb.ExperienceDetails) (experience.Details, error) {
	if d == nil {
		return experience.Details{}, domain.ErrInvalid
	}
	company, err := optionalUUID(d.CompanyId)
	if err != nil {
		return experience.Details{}, err
	}
	start, err := calendar(d.StartedOn)
	if err != nil {
		return experience.Details{}, err
	}
	if start == nil {
		return experience.Details{}, domain.ErrInvalid
	}
	end, err := calendar(d.EndedOn)
	if err != nil {
		return experience.Details{}, err
	}
	return experience.Details{CompanyName: d.CompanyName, CompanyID: company, Title: d.Title, Description: d.Description, StartedOn: *start, EndedOn: end}, nil
}
func experienceDetails(d experience.Details) *pb.ExperienceDetails {
	return &pb.ExperienceDetails{CompanyName: d.CompanyName, CompanyId: idString(d.CompanyID), Title: d.Title, Description: d.Description, StartedOn: date(&d.StartedOn), EndedOn: date(d.EndedOn)}
}
func ExperienceState(s experience.State) *pb.WorkExperience {
	return &pb.WorkExperience{ExperienceId: s.ID.String(), CandidateId: s.CandidateID.String(), Details: experienceDetails(s.Details), Version: s.Version, CreatedAt: stamp(s.CreatedAt), UpdatedAt: stamp(s.UpdatedAt)}
}
func Experience(e *experience.Experience) *pb.WorkExperience {
	if e == nil {
		return nil
	}
	return ExperienceState(e.Snapshot())
}
