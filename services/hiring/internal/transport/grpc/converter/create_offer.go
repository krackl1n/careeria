package converter

import (
	"time"

	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	o "github.com/krackl1n/careeria/services/hiring/internal/domain/offer"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type CreateOfferInput struct {
	ApplicationID              uuid.UUID
	ExpectedApplicationVersion int64
	Compensation               int64
	Currency                   o.Currency
	Grade                      string
	ExpiresAt                  time.Time
}

func ToCreateOfferInput(req *pb.CreateOfferRequest) (CreateOfferInput, error) {
	var out CreateOfferInput
	if req == nil {
		return out, status.Error(codes.InvalidArgument, "request is required")
	}
	var err error
	out.ApplicationID, err = UUID(req.ApplicationId, "application_id")
	if err != nil {
		return out, err
	}
	out.ExpectedApplicationVersion = req.ExpectedApplicationVersion
	out.Compensation = req.Compensation
	out.Currency = o.Currency(req.Currency)
	out.Grade = req.Grade
	out.ExpiresAt, err = requestTime(req.ExpiresAt, "expires_at")
	if err != nil {
		return out, err
	}
	return out, nil
}

func ToCreateOfferResponse(value uuid.UUID) (*pb.CreateOfferResponse, error) {
	if value == uuid.Nil {
		return nil, status.Error(codes.Internal, "missing created resource ID")
	}
	return &pb.CreateOfferResponse{OfferId: value.String()}, nil
}
