package converter

import (
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	domain "github.com/krackl1n/careeria/services/hiring/internal/domain/offer"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func OfferStatusToProto(value domain.OfferStatus) (pb.OfferStatus, error) {
	switch value {
	case domain.StatusDraft:
		return pb.OfferStatus_OFFER_STATUS_DRAFT, nil
	case domain.StatusSent:
		return pb.OfferStatus_OFFER_STATUS_SENT, nil
	case domain.StatusAccepted:
		return pb.OfferStatus_OFFER_STATUS_ACCEPTED, nil
	case domain.StatusDeclined:
		return pb.OfferStatus_OFFER_STATUS_DECLINED, nil
	case domain.StatusExpired:
		return pb.OfferStatus_OFFER_STATUS_EXPIRED, nil
	case domain.StatusRevoked:
		return pb.OfferStatus_OFFER_STATUS_REVOKED, nil
	default:
		return 0, status.Error(codes.Internal, "invalid hiring resource offer_status")
	}
}
