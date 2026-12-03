package converter

import (
	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
	dto "github.com/krackl1n/careeria/services/candidate/internal/dto"
)

func ToCancelResumeUploadInput(actor uuid.UUID, req *pb.CancelResumeUploadRequest) (dto.CancelUpload, error) {
	var out dto.CancelUpload
	if req == nil {
		return out, domain.ErrInvalid
	}

	var err error
	out.ActorID = actor
	out.CandidateID, err = UUID(req.CandidateId)
	if err != nil {
		return out, err
	}

	out.VersionID, err = UUID(req.ResumeVersionId)
	if err != nil {
		return out, err
	}

	out.ExpectedVersion = req.ExpectedVersion
	return out, nil
}

func ToCancelResumeUploadResponse(result *resumeversion.Version) *pb.CancelResumeUploadResponse {
	return &pb.CancelResumeUploadResponse{ResumeVersion: Version(result)}
}
