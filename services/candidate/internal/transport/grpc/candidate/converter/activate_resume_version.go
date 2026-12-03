package converter

import (
	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/command"
)

func ToActivateResumeVersionInput(actor uuid.UUID, req *pb.ActivateResumeVersionRequest) (command.ActivateVersion, error) {
	var out command.ActivateVersion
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
	out.VersionID, err = UUID(req.ResumeVersionId)
	if err != nil {
		return out, err
	}
	out.ExpectedVersion = req.ExpectedVersion
	out.ExpectedDocumentVersion = req.ExpectedResumeVersion
	return out, nil
}
func ToActivateResumeVersionResponse(result command.ResumeResult) *pb.ActivateResumeVersionResponse {
	return &pb.ActivateResumeVersionResponse{Resume: Resume(result.Resume), ProfileVersion: result.ProfileVersion}
}
