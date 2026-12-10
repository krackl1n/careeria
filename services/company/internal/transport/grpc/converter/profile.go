package converter

import (
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	"github.com/krackl1n/careeria/services/company/internal/domain/company"
	"github.com/krackl1n/careeria/services/company/internal/domain/registration"
)

func ProfileFromProto(value *pb.CompanyDetailsInput) (company.Profile, error) {
	if value == nil {
		return company.Profile{}, status.Error(codes.InvalidArgument, "company details are required")
	}

	return company.Profile{
		Name: value.Name, Description: value.Description, WebsiteURL: value.WebsiteUrl,
		Registration: registration.Details{
			LegalName: value.Registration.GetLegalName(),
			Country:   value.Registration.GetCountry(),
			Number:    value.Registration.GetNumber(),
		},
	}, nil
}
