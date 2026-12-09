package converter

import (
	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
)

type ResumeCancelUpload struct {
	ActorID         uuid.UUID
	CandidateID     uuid.UUID
	VersionID       uuid.UUID
	ExpectedVersion int64
}

func ToCancelResumeUploadInput(actor uuid.UUID, req *pb.CancelResumeUploadRequest) (ResumeCancelUpload, error) {
	var out ResumeCancelUpload
	if req == nil {
		return out, apperr.New(apperr.TypeInvalidArgument, "candidate_rpc_invalid_input", "invalid request data", nil)
	}

	var err error
	out.ActorID = actor
	out.CandidateID, err = UUID(req.CandidateId)
	if err != nil {
		return out, apperr.Wrap("converter.ToCancelResumeUploadInput", err)
	}

	out.VersionID, err = UUID(req.ResumeVersionId)
	if err != nil {
		return out, apperr.Wrap("converter.ToCancelResumeUploadInput", err)
	}

	out.ExpectedVersion = req.ExpectedVersion
	return out, nil
}

func ToCancelResumeUploadResponse(result *resumeversion.Version) *pb.CancelResumeUploadResponse {
	return &pb.CancelResumeUploadResponse{ResumeVersion: Version(result)}
}
