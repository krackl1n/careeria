package converter

import (
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	o "github.com/krackl1n/careeria/services/hiring/internal/domain/offer"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func Offer(value *o.JobOffer) (*pb.Offer, error) {
	if value == nil {
		return nil, status.Error(codes.Internal, "missing offer")
	}
	state, err := OfferStatusToProto(value.Status)
	if err != nil {
		return nil, err
	}
	expires, err := responseTime(value.ExpiresAt)
	if err != nil {
		return nil, err
	}
	created, err := responseTime(value.CreatedAt)
	if err != nil {
		return nil, err
	}
	updated, err := responseTime(value.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &pb.Offer{
		Id:            value.ID.String(),
		ApplicationId: value.ApplicationID.String(),
		Compensation:  value.Compensation,
		Currency:      string(value.Currency),
		Grade:         value.Grade,
		Status:        state,
		ExpiresAt:     expires,
		Version:       value.Version,
		CreatedAt:     created,
		UpdatedAt:     updated,
	}, nil
}
