package converter

import (
	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	dto "github.com/krackl1n/careeria/services/candidate/internal/dto"
)

func ToDeleteResumeInput(actor uuid.UUID, req *pb.DeleteResumeRequest) (dto.DeleteResume, error) {
	var out dto.DeleteResume
	if req == nil {
		return out, domain.ErrInvalid
	}

	var err error
	out.Target, err = target(actor, req.CandidateId, req.ExpectedProfileVersion)
	if err != nil {
		return out, err
	}

	out.ResumeID, err = UUID(req.ResumeId)
	if err != nil {
		return out, err
	}

	out.ExpectedVersion = req.ExpectedVersion
	out.ExpectedPreferenceVersion = req.ExpectedPreferenceVersion
	return out, nil
}

func ToDeleteResumeResponse(result dto.DeleteResult) *pb.DeleteResumeResponse {
	return &pb.DeleteResumeResponse{
		Resume:         Resume(result.Resume),
		Preference:     ResumePreference(result.Preference),
		ProfileVersion: result.ProfileVersion,
	}
}
