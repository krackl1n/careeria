package converter

import (
	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	resumecase "github.com/krackl1n/careeria/services/candidate/internal/usecase/resume"
)

type ResumeRenameResume struct {
	ResumeTarget
	ResumeID        uuid.UUID
	ExpectedVersion int64
	Title           string
}

func ToRenameResumeInput(actor uuid.UUID, req *pb.RenameResumeRequest) (ResumeRenameResume, error) {
	var out ResumeRenameResume
	if req == nil {
		return out, apperr.New(apperr.TypeInvalidArgument, "candidate_rpc_invalid_input", "invalid request data", nil)
	}

	var err error
	out.ResumeTarget, err = resumeTarget(actor, req.CandidateId, req.ExpectedProfileVersion)
	if err != nil {
		return out, apperr.Wrap("converter.ToRenameResumeInput", err)
	}

	out.ResumeID, err = UUID(req.ResumeId)
	if err != nil {
		return out, apperr.Wrap("converter.ToRenameResumeInput", err)
	}

	out.ExpectedVersion = req.ExpectedVersion
	out.Title = req.Title
	return out, nil
}

func ToRenameResumeResponse(result resumecase.ResumeResult) *pb.RenameResumeResponse {
	return &pb.RenameResumeResponse{
		Resume:         Resume(result.Resume),
		ProfileVersion: result.ProfileVersion,
	}
}
