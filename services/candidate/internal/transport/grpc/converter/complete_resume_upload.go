package converter

import (
	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	dto "github.com/krackl1n/careeria/services/candidate/internal/dto"
)

func ToCompleteResumeUploadInput(actor uuid.UUID, req *pb.CompleteResumeUploadRequest) (dto.CompleteUpload, error) {
	var out dto.CompleteUpload
	if req == nil {
		return out, domain.ErrInvalid
	}

	var err error
	out.Target, err = target(actor, req.CandidateId, req.ExpectedProfileVersion)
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

func ToCompleteResumeUploadResponse(result dto.UploadResult) *pb.CompleteResumeUploadResponse {
	return &pb.CompleteResumeUploadResponse{
		Resume:         Resume(result.Resume),
		ResumeVersion:  Version(result.Version),
		ProfileVersion: result.ProfileVersion,
	}
}
