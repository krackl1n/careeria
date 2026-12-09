package converter

import (
	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	resumecase "github.com/krackl1n/careeria/services/candidate/internal/usecase/resume"
)

type ResumeActivateVersion struct {
	ResumeTarget
	ResumeID                uuid.UUID
	VersionID               uuid.UUID
	ExpectedVersion         int64
	ExpectedDocumentVersion int64
}

func ToActivateResumeVersionInput(actor uuid.UUID, req *pb.ActivateResumeVersionRequest) (ResumeActivateVersion, error) {
	var out ResumeActivateVersion
	if req == nil {
		return out, apperr.New(apperr.TypeInvalidArgument, "candidate_rpc_invalid_input", "invalid request data", nil)
	}

	var err error
	out.ResumeTarget, err = resumeTarget(actor, req.CandidateId, req.ExpectedProfileVersion)
	if err != nil {
		return out, apperr.Wrap("converter.ToActivateResumeVersionInput", err)
	}

	out.ResumeID, err = UUID(req.ResumeId)
	if err != nil {
		return out, apperr.Wrap("converter.ToActivateResumeVersionInput", err)
	}

	out.VersionID, err = UUID(req.ResumeVersionId)
	if err != nil {
		return out, apperr.Wrap("converter.ToActivateResumeVersionInput", err)
	}

	out.ExpectedVersion = req.ExpectedVersion
	out.ExpectedDocumentVersion = req.ExpectedResumeVersion
	return out, nil
}

func ToActivateResumeVersionResponse(result resumecase.ResumeResult) *pb.ActivateResumeVersionResponse {
	return &pb.ActivateResumeVersionResponse{
		Resume:         Resume(result.Resume),
		ProfileVersion: result.ProfileVersion,
	}
}
