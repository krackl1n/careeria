package converter

import (
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	"github.com/krackl1n/careeria/services/company/internal/domain/readmodel"
)

func Company(value readmodel.Company) (*pb.Company, error) {
	if value.Company == nil {
		return nil, status.Error(codes.Internal, "missing company")
	}
	entity := value.Company
	lifecycle, err := CompanyLifecycleToProto(entity.Lifecycle)
	if err != nil {
		return nil, err
	}
	verification, err := VerificationStateToProto(value.VerificationState)
	if err != nil {
		return nil, err
	}
	created, err := responseTime(entity.CreatedAt)
	if err != nil {
		return nil, err
	}
	updated, err := responseTime(entity.UpdatedAt)
	if err != nil {
		return nil, err
	}
	verified, err := optionalTime(value.VerifiedAt)
	if err != nil {
		return nil, err
	}

	var block *pb.CompanyBlock
	if !entity.BlockedAt.IsZero() {
		at, err := responseTime(entity.BlockedAt)
		if err != nil {
			return nil, err
		}
		block = &pb.CompanyBlock{BlockedBy: entity.BlockedBy.String(), BlockedAt: at, Reason: entity.BlockReason}
	}

	return &pb.Company{
		Id: entity.ID.String(),
		Details: &pb.CompanyDetails{Name: entity.Profile.Name, Description: entity.Profile.Description, WebsiteUrl: entity.Profile.WebsiteURL,
			Registration: &pb.RegistrationDetails{
				LegalName: entity.Profile.Registration.LegalName,
				Country:   entity.Profile.Registration.Country,
				Number:    entity.Profile.Registration.Number,
			},
		},
		Lifecycle: lifecycle, VerificationState: verification, VerifiedAt: verified, Block: block,
		Version: entity.Version, CreatedAt: created, UpdatedAt: updated, LatestVerificationRequestId: optionalUUID(value.LatestVerificationRequestID),
	}, nil
}
