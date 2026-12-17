package app

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/assessment/v1"
	"github.com/krackl1n/careeria/migration"
	"github.com/krackl1n/careeria/services/assessment/db"
)

func bootstrapDB(t *testing.T) {
	t.Helper()
	dsn := os.Getenv("ASSESSMENT_TEST_DSN")
	if dsn == "" {
		t.Skip("ASSESSMENT_TEST_DSN is not set")
	}
	admin, err := pgx.Connect(t.Context(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = admin.Close(context.Background()) })
	name := "assessment_app_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	identifier := pgx.Identifier{name}.Sanitize()
	if _, err := admin.Exec(t.Context(), "CREATE DATABASE "+identifier); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = admin.Exec(context.Background(), "DROP DATABASE "+identifier+" WITH (FORCE)") })
	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatal(err)
	}
	u.Path = "/" + name
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	cfg := migration.Config{DSN: u.String(), ServiceName: "assessment", Timeout: time.Minute, FS: db.Migrations()}
	if err := migration.Run(t.Context(), logger, cfg, migration.CommandUp); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ASSESSMENT_POSTGRES_CONNECTION_HOST", u.Hostname())
	if u.Port() != "" {
		t.Setenv("ASSESSMENT_POSTGRES_CONNECTION_PORT", u.Port())
	}
	t.Setenv("ASSESSMENT_POSTGRES_CONNECTION_DATABASE", name)
	t.Setenv("ASSESSMENT_POSTGRES_CONNECTION_USER", u.User.Username())
	password, _ := u.User.Password()
	t.Setenv("ASSESSMENT_POSTGRES_CONNECTION_PASSWORD", password)
}

func startApp(t *testing.T) (*testPeers, *grpc.ClientConn) {
	t.Helper()
	bootstrapDB(t)
	peers, target := startPeers(t)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := listener.Addr().String()
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"AUTHORIZATION", "IDENTITY", "CANDIDATE", "HIRING", "VACANCY", "RUNNER", "FILE"} {
		t.Setenv("ASSESSMENT_"+name+"_CLIENT_TARGET", target)
	}
	for key, value := range map[string]string{
		"CONFIG_FILE": "../../configs/config.yaml", "GRPC_SERVER_ADDR": address,
		"METRICS_ENABLED": "false", "LOGGER_LEVEL": "error",
		"AUTHORIZATION_STORE_ID": "test", "AUTHORIZATION_AUTHORIZATION_MODEL_ID": "test",
		"LIVE_KIT_API_URL": "http://localhost:7880", "LIVE_KIT_PUBLIC_URL": "ws://localhost:7880",
		"LIVE_KIT_API_SECRET": strings.Repeat("a", 32), "LIVE_KIT_API_KEY": "test",
		"IDENTITY_TOKEN": "identity-test", "RUNNER_TOKEN": "runner-test",
		"SERVICE_IDENTITIES":          fmt.Sprintf(`{"assessment":%q}`, peers.principal),
		"RUNNER_WORKER_POLL_INTERVAL": "25ms", "RUNNER_RETRY_BASE": "5ms", "EXPIRY_POLL_INTERVAL": "25ms",
	} {
		t.Setenv("ASSESSMENT_"+key, value)
	}

	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- Run(ctx) }()
	t.Cleanup(func() {
		cancel()
		select {
		case err := <-done:
			if err != nil {
				t.Error(err)
			}
		case <-time.After(5 * time.Second):
			t.Error("assessment shutdown timed out")
		}
	})
	conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithDefaultCallOptions(grpc.WaitForReady(true)))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return peers, conn
}

func TestRun(t *testing.T) {
	for _, tc := range []struct {
		name   string
		expire bool
	}{
		{name: "retry delivery and reconcile"},
		{name: "expire scheduled session", expire: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			peers, conn := startApp(t)
			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()
			ctx = metadata.AppendToOutgoingContext(ctx, "x-principal-sub", peers.actor)
			templates := pb.NewAssessmentTemplateServiceClient(conn)
			sessions := pb.NewSessionExecutionServiceClient(conn)

			created, err := templates.CreateTemplate(ctx, &pb.CreateTemplateRequest{CompanyId: peers.company, Title: "Go", CreateRequestId: uuid.NewString()})
			if err != nil {
				t.Fatal(err)
			}
			taskID := uuid.NewString()
			edited, err := templates.UpdateRevision(ctx, &pb.UpdateRevisionRequest{
				TemplateId: created.Template.Id, RevisionId: created.Revision.Id, ExpectedVersion: created.Revision.Version,
				Configuration: &pb.DraftRevisionInput{
					AssessmentType:   pb.AssessmentType_ASSESSMENT_TYPE_PRACTICAL_CODE,
					TimeLimitMinutes: proto.Uint32(10), PassingThresholdBasisPoints: proto.Uint32(6000),
					ScoringPolicy: &pb.ScoringPolicyInput{AlgorithmVersion: "v1", Strategy: &pb.ScoringPolicyInput_StrictAuto{StrictAuto: &pb.StrictAutoScoringInput{}}},
				},
				Tasks: []*pb.AssessmentTaskInput{{Id: taskID, Title: "Go", Instructions: "Go test", MaxScoreHundredths: 100, AllowedLanguages: []string{"go"}, TestSuiteFileId: &peers.suite}},
			})
			if err != nil {
				t.Fatal(err)
			}
			publish := &pb.PublishRevisionRequest{TemplateId: created.Template.Id, RevisionId: edited.Revision.Id, ExpectedVersion: edited.Revision.Version}
			if _, err := templates.PublishRevision(ctx, publish); status.Code(err) != codes.NotFound {
				t.Fatalf("missing file: %v", err)
			}
			peers.retained.Store(true)
			if _, err := templates.PublishRevision(ctx, publish); err != nil {
				t.Fatal(err)
			}

			window := time.Hour
			if tc.expire {
				window = 500 * time.Millisecond
			}
			assigned, err := sessions.AssignAssessment(ctx, &pb.AssignAssessmentRequest{
				CreateRequestId: uuid.NewString(), RevisionId: edited.Revision.Id, CandidateId: peers.profile,
				ApplicationId: uuid.NewString(), ValidUntil: timestamppb.New(time.Now().Add(window)),
			})
			if err != nil {
				t.Fatal(err)
			}
			id := assigned.Session.Id
			if tc.expire {
				for {
					details, err := sessions.GetSessionDetails(ctx, &pb.GetSessionDetailsRequest{SessionId: id})
					if err != nil {
						t.Fatal(err)
					}
					if details.Session.Status == pb.SessionStatus_SESSION_STATUS_EXPIRED {
						return
					}
					time.Sleep(25 * time.Millisecond)
				}
			}

			started, err := sessions.StartSession(ctx, &pb.StartSessionRequest{SessionId: id, ExpectedVersion: assigned.Session.Version})
			if err != nil {
				t.Fatal(err)
			}
			attempt, err := sessions.SubmitTaskSolution(ctx, &pb.SubmitTaskSolutionRequest{
				SessionId: id, ExpectedSessionVersion: started.Session.Version, TaskId: taskID, CreateRequestId: uuid.NewString(), Language: "go", SourceCode: "test source",
			})
			if err != nil {
				t.Fatal(err)
			}
			for {
				result, err := sessions.PollSubmissionResult(ctx, &pb.PollSubmissionResultRequest{SessionId: id, SubmissionId: attempt.Submission.Id})
				if err != nil {
					t.Fatal(err)
				}
				if result.Submission.Status == pb.SubmissionStatus_SUBMISSION_STATUS_PASSED {
					break
				}
				time.Sleep(25 * time.Millisecond)
			}
			finalized, err := sessions.FinalizeSession(ctx, &pb.FinalizeSessionRequest{SessionId: id, ExpectedVersion: attempt.SessionVersion})
			if err != nil {
				t.Fatal(err)
			}
			scored, err := sessions.CalculateSessionScore(ctx, &pb.CalculateSessionScoreRequest{SessionId: id, ExpectedVersion: finalized.Session.Version})
			if err != nil {
				t.Fatal(err)
			}
			if scored.GetSession().GetResult().GetScoreBasisPoints() != 10000 {
				t.Fatalf("score: %v", scored)
			}
		})
	}
}
