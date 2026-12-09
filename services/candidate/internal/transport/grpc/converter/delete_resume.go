package converter

import (
	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	resumecase "github.com/krackl1n/careeria/services/candidate/internal/usecase/resume"
)

type ResumeDeleteResume struct {
	ResumeTarget
	ResumeID                  uuid.UUID
	ExpectedVersion           int64
	ExpectedPreferenceVersion int64
}

func ToDeleteResumeInput(actor uuid.UUID, req *pb.DeleteResumeRequest) (ResumeDeleteResume, error) {
	var out ResumeDeleteResume
	if req == nil {
		return out, apperr.New(apperr.TypeInvalidArgument, "candidate_rpc_invalid_input", "invalid request data", nil)
	}

	var err error
	out.ResumeTarget, err = resumeTarget(actor, req.CandidateId, req.ExpectedProfileVersion)
	if err != nil {
		return out, apperr.Wrap("converter.ToDeleteResumeInput", err)
	}

	out.ResumeID, err = UUID(req.ResumeId)
	if err != nil {
		return out, apperr.Wrap("converter.ToDeleteResumeInput", err)
	}

	out.ExpectedVersion = req.ExpectedVersion
	out.ExpectedPreferenceVersion = req.ExpectedPreferenceVersion
	return out, nil
}

func ToDeleteResumeResponse(result resumecase.DeleteResult) *pb.DeleteResumeResponse {
	return &pb.DeleteResumeResponse{
		Resume:         Resume(result.Resume),
		Preference:     ResumePreference(result.Preference),
		ProfileVersion: result.ProfileVersion,
	}
}
