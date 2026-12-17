package hiring

import (
	"context"
	"fmt"
	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	domain "github.com/krackl1n/careeria/services/communication/internal/domain"
	"github.com/krackl1n/careeria/services/communication/internal/domain/access"
	"github.com/krackl1n/careeria/services/communication/internal/domain/conversation"
	"github.com/krackl1n/careeria/services/communication/internal/integrations/rpcclient"
	"google.golang.org/grpc/metadata"
)

type ContextAuthority struct {
	applications pb.ApplicationServiceClient
	interviews   pb.InterviewServiceClient
}

func NewContextAuthority(applications pb.ApplicationServiceClient, interviews pb.InterviewServiceClient) (*ContextAuthority, error) {
	if applications == nil || interviews == nil {
		return nil, fmt.Errorf("Hiring application and interview clients are required")
	}
	return &ContextAuthority{applications: applications, interviews: interviews}, nil
}
func (a *ContextAuthority) CheckParticipants(ctx context.Context, actor uuid.UUID, resource access.Resource, ids []uuid.UUID) error {
	if actor == uuid.Nil || resource.ContextID == uuid.Nil || len(ids) == 0 {
		return fmt.Errorf("%w: contextual identities are required", domain.ErrInvalid)
	}
	switch resource.Type {
	case conversation.Application:
		for _, id := range ids {
			userCtx := metadata.NewOutgoingContext(ctx, metadata.Pairs("x-principal-sub", id.String()))
			result, err := a.applications.GetApplication(userCtx, &pb.GetApplicationRequest{ApplicationId: resource.ContextID.String()})
			if err != nil {
				return rpcclient.Error("check application participant", err)
			}
			if result == nil || result.Application == nil || result.Application.Id != resource.ContextID.String() {
				return fmt.Errorf("Hiring returned inconsistent application")
			}
		}
	case conversation.Interview:
		userCtx := metadata.NewOutgoingContext(ctx, metadata.Pairs("x-principal-sub", actor.String()))
		result, err := a.interviews.GetInterview(userCtx, &pb.GetInterviewRequest{InterviewId: resource.ContextID.String()})
		if err != nil {
			return rpcclient.Error("check interview context", err)
		}
		if result == nil || result.Interview == nil || result.Interview.Id != resource.ContextID.String() {
			return fmt.Errorf("Hiring returned inconsistent interview")
		}
		allowed := make(map[string]bool, len(result.Interview.Participants))
		for _, p := range result.Interview.Participants {
			if p != nil {
				allowed[p.IdentityId] = true
			}
		}
		for _, id := range ids {
			if !allowed[id.String()] {
				return fmt.Errorf("%w: identity is not an interview participant", domain.ErrForbidden)
			}
		}
	default:
		return fmt.Errorf("%w: contextual conversation type is required", domain.ErrInvalid)
	}
	return nil
}
