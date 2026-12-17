package candidate

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	domain "github.com/krackl1n/careeria/services/assessment/internal/domain"
	"github.com/krackl1n/careeria/services/assessment/internal/integrations/rpcclient"
)

type Directory struct {
	Client pb.CandidateQueryServiceClient
}

func (d Directory) OwnedCandidateID(ctx context.Context, actor uuid.UUID) (uuid.UUID, error) {
	result, err := d.Client.GetMyProfile(ctx, &pb.GetMyProfileRequest{})
	if err != nil {
		return uuid.Nil, rpcclient.Error("resolve candidate profile", err)
	}

	profile := result.GetProfile().GetProfile()
	if profile.GetIdentityId() != actor.String() {
		return uuid.Nil, fmt.Errorf("candidate profile owner: %w", domain.ErrScope)
	}
	id, err := uuid.Parse(profile.GetCandidateId())
	if err != nil || id == uuid.Nil {
		return uuid.Nil, fmt.Errorf("Candidate returned an invalid profile ID")
	}
	return id, nil
}
