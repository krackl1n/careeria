package validation

import (
	"context"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/vacancy/v1"
	"google.golang.org/grpc"
)

func Unary(ctx context.Context, request any, _ *grpc.UnaryServerInfo, next grpc.UnaryHandler) (any, error) {
	if update, ok := request.(*pb.UpdateVacancyDetailsRequest); ok {
		if err := UpdateMask(update); err != nil {
			return nil, err
		}
	}

	return next(ctx, request)
}
