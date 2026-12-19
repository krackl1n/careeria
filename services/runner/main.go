package main

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"log"
	"net"
	"os"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/runner/admin/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type server struct {
	pb.UnimplementedSandboxRunnerServiceServer
	db     *pgxpool.Pool
	slot   chan struct{}
	origin string
}

var unavailable = status.Error(codes.Unavailable, "runner unavailable")

var languages = []string{"go", "python", "javascript"}

func (s *server) ListLanguages(context.Context, *pb.ListLanguagesRequest) (*pb.ListLanguagesResponse, error) {
	return &pb.ListLanguagesResponse{Languages: languages}, nil
}

func (s *server) find(ctx context.Context, id string, hash []byte) (*pb.Execution, error) {
	var saved []byte
	var state int32
	var elapsed int64
	err := s.db.QueryRow(ctx, "SELECT fingerprint,status,elapsed_ms FROM executions WHERE id=$1", id).Scan(&saved, &state, &elapsed)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, unavailable
	}
	if hash != nil && subtle.ConstantTimeCompare(hash, saved) != 1 {
		return nil, status.Error(codes.AlreadyExists, "operation id reused")
	}
	return &pb.Execution{OperationId: id, Status: pb.ExecutionStatus(state), ExecutionTimeMs: &elapsed}, nil
}
func (s *server) Poll(ctx context.Context, r *pb.PollRequest) (*pb.PollResponse, error) {
	if r.Validate() != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid operation")
	}
	v, err := s.find(ctx, r.OperationId, nil)
	if err != nil {
		return nil, err
	}
	if v == nil {
		return nil, status.Error(codes.NotFound, "operation not found")
	}
	return &pb.PollResponse{Execution: v}, nil
}
func (s *server) Submit(ctx context.Context, r *pb.SubmitRequest) (*pb.SubmitResponse, error) {
	if r.Validate() != nil || !slices.Contains(languages, r.Language) || r.TestSuite == nil {
		return nil, status.Error(codes.InvalidArgument, "expected supported language and suite")
	}
	select {
	case s.slot <- struct{}{}:
		defer func() { <-s.slot }()
	default:
		return nil, status.Error(codes.ResourceExhausted, "runner busy")
	}
	parts := []string{r.SubmissionId, r.TaskId, r.SourceCode, r.TestSuite.FileId, r.TestSuite.Sha256}
	if r.Language != "go" {
		parts = append(parts, r.Language)
	} // Preserve fingerprints of existing Go operations.
	data, _ := json.Marshal(parts)
	hash := sha256.Sum256(data)
	result, err := s.find(ctx, r.OperationId, hash[:])
	if err != nil {
		return nil, err
	}
	if result == nil {
		cases, err := fetchCases(ctx, r.TestSuite, s.origin)
		if err != nil {
			return nil, status.Error(codes.Unavailable, "test suite unavailable")
		}
		start := time.Now()
		state, err := execute(ctx, r.Language, r.SourceCode, cases)
		if err != nil || ctx.Err() != nil {
			return nil, unavailable
		}
		_, err = s.db.Exec(ctx, "INSERT INTO executions(id,fingerprint,status,elapsed_ms) VALUES ($1,$2,$3,$4) ON CONFLICT DO NOTHING", r.OperationId, hash[:], int32(state), time.Since(start).Milliseconds())
		if err != nil {
			return nil, unavailable
		}
		result, err = s.find(ctx, r.OperationId, hash[:])
		if err != nil {
			return nil, err
		}
	}
	return &pb.SubmitResponse{Execution: result}, nil
}
func main() {
	token := os.Getenv("RUNNER_TOKEN")
	if len(token) < 32 {
		log.Fatal("Missing runner credential")
	}
	ctx := context.Background()
	db, err := pgxpool.New(ctx, "")
	if err != nil {
		log.Fatal("runner database configuration error")
	}
	defer db.Close()
	_, err = db.Exec(ctx, `CREATE TABLE IF NOT EXISTS executions(id uuid PRIMARY KEY,fingerprint bytea NOT NULL,status integer NOT NULL,elapsed_ms bigint NOT NULL,created_at timestamptz NOT NULL DEFAULT now())`)
	if err != nil {
		log.Fatal("runner migration failed")
	}
	lis, err := net.Listen("tcp", ":50061")
	if err != nil {
		log.Fatal(err)
	}
	g := grpc.NewServer(grpc.MaxRecvMsgSize(512<<10), grpc.UnaryInterceptor(func(ctx context.Context, r any, _ *grpc.UnaryServerInfo, next grpc.UnaryHandler) (any, error) {
		headers := metadata.ValueFromIncomingContext(ctx, "authorization")
		if len(headers) != 1 || subtle.ConstantTimeCompare([]byte(headers[0]), []byte("Bearer "+token)) != 1 {
			return nil, status.Error(codes.Unauthenticated, "runner credential required")
		}
		return next(ctx, r)
	}))
	pb.RegisterSandboxRunnerServiceServer(g, &server{db: db, slot: make(chan struct{}, 1), origin: os.Getenv("SUITE_ORIGIN")})
	log.Fatal(g.Serve(lis))
}
