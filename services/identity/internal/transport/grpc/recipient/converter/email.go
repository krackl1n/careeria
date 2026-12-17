package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/identity/admin/v1"
	"github.com/krackl1n/careeria/services/identity/internal/domain/identity"
)

func IdentityID(request *pb.GetRecipientEmailRequest) (identity.ID, error) {
	id, err := uuid.Parse(request.GetIdentityId())
	if err != nil || id == uuid.Nil {
		return identity.ID{}, status.Error(codes.InvalidArgument, "nonzero recipient identity UUID is required")
	}
	return identity.ID(id), nil
}

func EmailResponse(id identity.ID, email identity.EmailAddress) *pb.GetRecipientEmailResponse {
	return &pb.GetRecipientEmailResponse{IdentityId: id.UUID().String(), Email: string(email)}
}
