package converter

import (
	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	upload "github.com/krackl1n/careeria/services/candidate/internal/domain/resumeupload"
)

type ResumeBeginVersionUpload struct {
	ResumeTarget
	ResumeID         uuid.UUID
	OperationID      uuid.UUID
	ExpectedVersion  int64
	OriginalFilename string
}

func ToBeginResumeVersionUploadInput(actor uuid.UUID, req *pb.BeginResumeVersionUploadRequest) (ResumeBeginVersionUpload, error) {
	var out ResumeBeginVersionUpload
	if req == nil {
		return out, apperr.New(apperr.TypeInvalidArgument, "candidate_rpc_invalid_input", "invalid request data", nil)
	}

	var err error
	out.ResumeTarget, err = resumeTarget(actor, req.CandidateId, req.ExpectedProfileVersion)
	if err != nil {
		return out, apperr.Wrap("converter.ToBeginResumeVersionUploadInput", err)
	}

	out.ResumeID, err = UUID(req.ResumeId)
	if err != nil {
		return out, apperr.Wrap("converter.ToBeginResumeVersionUploadInput", err)
	}

	out.OperationID, err = UUID(req.OperationId)
	if err != nil {
		return out, apperr.Wrap("converter.ToBeginResumeVersionUploadInput", err)
	}

	out.ExpectedVersion = req.ExpectedVersion
	out.OriginalFilename = req.OriginalFilename
	return out, nil
}

func ToBeginResumeVersionUploadResponse(result upload.Upload) *pb.BeginResumeVersionUploadResponse {
	return &pb.BeginResumeVersionUploadResponse{
		Resume:         Resume(result.Resume),
		ResumeVersion:  Version(result.Version),
		Upload:         Upload(result.Upload),
		ProfileVersion: result.ProfileVersion,
	}
}
