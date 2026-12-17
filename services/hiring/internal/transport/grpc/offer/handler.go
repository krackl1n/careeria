package offer

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	o "github.com/krackl1n/careeria/services/hiring/internal/domain/offer"
)

type Service interface {
	CreateOffer(
		ctx context.Context,
		applicationID uuid.UUID,
		actorID uuid.UUID,
		expectedApplicationVersion int64,
		compensation int64,
		currency o.Currency,
		grade string,
		expiresAt time.Time,
	) (uuid.UUID, error)
	SendOffer(ctx context.Context, offerID uuid.UUID, actorID uuid.UUID, expectedVersion int64) error
	AcceptOffer(
		ctx context.Context,
		offerID uuid.UUID,
		actorID uuid.UUID,
		expectedVersion int64,
		expectedApplicationVersion int64,
	) error
	DeclineOffer(
		ctx context.Context,
		offerID uuid.UUID,
		actorID uuid.UUID,
		expectedVersion int64,
		expectedApplicationVersion int64,
		reason string,
	) error
	RevokeOffer(
		ctx context.Context,
		offerID uuid.UUID,
		actorID uuid.UUID,
		expectedVersion int64,
		expectedApplicationVersion int64,
		reason string,
	) error
	GetOffer(ctx context.Context, offerID uuid.UUID, actorID uuid.UUID) (*o.JobOffer, error)
	GetOfferByApplication(ctx context.Context, applicationID uuid.UUID, actorID uuid.UUID) (*o.JobOffer, error)
}

type Handler struct {
	pb.UnimplementedOfferServiceServer
	service Service
}

func NewHandler(service Service) (*Handler, error) {
	if service == nil {
		return nil, errors.New("offer service is required")
	}
	return &Handler{service: service}, nil
}
