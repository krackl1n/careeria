package converter

import (
	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/command"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
)

func ToRestoreProfileInput(actor uuid.UUID, req *pb.RestoreProfileRequest) (command.Target, error) {
	var out command.Target
	if req == nil {
		return out, domain.ErrInvalid
	}
	var err error
	out, err = target(actor, req.CandidateId, req.ExpectedVersion)
	if err != nil {
		return out, err
	}
	return out, nil
}
func ToRestoreProfileResponse(result *profile.Profile) *pb.RestoreProfileResponse {
	return &pb.RestoreProfileResponse{Profile: Profile(result)}
}
