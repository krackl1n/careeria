package converter

import (
	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/command"
)

func ToRenameResumeInput(actor uuid.UUID, req *pb.RenameResumeRequest) (command.RenameResume, error) {
	var out command.RenameResume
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
	out.ExpectedVersion = req.ExpectedVersion
	out.Title = req.Title
	return out, nil
}
func ToRenameResumeResponse(result command.ResumeResult) *pb.RenameResumeResponse {
	return &pb.RenameResumeResponse{Resume: Resume(result.Resume), ProfileVersion: result.ProfileVersion}
}
