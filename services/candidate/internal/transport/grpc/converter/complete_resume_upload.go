package converter

import (
	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	upload "github.com/krackl1n/careeria/services/candidate/internal/domain/resumeupload"
)

type ResumeCompleteUpload struct {
	ResumeTarget
	VersionID       uuid.UUID
	ExpectedVersion int64
}

func ToCompleteResumeUploadInput(actor uuid.UUID, req *pb.CompleteResumeUploadRequest) (ResumeCompleteUpload, error) {
	var out ResumeCompleteUpload
	if req == nil {
		return out, apperr.New(apperr.TypeInvalidArgument, "candidate_rpc_invalid_input", "invalid request data", nil)
	}

	var err error
	out.ResumeTarget, err = resumeTarget(actor, req.CandidateId, req.ExpectedProfileVersion)
	if err != nil {
		return out, apperr.Wrap("converter.ToCompleteResumeUploadInput", err)
	}

	out.VersionID, err = UUID(req.ResumeVersionId)
	if err != nil {
		return out, apperr.Wrap("converter.ToCompleteResumeUploadInput", err)
	}

	out.ExpectedVersion = req.ExpectedVersion
	return out, nil
}

func ToCompleteResumeUploadResponse(result upload.Upload) *pb.CompleteResumeUploadResponse {
	return &pb.CompleteResumeUploadResponse{
		Resume:         Resume(result.Resume),
		ResumeVersion:  Version(result.Version),
		ProfileVersion: result.ProfileVersion,
	}
}
