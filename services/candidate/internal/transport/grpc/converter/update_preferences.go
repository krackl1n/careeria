package converter

import (
	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	dto "github.com/krackl1n/careeria/services/candidate/internal/dto"
)

func ToUpdatePreferencesInput(actor uuid.UUID, req *pb.UpdatePreferencesRequest) (dto.UpdatePreferences, error) {
	var out dto.UpdatePreferences
	if req == nil {
		return out, domain.ErrInvalid
	}

	var err error
	out.Target, err = target(actor, req.CandidateId, req.ExpectedProfileVersion)
	if err != nil {
		return out, err
	}

	out.ExpectedVersion = req.ExpectedVersion
	out.Details, err = preferencesInput(req.Details)
	if err != nil {
		return out, err
	}

	return out, nil
}

func ToUpdatePreferencesResponse(result dto.PreferencesResult) *pb.UpdatePreferencesResponse {
	return &pb.UpdatePreferencesResponse{
		Preferences:    Preferences(result.Preferences),
		ProfileVersion: result.ProfileVersion,
	}
}
