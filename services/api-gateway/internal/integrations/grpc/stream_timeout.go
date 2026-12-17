package grpcintegration

import (
	"context"
	"errors"
	"io"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func streamHandshakeTimeout(timeout time.Duration) grpc.StreamClientInterceptor {
	return func(ctx context.Context, desc *grpc.StreamDesc, connection *grpc.ClientConn, method string, streamer grpc.Streamer, options ...grpc.CallOption) (grpc.ClientStream, error) {
		if timeout <= 0 {
			return streamer(ctx, desc, connection, method, options...)
		}
		streamCtx, cancel := context.WithCancelCause(ctx)
		timer := time.AfterFunc(timeout, func() { cancel(context.DeadlineExceeded) })
		stream, err := streamer(streamCtx, desc, connection, method, options...)
		if err != nil {
			timer.Stop()
			cause := context.Cause(streamCtx)
			cancel(err)
			return nil, handshakeError(err, cause)
		}
		return &handshakeStream{ClientStream: stream, ctx: streamCtx, cancel: cancel, timer: timer}, nil
	}
}

type handshakeStream struct {
	grpc.ClientStream
	ctx    context.Context
	cancel context.CancelCauseFunc
	timer  *time.Timer
}

func (s *handshakeStream) Header() (metadata.MD, error) {
	header, err := s.ClientStream.Header()
	s.timer.Stop()
	return header, handshakeError(err, context.Cause(s.ctx))
}
func (s *handshakeStream) RecvMsg(message any) error {
	err := s.ClientStream.RecvMsg(message)
	s.timer.Stop()
	cause := context.Cause(s.ctx)
	if err != nil {
		s.cancel(err)
	}
	return handshakeError(err, cause)
}
func handshakeError(err, cause error) error {
	if errors.Is(cause, context.DeadlineExceeded) && !errors.Is(err, io.EOF) {
		return status.Error(codes.DeadlineExceeded, "upstream stream handshake timed out")
	}
	return err
}
