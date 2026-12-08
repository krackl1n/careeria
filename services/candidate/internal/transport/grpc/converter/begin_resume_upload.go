package converter

import (
	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	upload "github.com/krackl1n/careeria/services/candidate/internal/domain/resumeupload"
)

type ResumeBeginResumeUpload struct {
	ResumeTarget
	OperationID      uuid.UUID
	Title            string
	Language         string
	OriginalFilename string
}

func ToBeginResumeUploadInput(actor uuid.UUID, req *pb.BeginResumeUploadRequest) (ResumeBeginResumeUpload, error) {
	var out ResumeBeginResumeUpload
	if req == nil {
		return out, apperr.New(apperr.TypeInvalidArgument, "candidate_rpc_invalid_input", "invalid request data", nil)
	}

	var err error
	out.ResumeTarget, err = resumeTarget(actor, req.CandidateId, req.ExpectedProfileVersion)
	if err != nil {
		return out, apperr.Wrap("converter.ToBeginResumeUploadInput", err)
	}

	out.OperationID, err = UUID(req.OperationId)
	if err != nil {
		return out, apperr.Wrap("converter.ToBeginResumeUploadInput", err)
	}

	out.Title = req.Title
	out.Language = req.Language
	out.OriginalFilename = req.OriginalFilename
	return out, nil
}

func ToBeginResumeUploadResponse(result upload.Upload) *pb.BeginResumeUploadResponse {
	return &pb.BeginResumeUploadResponse{
		Resume:         Resume(result.Resume),
		ResumeVersion:  Version(result.Version),
		Upload:         Upload(result.Upload),
		ProfileVersion: result.ProfileVersion,
	}
}
