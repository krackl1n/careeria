package converter

import (
	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	dto "github.com/krackl1n/careeria/services/candidate/internal/dto"
)

func ToBeginResumeUploadInput(actor uuid.UUID, req *pb.BeginResumeUploadRequest) (dto.BeginResumeUpload, error) {
	var out dto.BeginResumeUpload
	if req == nil {
		return out, domain.ErrInvalid
	}

	var err error
	out.Target, err = target(actor, req.CandidateId, req.ExpectedProfileVersion)
	if err != nil {
		return out, err
	}

	out.OperationID, err = UUID(req.OperationId)
	if err != nil {
		return out, err
	}

	out.Title = req.Title
	out.Language = req.Language
	out.OriginalFilename = req.OriginalFilename
	return out, nil
}

func ToBeginResumeUploadResponse(result dto.UploadResult) *pb.BeginResumeUploadResponse {
	return &pb.BeginResumeUploadResponse{
		Resume:         Resume(result.Resume),
		ResumeVersion:  Version(result.Version),
		Upload:         Upload(result.Upload),
		ProfileVersion: result.ProfileVersion,
	}
}
