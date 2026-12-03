package converter

import (
	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	dto "github.com/krackl1n/careeria/services/candidate/internal/dto"
)

func ToBeginResumeVersionUploadInput(actor uuid.UUID, req *pb.BeginResumeVersionUploadRequest) (dto.BeginVersionUpload, error) {
	var out dto.BeginVersionUpload
	if req == nil {
		return out, domain.ErrInvalid
	}

	var err error
	out.Target, err = target(actor, req.CandidateId, req.ExpectedProfileVersion)
	if err != nil {
		return out, err
	}

	out.ResumeID, err = UUID(req.ResumeId)
	if err != nil {
		return out, err
	}

	out.OperationID, err = UUID(req.OperationId)
	if err != nil {
		return out, err
	}

	out.ExpectedVersion = req.ExpectedVersion
	out.OriginalFilename = req.OriginalFilename
	return out, nil
}

func ToBeginResumeVersionUploadResponse(result dto.UploadResult) *pb.BeginResumeVersionUploadResponse {
	return &pb.BeginResumeVersionUploadResponse{
		Resume:         Resume(result.Resume),
		ResumeVersion:  Version(result.Version),
		Upload:         Upload(result.Upload),
		ProfileVersion: result.ProfileVersion,
	}
}
