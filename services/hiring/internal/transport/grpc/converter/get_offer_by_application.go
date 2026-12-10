package converter

import (
	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	o "github.com/krackl1n/careeria/services/hiring/internal/domain/offer"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type GetOfferByApplicationInput struct {
	ApplicationID uuid.UUID
}

func ToGetOfferByApplicationInput(req *pb.GetOfferByApplicationRequest) (GetOfferByApplicationInput, error) {
	var out GetOfferByApplicationInput
	if req == nil {
		return out, status.Error(codes.InvalidArgument, "request is required")
	}
	var err error
	out.ApplicationID, err = UUID(req.ApplicationId, "application_id")
	if err != nil {
		return out, err
	}
	return out, nil
}

func ToGetOfferByApplicationResponse(value *o.JobOffer) (*pb.GetOfferByApplicationResponse, error) {
	entity, err := Offer(value)
	if err != nil {
		return nil, err
	}
	return &pb.GetOfferByApplicationResponse{Offer: entity}, nil
}
