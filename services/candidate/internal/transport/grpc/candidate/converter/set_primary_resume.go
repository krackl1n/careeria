package converter

import (
	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/command"
)

func ToSetPrimaryResumeInput(actor uuid.UUID, req *pb.SetPrimaryResumeRequest) (command.SetPrimaryResume, error) {
	var out command.SetPrimaryResume
	if req == nil {
		return out, domain.ErrInvalid
	}
	var err error
	out.Target, err = target(actor, req.CandidateId, req.ExpectedProfileVersion)
	if err != nil {
		return out, err
	}
	out.ResumeID, err = optionalUUID(req.ResumeId)
	if err != nil {
		return out, err
	}
	out.ExpectedVersion = req.ExpectedVersion
	out.ExpectedResumeVersion = req.GetExpectedResumeVersion()
	out.ExpectedDocumentVersion = req.GetExpectedDocumentVersion()
	return out, nil
}
func ToSetPrimaryResumeResponse(result command.PrimaryResult) *pb.SetPrimaryResumeResponse {
	return &pb.SetPrimaryResumeResponse{Preference: ResumePreference(result.Preference), ProfileVersion: result.ProfileVersion}
}
