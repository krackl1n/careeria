package converter

import (
	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	dto "github.com/krackl1n/careeria/services/candidate/internal/dto"
)

func ToArchiveProfileInput(actor uuid.UUID, req *pb.ArchiveProfileRequest) (dto.Target, error) {
	var out dto.Target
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

func ToArchiveProfileResponse(result *profile.Profile) *pb.ArchiveProfileResponse {
	return &pb.ArchiveProfileResponse{Profile: Profile(result)}
}
