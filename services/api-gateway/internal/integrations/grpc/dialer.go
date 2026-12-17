package grpcintegration

import (
	"errors"
	"fmt"
	"strings"

	grpcclient "github.com/krackl1n/careeria/grpc/client"
	grpcclientinterceptor "github.com/krackl1n/careeria/grpc/client/interceptor"
	"github.com/krackl1n/careeria/services/api-gateway/internal/authn"
	"google.golang.org/grpc"
)

type Dialer struct {
	metrics *grpcclientinterceptor.Metrics
	timeout *grpcclientinterceptor.MethodTimeoutDeps
}

func NewDialer(metrics *grpcclientinterceptor.Metrics, timeouts ...*grpcclientinterceptor.MethodTimeoutDeps) (*Dialer, error) {
	if metrics == nil {
		return nil, errors.New("integration gRPC client metrics are required")
	}

	dialer := &Dialer{metrics: metrics}
	if len(timeouts) > 0 {
		dialer.timeout = timeouts[0]
	}
	return dialer, nil
}

func (d *Dialer) Dial(config grpcclient.Config, peerService string) (*grpc.ClientConn, error) {
	if strings.TrimSpace(peerService) == "" {
		return nil, errors.New("integration gRPC peer service is required")
	}

	unary := []grpc.UnaryClientInterceptor{}
	if d.timeout != nil {
		unary = append(unary, grpcclientinterceptor.UnaryMethodTimeout(*d.timeout))
	}
	unary = append(unary, grpcclientinterceptor.UnaryRequestID(), d.metrics.UnaryClientInterceptor(peerService), authn.UnaryPolicy(), grpcclientinterceptor.UnaryValidation())
	streamInterceptors := []grpc.StreamClientInterceptor{}
	if d.timeout != nil {
		streamInterceptors = append(streamInterceptors, streamHandshakeTimeout(d.timeout.Provider("")))
	}
	streamInterceptors = append(streamInterceptors, grpcclientinterceptor.StreamRequestID(), d.metrics.StreamClientInterceptor(peerService), authn.StreamPolicy(), grpcclientinterceptor.StreamValidation())
	connection, err := grpcclient.New(
		config,
		grpc.WithChainUnaryInterceptor(unary...),
		grpc.WithChainStreamInterceptor(streamInterceptors...),
	)
	if err != nil {
		return nil, fmt.Errorf("dial %s integration: %w", peerService, err)
	}

	return connection, nil
}
