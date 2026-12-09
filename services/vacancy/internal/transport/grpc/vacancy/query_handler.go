package vacancy

import (
	"errors"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/vacancy/v1"
)

type QueryHandler struct {
	pb.UnimplementedVacancyQueryServiceServer
	service QueryService
}

func NewQueryHandler(service QueryService) (*QueryHandler, error) {
	if service == nil {
		return nil, errors.New("vacancy query service is required")
	}

	return &QueryHandler{service: service}, nil
}
