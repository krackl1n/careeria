package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	"github.com/krackl1n/careeria/services/company/internal/domain/company"
	"github.com/krackl1n/careeria/services/company/internal/domain/member"
	"github.com/krackl1n/careeria/services/company/internal/domain/readmodel"
)

type CreateCompanyInput struct {
	RequestID uuid.UUID
	Profile   company.Profile
}

func ToCreateCompanyInput(req *pb.CreateCompanyRequest) (CreateCompanyInput, error) {
	var out CreateCompanyInput
	if req == nil {
		return out, status.Error(codes.InvalidArgument, "request is required")
	}

	var err error
	out.RequestID, err = requestUUID(req.CreateRequestId, "create_request_id")
	if err != nil {
		return out, err
	}
	out.Profile, err = ProfileFromProto(req.Details)
	if err != nil {
		return out, err
	}

	return out, nil
}

func FromCreateCompanyOutput(value readmodel.Company, owner *member.Member) (*pb.CreateCompanyResponse, error) {
	entity, err := Company(value)
	if err != nil {
		return nil, err
	}
	member, err := Member(owner)
	if err != nil {
		return nil, err
	}

	return &pb.CreateCompanyResponse{Company: entity, Owner: member}, nil
}
