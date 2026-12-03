package vacancy

import (
	"errors"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/vacancy/v1"
)

type Handler struct {
	pb.UnimplementedVacancyServiceServer
	service CommandService
}

func NewHandler(service CommandService) (*Handler, error) {
	if service == nil {
		return nil, errors.New("vacancy command service is required")
	}

	return &Handler{service: service}, nil
}
