package converter

import (
	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/skillset"
)

func skillsInput(items []*pb.CandidateSkillInput) ([]skillset.Skill, error) {
	result := make([]skillset.Skill, 0, len(items))
	for _, p := range items {
		if p == nil {
			return nil, apperr.New(apperr.TypeInvalidArgument, "candidate_rpc_invalid_input", "invalid request data", nil)
		}

		level, err := enumName(int32(p.SelfAssessedLevel), pb.SkillLevel_name, "SKILL_LEVEL_", true)
		if err != nil {
			return nil, apperr.Wrap("converter.skillsInput", err)
		}

		result = append(result, skillset.Skill{
			Key:               p.SkillKey,
			DisplayName:       p.DisplayName,
			SelfAssessedLevel: skillset.Level(level),
		})
	}

	return result, nil
}

func skills(items []skillset.Skill) []*pb.CandidateSkill {
	out := make([]*pb.CandidateSkill, 0, len(items))
	for _, s := range items {
		out = append(out, &pb.CandidateSkill{
			SkillKey:          s.Key,
			DisplayName:       s.DisplayName,
			SelfAssessedLevel: enumValue[pb.SkillLevel](string(s.SelfAssessedLevel), "SKILL_LEVEL_", pb.SkillLevel_value),
		})
	}

	return out
}

func SkillSetValue(s skillset.SkillSet) *pb.CandidateSkillSet {
	return &pb.CandidateSkillSet{
		CandidateId: s.CandidateID.String(),
		Skills:      skills(s.Skills),
		Version:     s.Version,
		UpdatedAt:   stamp(s.UpdatedAt),
	}
}

func SkillSet(s *skillset.SkillSet) *pb.CandidateSkillSet {
	if s == nil {
		return nil
	}

	return SkillSetValue((*s))
}
