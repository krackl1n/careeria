package grpcintegration

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type handshakeTestStream struct {
	grpc.ClientStream
	ctx   context.Context
	ready bool
}

func (s *handshakeTestStream) Header() (metadata.MD, error) {
	if s.ready {
		return metadata.MD{}, nil
	}
	<-s.ctx.Done()
	return nil, status.FromContextError(s.ctx.Err()).Err()
}
func TestStreamHandshakeTimeout(t *testing.T) {
	for _, test := range []struct {
		name     string
		ready    bool
		expected codes.Code
	}{
		{name: "backend does not send headers", expected: codes.DeadlineExceeded},
		{name: "established stream stays open", ready: true, expected: codes.OK},
	} {
		t.Run(test.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			stream, err := streamHandshakeTimeout(20*time.Millisecond)(ctx, &grpc.StreamDesc{ServerStreams: true}, nil, "/test/stream", func(ctx context.Context, _ *grpc.StreamDesc, _ *grpc.ClientConn, _ string, _ ...grpc.CallOption) (grpc.ClientStream, error) {
				return &handshakeTestStream{ctx: ctx, ready: test.ready}, nil
			})
			require.NoError(t, err)
			_, err = stream.Header()
			require.Equal(t, test.expected, status.Code(err))
			if test.ready {
				time.Sleep(40 * time.Millisecond)
				require.NoError(t, stream.(*handshakeStream).ctx.Err())
			}
		})
	}
}
