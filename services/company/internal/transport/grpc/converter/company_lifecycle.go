package converter

import (
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	"github.com/krackl1n/careeria/services/company/internal/domain/company"
)

func CompanyLifecycleToProto(value company.Lifecycle) (pb.CompanyLifecycle, error) {
	encoded, ok := pb.CompanyLifecycle_value["COMPANY_LIFECYCLE_"+string(value)]
	if !ok || encoded == 0 {
		return 0, status.Error(codes.Internal, "invalid company resource CompanyLifecycle")
	}

	return pb.CompanyLifecycle(encoded), nil
}
