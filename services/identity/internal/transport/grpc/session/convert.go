package session

import (
	"fmt"
	identityv1 "github.com/krackl1n/careeria/contracts/gen/careeria/identity/v1"
	authenticationdomain "github.com/krackl1n/careeria/services/identity/internal/domain/authentication"
	"github.com/krackl1n/careeria/services/identity/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/identity/internal/transport/grpc/converter"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func toResponse(output readmodel.IdentitySession) (*identityv1.GetIdentitySessionResponse, error) {
	identity, err := converter.IdentitySummary(output.Identity, output.Profile)
	if err != nil {
		return nil, err
	}
	s := output.Session
	result := &identityv1.IdentitySession{
		Id: s.ID.UUID().String(), Identity: identity,
		OauthClient:         &identityv1.OAuthClientSummary{ClientId: string(output.Client.ClientID), Name: output.Client.Name, Description: output.Client.Description},
		AuthenticationLevel: identityv1.AuthenticationLevel_AUTHENTICATION_LEVEL_UNSPECIFIED,
		CreatedAt:           timestamppb.New(s.CreatedAt), AuthenticatedAt: timestamppb.New(s.AuthenticatedAt), IdleExpiresAt: timestamppb.New(s.IdleExpiresAt), AbsoluteExpiresAt: timestamppb.New(s.AbsoluteExpiresAt),
		UserAgent: s.UserAgent, DeviceName: s.DeviceName,
	}
	switch s.AuthenticationLevel {
	case authenticationdomain.LevelSingleFactor:
		result.AuthenticationLevel = identityv1.AuthenticationLevel_AUTHENTICATION_LEVEL_SINGLE_FACTOR
	case authenticationdomain.LevelMultiFactor:
		result.AuthenticationLevel = identityv1.AuthenticationLevel_AUTHENTICATION_LEVEL_MULTI_FACTOR
	default:
		return nil, fmt.Errorf("convert current session: unknown authentication level")
	}
	for _, method := range s.AuthenticatedMethods {
		result.AuthenticatedMethods = append(result.AuthenticatedMethods, string(method))
	}
	for _, scope := range s.Scopes {
		result.Scopes = append(result.Scopes, string(scope))
	}
	if s.IPAddress != nil {
		value := string(*s.IPAddress)
		result.IpAddress = &value
	}
	if s.LastSeenAt != nil {
		result.LastSeenAt = timestamppb.New(*s.LastSeenAt)
	}
	return &identityv1.GetIdentitySessionResponse{Session: result}, nil
}
