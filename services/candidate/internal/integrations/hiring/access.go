package hiring

import (
	"context"
	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/domain"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type Reader interface {
	GetApplication(context.Context, *pb.GetApplicationRequest, ...grpc.CallOption) (*pb.GetApplicationResponse, error)
}

type Access struct{ Client Reader }

func (a Access) CheckSubmission(ctx context.Context, actor, application, candidate, resume, version uuid.UUID) error {
	ctx = metadata.NewOutgoingContext(ctx, metadata.Pairs("x-principal-sub", actor.String()))
	result, err := a.Client.GetApplication(ctx, &pb.GetApplicationRequest{ApplicationId: application.String()})
	if err != nil {
		switch status.Code(err) {
		case codes.PermissionDenied, codes.NotFound:
			return domain.ErrNotFound
		default:
			return domain.ErrDependency
		}
	}
	app := result.GetApplication()
	if app == nil || app.Id != application.String() || app.CandidateId != candidate.String() ||
		app.ResumeId != resume.String() || app.ResumeVersionId != version.String() ||
		app.CurrentStage == pb.PipelineStage_PIPELINE_STAGE_WITHDRAWN {
		return domain.ErrNotFound
	}
	return nil
}
