package converter

import (
	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/command"
)

func ToUpdatePreferencesInput(actor uuid.UUID, req *pb.UpdatePreferencesRequest) (command.UpdatePreferences, error) {
	var out command.UpdatePreferences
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
func ToUpdatePreferencesResponse(result command.PreferencesResult) *pb.UpdatePreferencesResponse {
	return &pb.UpdatePreferencesResponse{Preferences: Preferences(result.Preferences), ProfileVersion: result.ProfileVersion}
}
