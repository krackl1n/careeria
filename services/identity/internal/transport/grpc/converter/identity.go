package converter

import (
	"errors"
	identityv1 "github.com/krackl1n/careeria/contracts/gen/careeria/identity/v1"
	identitydomain "github.com/krackl1n/careeria/services/identity/internal/domain/identity"
	identityprofiledomain "github.com/krackl1n/careeria/services/identity/internal/domain/identityprofile"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func IdentitySummary(identity *identitydomain.Identity, profile *identityprofiledomain.Profile) (*identityv1.IdentitySummary, error) {
	if profile == nil {
		return nil, errors.New("convert authentication context: identity profile is missing")
	}
	result := &identityv1.IdentitySummary{
		Subject: identity.ID.UUID().String(),
		Profile: &identityv1.IdentityProfile{
			FamilyName:     profile.FamilyName,
			GivenName:      profile.GivenName,
			MiddleName:     profile.MiddleName,
			Source:         toProfileSource(profile.Source),
			AssuranceLevel: toAssuranceLevel(profile.AssuranceLevel),
			Version:        profile.Version,
			CreatedAt:      timestamppb.New(profile.CreatedAt),
			UpdatedAt:      timestamppb.New(profile.UpdatedAt),
		},
	}
	for index := range identity.Emails {
		email := &identity.Emails[index]
		if email.IsPrimaryEmail() {
			address := string(email.Address)
			verified := email.VerifiedAt != nil
			result.Email = &address
			result.EmailVerified = &verified
			break
		}
	}
	for index := range identity.Phones {
		phone := &identity.Phones[index]
		if phone.IsPrimaryPhone() {
			number := string(phone.Number)
			verified := phone.VerifiedAt != nil
			result.PhoneNumber = &number
			result.PhoneNumberVerified = &verified
			break
		}
	}
	return result, nil
}

func toProfileSource(source identityprofiledomain.Source) identityv1.IdentityProfileSource {
	switch source {
	case identityprofiledomain.SourceSelfDeclared:
		return identityv1.IdentityProfileSource_IDENTITY_PROFILE_SOURCE_SELF_DECLARED
	case identityprofiledomain.SourceProvisioned:
		return identityv1.IdentityProfileSource_IDENTITY_PROFILE_SOURCE_PROVISIONED
	case identityprofiledomain.SourceVerified:
		return identityv1.IdentityProfileSource_IDENTITY_PROFILE_SOURCE_VERIFIED
	default:
		return identityv1.IdentityProfileSource_IDENTITY_PROFILE_SOURCE_UNSPECIFIED
	}
}

func toAssuranceLevel(level identityprofiledomain.AssuranceLevel) identityv1.IdentityAssuranceLevel {
	switch level {
	case identityprofiledomain.AssuranceLevelSelfDeclared:
		return identityv1.IdentityAssuranceLevel_IDENTITY_ASSURANCE_LEVEL_SELF_DECLARED
	case identityprofiledomain.AssuranceLevelOrganizationAsserted:
		return identityv1.IdentityAssuranceLevel_IDENTITY_ASSURANCE_LEVEL_ORGANIZATION_ASSERTED
	case identityprofiledomain.AssuranceLevelIdentityVerified:
		return identityv1.IdentityAssuranceLevel_IDENTITY_ASSURANCE_LEVEL_IDENTITY_VERIFIED
	default:
		return identityv1.IdentityAssuranceLevel_IDENTITY_ASSURANCE_LEVEL_UNSPECIFIED
	}
}
