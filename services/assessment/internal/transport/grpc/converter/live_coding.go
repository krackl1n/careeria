package converter

import (
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/assessment/v1"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/readmodel"
)

func protoLiveCodingAccess(value readmodel.LiveCodingAccess) (*pb.LiveCodingAccess, error) {
	if value.ServerURL == "" || value.RoomName == "" || value.ParticipantToken == "" {
		return nil, status.Error(codes.Internal, "incomplete live coding access")
	}

	expires, err := responseTime(value.ExpiresAt)
	if err != nil {
		return nil, err
	}

	return &pb.LiveCodingAccess{
		ServerUrl:        value.ServerURL,
		RoomName:         value.RoomName,
		ParticipantToken: value.ParticipantToken,
		ExpiresAt:        expires,
	}, nil
}
