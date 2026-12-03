package converter

import (
	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/command"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
)

func ToChangeJobSearchStatusInput(actor uuid.UUID, req *pb.ChangeJobSearchStatusRequest) (command.ChangeSearchStatus, error) {
	var out command.ChangeSearchStatus
	if req == nil {
		return out, domain.ErrInvalid
	}
	var err error
	out.Target, err = target(actor, req.CandidateId, req.ExpectedVersion)
	if err != nil {
		return out, err
	}
	out.Status, err = searchStatus(req.SearchStatus)
	if err != nil {
		return out, err
	}
	return out, nil
}
func ToChangeJobSearchStatusResponse(result *profile.Profile) *pb.ChangeJobSearchStatusResponse {
	return &pb.ChangeJobSearchStatusResponse{Profile: Profile(result)}
}
