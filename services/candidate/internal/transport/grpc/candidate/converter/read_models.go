package converter

import (
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	view "github.com/krackl1n/careeria/services/candidate/internal/domain/candidateview"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/education"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/experience"
)

func OwnProfile(p view.OwnProfile) *pb.MyProfile {
	out := &pb.MyProfile{Profile: ProfileState(p.Profile), Skills: SkillSetState(p.Skills), Preferences: PreferencesState(p.Preferences), ResumePreference: ResumePreferenceState(p.ResumePreference)}
	for _, e := range p.Experiences {
		out.Experiences = append(out.Experiences, ExperienceState(e))
	}
	for _, e := range p.Educations {
		out.Educations = append(out.Educations, EducationState(e))
	}
	return out
}
func Card(c view.Card) *pb.CandidateCard {
	return &pb.CandidateCard{CandidateId: c.CandidateID.String(), Details: profileDetails(c.Details), SearchStatus: enumValue[pb.JobSearchStatus](string(c.SearchStatus), "JOB_SEARCH_STATUS_", pb.JobSearchStatus_value), Skills: skills(c.Skills), Preferences: preferenceDetails(c.Preferences)}
}
func Document(d view.Document) *pb.CandidateDocument {
	out := &pb.CandidateDocument{Card: Card(d.Card)}
	for _, e := range d.Experiences {
		out.Experiences = append(out.Experiences, ExperienceState(experience.State{ID: e.ID, CandidateID: e.CandidateID, Details: e.Details, Revision: e.Revision}))
	}
	for _, e := range d.Educations {
		out.Educations = append(out.Educations, EducationState(education.State{ID: e.ID, CandidateID: e.CandidateID, Details: e.Details, Revision: e.Revision}))
	}
	return out
}
