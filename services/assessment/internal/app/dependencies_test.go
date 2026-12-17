package app

import (
	"context"
	"net"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	fga "github.com/openfga/api/proto/openfga/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	candidate "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	retention "github.com/krackl1n/careeria/contracts/gen/careeria/file/admin/v1"
	file "github.com/krackl1n/careeria/contracts/gen/careeria/file/v1"
	hiring "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	runner "github.com/krackl1n/careeria/contracts/gen/careeria/runner/admin/v1"
	vacancy "github.com/krackl1n/careeria/contracts/gen/careeria/vacancy/v1"
)

type testPeers struct {
	fga.UnimplementedOpenFGAServiceServer
	candidate.UnimplementedCandidateQueryServiceServer
	hiring.UnimplementedApplicationServiceServer
	vacancy.UnimplementedVacancyQueryServiceServer
	retention.UnimplementedFileRetentionServiceServer
	file.UnimplementedFileBindingServiceServer
	runner.UnimplementedSandboxRunnerServiceServer
	actor     string
	company   string
	profile   string
	vacancy   string
	principal string
	suite     string
	binding   string
	operation atomic.Value
	retained  atomic.Bool
}

func startPeers(t *testing.T) (*testPeers, string) {
	t.Helper()
	p := &testPeers{
		actor: uuid.NewString(), company: uuid.NewString(), profile: uuid.NewString(),
		vacancy: uuid.NewString(), principal: uuid.NewString(), suite: uuid.NewString(), binding: uuid.NewString(),
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	server := grpc.NewServer(grpc.UnaryInterceptor(p.authenticate))
	fga.RegisterOpenFGAServiceServer(server, p)
	candidate.RegisterCandidateQueryServiceServer(server, p)
	hiring.RegisterApplicationServiceServer(server, p)
	vacancy.RegisterVacancyQueryServiceServer(server, p)
	retention.RegisterFileRetentionServiceServer(server, p)
	file.RegisterFileBindingServiceServer(server, p)
	runner.RegisterSandboxRunnerServiceServer(server, p)
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(server.Stop)
	return p, listener.Addr().String()
}

func (p *testPeers) authenticate(ctx context.Context, req any, info *grpc.UnaryServerInfo, next grpc.UnaryHandler) (any, error) {
	key, value := "x-principal-sub", p.actor
	switch {
	case strings.HasPrefix(info.FullMethod, "/openfga."):
		return next(ctx, req)
	case strings.HasPrefix(info.FullMethod, "/careeria.file."):
		value = p.principal
	case strings.HasPrefix(info.FullMethod, "/careeria.runner."):
		key, value = "authorization", "Bearer runner-test"
	}
	values := metadata.ValueFromIncomingContext(ctx, key)
	if len(values) != 1 || values[0] != value {
		return nil, status.Error(codes.Unauthenticated, "wrong credentials")
	}
	return next(ctx, req)
}

func (p *testPeers) GetStore(context.Context, *fga.GetStoreRequest) (*fga.GetStoreResponse, error) {
	return &fga.GetStoreResponse{}, nil
}

func (p *testPeers) Check(_ context.Context, r *fga.CheckRequest) (*fga.CheckResponse, error) {
	return &fga.CheckResponse{Allowed: r.GetTupleKey().GetUser() == "user:"+p.actor}, nil
}

func (p *testPeers) GetMyProfile(context.Context, *candidate.GetMyProfileRequest) (*candidate.GetMyProfileResponse, error) {
	return &candidate.GetMyProfileResponse{Profile: &candidate.MyProfile{Profile: &candidate.CandidateProfile{IdentityId: p.actor, CandidateId: p.profile}}}, nil
}

func (p *testPeers) GetApplication(_ context.Context, r *hiring.GetApplicationRequest) (*hiring.GetApplicationResponse, error) {
	return &hiring.GetApplicationResponse{Application: &hiring.Application{Id: r.ApplicationId, CandidateId: p.profile, VacancyId: p.vacancy}}, nil
}

func (p *testPeers) GetVacancyByID(_ context.Context, r *vacancy.GetVacancyByIDRequest) (*vacancy.GetVacancyByIDResponse, error) {
	if r.VacancyId != p.vacancy || r.View != vacancy.VacancyView_VACANCY_VIEW_COMPANY {
		return nil, status.Error(codes.NotFound, "vacancy")
	}
	card := &vacancy.VacancyCard{VacancyId: p.vacancy, CompanyId: p.company}
	return &vacancy.GetVacancyByIDResponse{Vacancy: &vacancy.Vacancy{Representation: &vacancy.Vacancy_CompanyVacancy{CompanyVacancy: &vacancy.CompanyVacancy{Card: card}}}}, nil
}

func (p *testPeers) ResolveRetainedFiles(_ context.Context, r *retention.ResolveRetainedFilesRequest) (*retention.ResolveRetainedFilesResponse, error) {
	if !p.retained.Load() || r.ResourceType != "assessment_revision" || r.Purpose != "assessment_test_suite" || len(r.FileIds) != 1 || r.FileIds[0] != p.suite {
		return nil, status.Error(codes.NotFound, "missing binding")
	}
	return &retention.ResolveRetainedFilesResponse{Files: []*retention.RetainedFile{{FileId: p.suite, BindingId: p.binding, Sha256: strings.Repeat("a", 64)}}}, nil
}

func (p *testPeers) GetDownloadURL(_ context.Context, r *file.GetDownloadURLRequest) (*file.GetDownloadURLResponse, error) {
	if r.FileId != p.suite || r.BindingId != p.binding {
		return nil, status.Error(codes.NotFound, "binding")
	}
	return &file.GetDownloadURLResponse{Url: "https://storage.invalid/test-suite", ExpiresAt: timestamppb.New(time.Now().Add(time.Minute))}, nil
}

func (p *testPeers) ListLanguages(context.Context, *runner.ListLanguagesRequest) (*runner.ListLanguagesResponse, error) {
	return &runner.ListLanguagesResponse{Languages: []string{"go"}}, nil
}

func (p *testPeers) Submit(_ context.Context, r *runner.SubmitRequest) (*runner.SubmitResponse, error) {
	if r.GetTestSuite().GetFileId() != p.suite || r.GetTestSuite().GetDownloadUrl() != "https://storage.invalid/test-suite" || r.SourceCode != "test source" {
		return nil, status.Error(codes.InvalidArgument, "invalid submission")
	}
	if p.operation.CompareAndSwap(nil, r.OperationId) {
		return nil, status.Error(codes.Unavailable, "lost acknowledgement")
	}
	if p.operation.Load() != r.OperationId {
		return nil, status.Error(codes.AlreadyExists, "changed operation")
	}
	return &runner.SubmitResponse{Execution: &runner.Execution{OperationId: r.OperationId, Status: runner.ExecutionStatus_EXECUTION_STATUS_RUNNING}}, nil
}

func (p *testPeers) Poll(_ context.Context, r *runner.PollRequest) (*runner.PollResponse, error) {
	if p.operation.Load() != r.OperationId {
		return nil, status.Error(codes.NotFound, "unknown operation")
	}
	return &runner.PollResponse{Execution: &runner.Execution{OperationId: r.OperationId, Status: runner.ExecutionStatus_EXECUTION_STATUS_PASSED}}, nil
}
