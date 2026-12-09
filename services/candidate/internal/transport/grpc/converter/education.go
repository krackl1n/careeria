package converter

import (
	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/education"
)

func educationInput(d *pb.EducationDetailsInput) (education.Studies, error) {
	if d == nil {
		return education.Studies{}, apperr.New(apperr.TypeInvalidArgument, "candidate_rpc_invalid_input", "invalid request data", nil)
	}

	start, err := calendar(d.StartedOn)
	if err != nil {
		return education.Studies{}, apperr.Wrap("converter.educationInput", err)
	}

	end, err := calendar(d.EndedOn)
	if err != nil {
		return education.Studies{}, apperr.Wrap("converter.educationInput", err)
	}

	return education.Studies{
		Institution:  d.Institution,
		Program:      d.Program,
		Degree:       d.Degree,
		FieldOfStudy: d.FieldOfStudy,
		StartedOn:    start,
		EndedOn:      end,
	}, nil
}

func educationDetails(d education.Studies) *pb.EducationDetails {
	return &pb.EducationDetails{
		Institution:  d.Institution,
		Program:      d.Program,
		Degree:       d.Degree,
		FieldOfStudy: d.FieldOfStudy,
		StartedOn:    date(d.StartedOn),
		EndedOn:      date(d.EndedOn),
	}
}

func EducationValue(s education.Education) *pb.Education {
	return &pb.Education{
		EducationId: s.ID.String(),
		CandidateId: s.CandidateID.String(),
		Details:     educationDetails(s.Studies),
		Version:     s.Version,
		CreatedAt:   stamp(s.CreatedAt),
		UpdatedAt:   stamp(s.UpdatedAt),
	}
}

func Education(e *education.Education) *pb.Education {
	if e == nil {
		return nil
	}

	return EducationValue((*e))
}
