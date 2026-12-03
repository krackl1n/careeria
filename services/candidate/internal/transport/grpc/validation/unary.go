package validation

import (
	"context"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Unary applies request-shape checks not expressible by generated PGV rules.
// Generated UnaryValidation must run first. Business invariants stay in use cases.
func Unary(ctx context.Context, req any, _ *grpc.UnaryServerInfo, next grpc.UnaryHandler) (any, error) {
	switch r := req.(type) {
	case *pb.UpdateProfileRequest:
		if err := ProfileMask(r); err != nil {
			return nil, err
		}
	case *pb.SetPrimaryResumeRequest:
		if r.ResumeId == nil {
			if r.ExpectedResumeVersion != nil || r.ExpectedDocumentVersion != nil {
				return nil, status.Error(codes.InvalidArgument, "resume versions require resume_id")
			}
		} else if r.ExpectedResumeVersion == nil || r.ExpectedDocumentVersion == nil {
			return nil, status.Error(codes.InvalidArgument, "both referenced resume versions are required")
		}
	}
	return next(ctx, req)
}
