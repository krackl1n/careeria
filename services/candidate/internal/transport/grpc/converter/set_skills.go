package converter

import (
	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	skillset "github.com/krackl1n/careeria/services/candidate/internal/domain/skillset"
	profilecase "github.com/krackl1n/careeria/services/candidate/internal/usecase/candidateprofile"
)

type ProfileSetSkills struct {
	ProfileTarget
	ExpectedVersion int64
	Skills          []skillset.Skill
}

func ToSetSkillsInput(actor uuid.UUID, req *pb.SetSkillsRequest) (ProfileSetSkills, error) {
	var out ProfileSetSkills
	if req == nil {
		return out, apperr.New(apperr.TypeInvalidArgument, "candidate_rpc_invalid_input", "invalid request data", nil)
	}

	var err error
	out.ProfileTarget, err = target(actor, req.CandidateId, req.ExpectedProfileVersion)
	if err != nil {
		return out, apperr.Wrap("converter.ToSetSkillsInput", err)
	}

	out.ExpectedVersion = req.ExpectedVersion
	out.Skills, err = skillsInput(req.Skills)
	if err != nil {
		return out, apperr.Wrap("converter.ToSetSkillsInput", err)
	}

	return out, nil
}

func ToSetSkillsResponse(result profilecase.SkillsResult) *pb.SetSkillsResponse {
	return &pb.SetSkillsResponse{
		Skills:         SkillSet(result.Skills),
		ProfileVersion: result.ProfileVersion,
	}
}
