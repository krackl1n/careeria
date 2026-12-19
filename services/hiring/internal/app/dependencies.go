package app

import (
	"context"
	"errors"
	"fmt"
	grpcinterceptor "github.com/krackl1n/careeria/grpc/client/interceptor"
	"google.golang.org/grpc"
	"log/slog"
	"time"

	openfga "github.com/krackl1n/careeria/authz/openfga/grpc"
	"github.com/krackl1n/careeria/closer"
	grpcclient "github.com/krackl1n/careeria/grpc/client"
	sharedlogger "github.com/krackl1n/careeria/logger"
	"github.com/krackl1n/careeria/postgres"
	internalconfig "github.com/krackl1n/careeria/services/hiring/internal/config"
	sharedtracing "github.com/krackl1n/careeria/tracing"
)

type Dependencies struct {
	CandidateConnection *grpc.ClientConn
	VacancyConnection   *grpc.ClientConn
	CompanyConnection   *grpc.ClientConn

	Authorization  *openfga.Client
	Config         internalconfig.Config
	Logger         *slog.Logger
	Closer         *closer.Closer
	PostgresClient *postgres.Client
}

func buildDependencies(ctx context.Context) (result *Dependencies, err error) {
	if ctx == nil {
		return nil, fmt.Errorf("context is required")
	}

	cl := closer.New()
	defer func() {
		if err != nil {
			err = errors.Join(err, cl.Close())
		}
	}()

	cfg, err := internalconfig.Load()
	if err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}

	logger := sharedlogger.New(cfg.Logger, nil)
	sharedlogger.SetDefault(logger)

	tracing, err := sharedtracing.New(ctx, cfg.Tracing)
	if err != nil {
		return nil, fmt.Errorf("initialize tracing: %w", err)
	}
	cl.AddFunc(func() error {
		return tracing.Close(context.Background())
	})

	client, err := postgres.New(ctx, cfg.Postgres)
	if err != nil {
		return nil, fmt.Errorf("initialize postgres client: %w", err)
	}
	cl.Add(client)

	candidateConn, err := grpcclient.New(cfg.CandidateClient, grpc.WithChainUnaryInterceptor(grpcinterceptor.UnaryRequestID(), grpcinterceptor.UnaryValidation(), grpcinterceptor.UnaryMethodTimeout(grpcinterceptor.MethodTimeoutDeps{Provider: func(string) time.Duration { return cfg.IntegrationTimeout }})))
	if err != nil {
		return nil, fmt.Errorf("initialize candidate connection: %w", err)
	}
	cl.Add(candidateConn)
	vacancyConn, err := grpcclient.New(cfg.VacancyClient, grpc.WithChainUnaryInterceptor(grpcinterceptor.UnaryRequestID(), grpcinterceptor.UnaryValidation(), grpcinterceptor.UnaryMethodTimeout(grpcinterceptor.MethodTimeoutDeps{Provider: func(string) time.Duration { return cfg.IntegrationTimeout }})))
	if err != nil {
		return nil, fmt.Errorf("initialize vacancy connection: %w", err)
	}
	cl.Add(vacancyConn)
	companyConn, err := grpcclient.New(cfg.CompanyClient, grpc.WithChainUnaryInterceptor(grpcinterceptor.UnaryRequestID(), grpcinterceptor.UnaryValidation(), grpcinterceptor.UnaryMethodTimeout(grpcinterceptor.MethodTimeoutDeps{Provider: func(string) time.Duration { return cfg.IntegrationTimeout }})))
	if err != nil {
		return nil, fmt.Errorf("initialize company connection: %w", err)
	}
	cl.Add(companyConn)

	authConn, err := grpcclient.New(cfg.AuthorizationClient)
	if err != nil {
		return nil, fmt.Errorf("create Hiring OpenFGA connection: %w", err)
	}
	cl.Add(authConn)
	authorization, err := openfga.New(cfg.Authorization, authConn)
	if err != nil {
		return nil, err
	}
	if err := authorization.Ping(ctx); err != nil {
		return nil, fmt.Errorf("connect Hiring OpenFGA: %w", err)
	}
	return &Dependencies{
		Authorization:       authorization,
		CandidateConnection: candidateConn,
		VacancyConnection:   vacancyConn,
		CompanyConnection:   companyConn,

		Config:         cfg,
		Logger:         logger,
		Closer:         cl,
		PostgresClient: client,
	}, nil
}
