package converter

import (
	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	preferences "github.com/krackl1n/careeria/services/candidate/internal/domain/preferences"
	profilecase "github.com/krackl1n/careeria/services/candidate/internal/usecase/candidateprofile"
)

type ProfileUpdatePreferences struct {
	ProfileTarget
	ExpectedVersion int64
	Details         preferences.CareerPlan
}

func ToUpdatePreferencesInput(actor uuid.UUID, req *pb.UpdatePreferencesRequest) (ProfileUpdatePreferences, error) {
	var out ProfileUpdatePreferences
	if req == nil {
		return out, apperr.New(apperr.TypeInvalidArgument, "candidate_rpc_invalid_input", "invalid request data", nil)
	}

	var err error
	out.ProfileTarget, err = target(actor, req.CandidateId, req.ExpectedProfileVersion)
	if err != nil {
		return out, apperr.Wrap("converter.ToUpdatePreferencesInput", err)
	}

	out.ExpectedVersion = req.ExpectedVersion
	out.Details, err = preferencesInput(req.Details)
	if err != nil {
		return out, apperr.Wrap("converter.ToUpdatePreferencesInput", err)
	}

	return out, nil
}

func ToUpdatePreferencesResponse(result profilecase.PreferencesResult) *pb.UpdatePreferencesResponse {
	return &pb.UpdatePreferencesResponse{
		Preferences:    Preferences(result.Preferences),
		ProfileVersion: result.ProfileVersion,
	}
}
