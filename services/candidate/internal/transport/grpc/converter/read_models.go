package converter

import (
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/education"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/experience"
	view "github.com/krackl1n/careeria/services/candidate/internal/domain/readmodel"
)

func OwnProfile(p view.OwnProfile) *pb.MyProfile {
	out := &pb.MyProfile{
		Profile:          ProfileValue(p.Profile),
		Skills:           SkillSetValue(p.Skills),
		Preferences:      PreferencesValue(p.Preferences),
		ResumePreference: ResumePreferenceValue(p.ResumePreference),
	}
	for _, e := range p.Experiences {
		out.Experiences = append(out.Experiences, ExperienceValue(e))
	}

	for _, e := range p.Educations {
		out.Educations = append(out.Educations, EducationValue(e))
	}

	return out
}

func Card(c view.Card) *pb.CandidateCard {
	return &pb.CandidateCard{
		CandidateId:  c.CandidateID.String(),
		Details:      profileDetails(c.Details),
		SearchStatus: enumValue[pb.JobSearchStatus](string(c.SearchStatus), "JOB_SEARCH_STATUS_", pb.JobSearchStatus_value),
		Skills:       skills(c.Skills),
		Preferences:  preferenceDetails(c.Preferences),
	}
}

func Document(d view.Document) *pb.CandidateDocument {
	out := &pb.CandidateDocument{Card: Card(d.Card)}
	for _, e := range d.Experiences {
		out.Experiences = append(out.Experiences, ExperienceValue(experience.Experience{
			ID:          e.ID,
			CandidateID: e.CandidateID,
			Employment:  e.Details,
			Version:     e.Version,
			CreatedAt:   e.CreatedAt,
			UpdatedAt:   e.UpdatedAt,
		}))
	}

	for _, e := range d.Educations {
		out.Educations = append(out.Educations, EducationValue(education.Education{
			ID:          e.ID,
			CandidateID: e.CandidateID,
			Studies:     e.Details,
			Version:     e.Version,
			CreatedAt:   e.CreatedAt,
			UpdatedAt:   e.UpdatedAt,
		}))
	}

	return out
}
