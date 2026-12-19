package hiring

import (
	"context"
	"errors"
	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/domain"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"testing"
)

type readerStub struct {
	actor uuid.UUID
	app   *pb.Application
	err   error
}

func (r *readerStub) GetApplication(ctx context.Context, req *pb.GetApplicationRequest, _ ...grpc.CallOption) (*pb.GetApplicationResponse, error) {
	md, _ := metadata.FromOutgoingContext(ctx)
	if len(md.Get("x-principal-sub")) != 1 || md.Get("x-principal-sub")[0] != r.actor.String() || req.ApplicationId != r.app.Id {
		return nil, status.Error(codes.Internal, "incorrect scope")
	}
	return &pb.GetApplicationResponse{Application: r.app}, r.err
}

func TestCheckSubmission(t *testing.T) {
	actor, id, candidate, resume, version := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	stub := &readerStub{actor: actor, app: &pb.Application{Id: id.String(), CandidateId: candidate.String(), ResumeId: resume.String(), ResumeVersionId: version.String(), CurrentStage: pb.PipelineStage_PIPELINE_STAGE_APPLIED}}
	access := Access{Client: stub}
	check := func(want error) {
		t.Helper()
		err := access.CheckSubmission(t.Context(), actor, id, candidate, resume, version)
		if !errors.Is(err, want) {
			t.Fatalf("got %v, want %v", err, want)
		}
	}
	check(nil)
	stub.app.ResumeVersionId = uuid.NewString()
	check(domain.ErrNotFound)
	stub.app.ResumeVersionId = version.String()
	stub.app.CurrentStage = pb.PipelineStage_PIPELINE_STAGE_WITHDRAWN
	check(domain.ErrNotFound)
	stub.app.CurrentStage = pb.PipelineStage_PIPELINE_STAGE_SCREENING
	stub.err = status.Error(codes.PermissionDenied, "not a participant")
	check(domain.ErrNotFound)
	stub.err = status.Error(codes.Unavailable, "offline")
	check(domain.ErrDependency)
}
