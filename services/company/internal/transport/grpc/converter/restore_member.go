package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	"github.com/krackl1n/careeria/services/company/internal/domain/member"
)

type RestoreMemberInput struct {
	CompanyID       uuid.UUID
	MemberID        uuid.UUID
	ExpectedCompany int64
	ExpectedMember  int64
}

func ToRestoreMemberInput(req *pb.RestoreMemberRequest) (RestoreMemberInput, error) {
	var out RestoreMemberInput
	if req == nil {
		return out, status.Error(codes.InvalidArgument, "request is required")
	}

	var err error
	out.CompanyID, err = requestUUID(req.CompanyId, "company_id")
	if err != nil {
		return out, err
	}
	out.MemberID, err = requestUUID(req.MemberId, "member_id")
	if err != nil {
		return out, err
	}
	out.ExpectedCompany = req.ExpectedCompanyVersion
	out.ExpectedMember = req.ExpectedVersion
	return out, nil
}

func FromRestoreMemberOutput(value *member.Member, companyVersion int64) (*pb.RestoreMemberResponse, error) {
	entity, err := Member(value)
	if err != nil {
		return nil, err
	}

	return &pb.RestoreMemberResponse{Member: entity, CompanyVersion: companyVersion}, nil
}
