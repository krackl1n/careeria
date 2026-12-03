package converter

import (
	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/command"
)

func ToSetSkillsInput(actor uuid.UUID, req *pb.SetSkillsRequest) (command.SetSkills, error) {
	var out command.SetSkills
	if req == nil {
		return out, domain.ErrInvalid
	}
	var err error
	out.Target, err = target(actor, req.CandidateId, req.ExpectedProfileVersion)
	if err != nil {
		return out, err
	}
	out.ExpectedVersion = req.ExpectedVersion
	out.Skills, err = skillsInput(req.Skills)
	if err != nil {
		return out, err
	}
	return out, nil
}
func ToSetSkillsResponse(result command.SkillsResult) *pb.SetSkillsResponse {
	return &pb.SetSkillsResponse{Skills: SkillSet(result.Skills), ProfileVersion: result.ProfileVersion}
}
