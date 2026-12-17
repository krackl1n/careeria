package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	"github.com/krackl1n/careeria/services/company/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/company/internal/domain/verification"
)

type ListVerificationRequestsInput struct {
	CompanyID     uuid.UUID
	Statuses      []verification.Status
	Limit         int
	BeforeOrdinal int64
}

func ToListVerificationRequestsInput(req *pb.ListVerificationRequestsRequest) (ListVerificationRequestsInput, error) {
	var out ListVerificationRequestsInput
	if req == nil {
		return out, status.Error(codes.InvalidArgument, "request is required")
	}

	var err error
	out.CompanyID, err = requestUUID(req.CompanyId, "company_id")
	if err != nil {
		return out, err
	}
	out.Statuses = make([]verification.Status, len(req.Statuses))
	for i, value := range req.Statuses {
		out.Statuses[i], err = VerificationRequestStatusFromProto(value)
		if err != nil {
			return out, err
		}
	}
	out.Limit = int(req.PageSize)
	out.BeforeOrdinal, err = decodeOrdinal(req.PageToken, newPageScope(out.CompanyID, "verifications", out.Statuses))
	if err != nil {
		return out, err
	}

	return out, nil
}

func FromListVerificationRequestsOutput(
	value readmodel.VerificationPage,
	companyVersion int64,
	companyID uuid.UUID,
	statuses []verification.Status,
) (*pb.ListVerificationRequestsResponse, error) {
	items := make([]*pb.VerificationRequest, 0, len(value.Requests))
	for _, item := range value.Requests {
		encoded, err := VerificationRequest(item)
		if err != nil {
			return nil, err
		}
		items = append(items, encoded)
	}
	token, err := encodeOrdinal(value.NextOrdinal, newPageScope(companyID, "verifications", statuses))
	if err != nil {
		return nil, err
	}

	return &pb.ListVerificationRequestsResponse{VerificationRequests: items, NextPageToken: token, CompanyVersion: companyVersion}, nil
}
