package converter

import (
	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type SendOfferInput struct {
	OfferID         uuid.UUID
	ExpectedVersion int64
}

func ToSendOfferInput(req *pb.SendOfferRequest) (SendOfferInput, error) {
	var out SendOfferInput
	if req == nil {
		return out, status.Error(codes.InvalidArgument, "request is required")
	}
	var err error
	out.OfferID, err = UUID(req.OfferId, "offer_id")
	if err != nil {
		return out, err
	}
	out.ExpectedVersion = req.ExpectedVersion
	return out, nil
}
