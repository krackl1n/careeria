package converter

import (
	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type AcceptOfferInput struct {
	OfferID                    uuid.UUID
	ExpectedVersion            int64
	ExpectedApplicationVersion int64
}

func ToAcceptOfferInput(req *pb.AcceptOfferRequest) (AcceptOfferInput, error) {
	var out AcceptOfferInput
	if req == nil {
		return out, status.Error(codes.InvalidArgument, "request is required")
	}
	var err error
	out.OfferID, err = UUID(req.OfferId, "offer_id")
	if err != nil {
		return out, err
	}
	out.ExpectedVersion = req.ExpectedVersion
	out.ExpectedApplicationVersion = req.ExpectedApplicationVersion
	return out, nil
}
