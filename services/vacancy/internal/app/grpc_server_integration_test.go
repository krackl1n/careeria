package app

import (
	"context"
	"net"
	"os"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/vacancy/v1"
	grpcserver "github.com/krackl1n/careeria/grpc/server"
	"github.com/krackl1n/careeria/logger"
	"github.com/krackl1n/careeria/postgres"
	"github.com/krackl1n/careeria/services/vacancy/internal/config"
	domain "github.com/krackl1n/careeria/services/vacancy/internal/domain/vacancy"
	authorization "github.com/krackl1n/careeria/services/vacancy/internal/transport/grpc/vacancy"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
)

type activeCompanyDirectory struct{}

func (activeCompanyDirectory) ActiveCompanyName(context.Context, uuid.UUID, uuid.UUID) (string, error) {
	return "Test company", nil
}

type denyAuthorizer struct {
	allow atomic.Bool
	calls atomic.Int64
}

func (a *denyAuthorizer) Require(context.Context, authorization.Access) error {
	a.calls.Add(1)
	if a.allow.Load() {
		return nil
	}

	return domain.ErrPermissionDenied
}

type vacancyServerFixture struct {
	ctx         context.Context
	application *App
	authorizer  *denyAuthorizer
	command     pb.VacancyServiceClient
	query       pb.VacancyQueryServiceClient
}

func serverFixture(t *testing.T) *vacancyServerFixture {
	t.Helper()
	host := os.Getenv("VACANCY_TEST_POSTGRES_HOST")
	if host == "" {
		t.Skip("VACANCY_TEST_POSTGRES_HOST is not set")
	}

	port, err := strconv.Atoi(os.Getenv("VACANCY_TEST_POSTGRES_PORT"))
	if err != nil {
		t.Fatal(err)
	}

	cfg := postgres.DefaultConfig()
	cfg.Connection = postgres.ConnectionConfig{
		Host:     host,
		Port:     port,
		Database: "vacancy",
		User:     "vacancy",
		Password: "vacancy",
		SSLMode:  "disable",
	}
	ctx := context.Background()
	client, err := postgres.New(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = client.Close() })
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	addr := listener.Addr().String()
	listener.Close()
	log := logger.New(logger.Config{
		Level:   "error",
		Format:  logger.FormatJSON,
		Service: "vacancy",
	}, nil)
	authorizer := &denyAuthorizer{}
	application, err := New(&Dependencies{
		Config:   config.Config{GRPCServer: grpcserver.Config{Addr: addr}},
		Logger:   log,
		Postgres: client,
	}, WithAuthorization(authorizer), WithCompanyDirectory(activeCompanyDirectory{}))
	if err != nil {
		t.Fatal(err)
	}

	server, err := application.GRPCServer()
	if err != nil {
		t.Fatal(err)
	}

	go server.Start()
	t.Cleanup(func() { _ = server.Shutdown(context.Background()) })
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = conn.Close() })
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	t.Cleanup(cancel)
	command := pb.NewVacancyServiceClient(conn)
	query := pb.NewVacancyQueryServiceClient(conn)
	return &vacancyServerFixture{
		ctx:         ctx,
		application: application,
		authorizer:  authorizer,
		command:     command,
		query:       query,
	}
}

func serverVacancy(t *testing.T, f *vacancyServerFixture, published bool) *domain.Vacancy {
	t.Helper()
	now := time.Now().UTC().Truncate(time.Microsecond)
	v, err := domain.NewDraft(uuid.New(), uuid.New(), uuid.New(), domain.JobDescription{
		Title:       "Engineer",
		Description: strings.Repeat("a", 50),
		WorkFormat:  domain.WorkRemote,
		Skills: []domain.SkillRequirement{{
			Key:         "go",
			DisplayName: "Go",
		}},
	}, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.application.Vacancies().Create(f.ctx, v, uuid.New(), "hash"); err != nil {
		t.Fatal(err)
	}
	if published {
		if err := v.Publish(now); err != nil {
			t.Fatal(err)
		}
		if err := f.application.Vacancies().Update(f.ctx, v, 1); err != nil {
			t.Fatal(err)
		}
	}
	return v
}

func TestCreateDraftVacancyRPC(t *testing.T) {
	for _, tc := range []struct {
		name             string
		invalid          bool
		nested           bool
		missingPrincipal bool
		allow            bool
		want             codes.Code
	}{
		{
			name:  "allowed",
			allow: true,
		},
		{
			name: "denied",
			want: codes.PermissionDenied,
		},
		{
			name:             "missing principal",
			missingPrincipal: true,
			want:             codes.Unauthenticated,
		},
		{
			name:    "empty request",
			invalid: true,
			want:    codes.InvalidArgument,
		},
		{
			name:   "nested validation",
			nested: true,
			want:   codes.InvalidArgument,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := serverFixture(t)
			f.authorizer.allow.Store(tc.allow)
			ctx := metadata.AppendToOutgoingContext(f.ctx, "x-principal-sub", uuid.NewString())
			if tc.missingPrincipal {
				ctx = f.ctx
			}
			req := &pb.CreateDraftVacancyRequest{
				CreateRequestId: uuid.NewString(),
				CompanyId:       uuid.NewString(),
				Details: &pb.VacancyDetailsInput{
					Title:      "Engineer",
					WorkFormat: pb.WorkFormat_WORK_FORMAT_REMOTE,
				},
			}
			if tc.invalid {
				req = &pb.CreateDraftVacancyRequest{}
			}
			if tc.nested {
				req.Details.Title = ""
				req.Details.WorkFormat = pb.WorkFormat_WORK_FORMAT_UNSPECIFIED
			}
			_, err := f.command.CreateDraftVacancy(ctx, req, grpc.WaitForReady(true))
			if status.Code(err) != tc.want {
				t.Fatalf("error=%v, want %s", err, tc.want)
			}
			if tc.nested {
				found := false
				for _, detail := range status.Convert(err).Details() {
					if bad, ok := detail.(*errdetails.BadRequest); ok && len(bad.FieldViolations) > 0 {
						found = true
					}
				}
				if !found {
					t.Fatal("proto field violations lost")
				}
			}
			if (tc.invalid || tc.nested) && f.authorizer.calls.Load() != 0 {
				t.Fatal("invalid request reached authorization")
			}
		})
	}
}

func TestPublishVacancyRPC(t *testing.T) {
	for _, tc := range []struct {
		name  string
		allow bool
		want  codes.Code
	}{
		{
			"denied",
			false,
			codes.PermissionDenied,
		},
		{
			"allowed",
			true,
			codes.OK,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := serverFixture(t)
			v := serverVacancy(t, f, false)
			f.authorizer.allow.Store(tc.allow)
			ctx := metadata.AppendToOutgoingContext(f.ctx, "x-principal-sub", uuid.NewString())
			out, err := f.command.PublishVacancy(ctx, &pb.PublishVacancyRequest{
				VacancyId:       v.ID.String(),
				ExpectedVersion: 1,
			}, grpc.WaitForReady(true))
			if status.Code(err) != tc.want {
				t.Fatalf("error=%v, want %s", err, tc.want)
			}
			if err == nil && out.GetVacancyId() != v.ID.String() {
				t.Fatal("wrong published vacancy")
			}
		})
	}
}

func TestGetVacancyByIDRPC(t *testing.T) {
	for _, tc := range []struct {
		name      string
		published bool
		missing   bool
		badID     bool
		company   bool
		want      codes.Code
	}{
		{
			name: "draft hidden",
			want: codes.NotFound,
		},
		{
			name:      "public published",
			published: true,
		},
		{
			name:    "unknown company vacancy",
			missing: true,
			company: true,
			want:    codes.NotFound,
		},
		{
			name:  "invalid ID",
			badID: true,
			want:  codes.InvalidArgument,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := serverFixture(t)
			v := serverVacancy(t, f, tc.published)
			id := v.ID.String()
			if tc.missing {
				id = uuid.NewString()
			}
			if tc.badID {
				id = "bad"
			}
			req := &pb.GetVacancyByIDRequest{VacancyId: id}
			ctx := f.ctx
			if tc.company {
				req.View = pb.VacancyView_VACANCY_VIEW_COMPANY
				ctx = metadata.AppendToOutgoingContext(ctx, "x-principal-sub", uuid.NewString())
			}
			out, err := f.query.GetVacancyByID(ctx, req, grpc.WaitForReady(true))
			if status.Code(err) != tc.want {
				t.Fatalf("error=%v, want %s", err, tc.want)
			}
			if err == nil && out.GetVacancy().GetPublicVacancy().GetDetails().GetTitle() != "Engineer" {
				t.Fatal("public projection lost")
			}
		})
	}
}

func TestUpdateVacancyDetailsRPC(t *testing.T) {
	for _, tc := range []struct {
		name  string
		paths []string
	}{
		{
			"required title omitted",
			[]string{"title"},
		},
		{
			"unknown field",
			[]string{"identity_id"},
		},
		{
			"duplicate path",
			[]string{
				"title",
				"title",
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := serverFixture(t)
			v := serverVacancy(t, f, true)
			f.authorizer.allow.Store(true)
			ctx := metadata.AppendToOutgoingContext(f.ctx, "x-principal-sub", uuid.NewString())
			_, err := f.command.UpdateVacancyDetails(ctx, &pb.UpdateVacancyDetailsRequest{
				VacancyId:       v.ID.String(),
				ExpectedVersion: v.Version,
				UpdateMask:      &fieldmaskpb.FieldMask{Paths: tc.paths},
			}, grpc.WaitForReady(true))
			if status.Code(err) != codes.InvalidArgument {
				t.Fatalf("invalid update: %v", err)
			}
			if f.authorizer.calls.Load() != 0 {
				t.Fatal("invalid mask reached authorization")
			}
		})
	}
}
