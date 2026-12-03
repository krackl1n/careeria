package converter

import (
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/education"
)

func educationInput(d *pb.EducationDetails) (education.Details, error) {
	if d == nil {
		return education.Details{}, domain.ErrInvalid
	}
	start, err := calendar(d.StartedOn)
	if err != nil {
		return education.Details{}, err
	}
	end, err := calendar(d.EndedOn)
	if err != nil {
		return education.Details{}, err
	}
	return education.Details{Institution: d.Institution, Program: d.Program, Degree: d.Degree, FieldOfStudy: d.FieldOfStudy, StartedOn: start, EndedOn: end}, nil
}
func educationDetails(d education.Details) *pb.EducationDetails {
	return &pb.EducationDetails{Institution: d.Institution, Program: d.Program, Degree: d.Degree, FieldOfStudy: d.FieldOfStudy, StartedOn: date(d.StartedOn), EndedOn: date(d.EndedOn)}
}
func EducationState(s education.State) *pb.Education {
	return &pb.Education{EducationId: s.ID.String(), CandidateId: s.CandidateID.String(), Details: educationDetails(s.Details), Version: s.Version, CreatedAt: stamp(s.CreatedAt), UpdatedAt: stamp(s.UpdatedAt)}
}
func Education(e *education.Education) *pb.Education {
	if e == nil {
		return nil
	}
	return EducationState(e.Snapshot())
}
