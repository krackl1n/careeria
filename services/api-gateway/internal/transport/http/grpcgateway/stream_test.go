package grpcgateway

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	gatewayruntime "github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	_ "github.com/krackl1n/careeria/contracts/gen/careeria/notification/v1"
	"github.com/stretchr/testify/require"
)

type deadlineWriter struct {
	http.ResponseWriter
	calls    int
	deadline time.Time
}

func (w *deadlineWriter) SetWriteDeadline(value time.Time) error {
	w.calls++
	w.deadline = value
	return nil
}
func TestPrepareStreamingResponse(t *testing.T) {
	for _, test := range []struct {
		name, method string
		calls        int
	}{
		{name: "no method"},
		{name: "unary", method: "/careeria.notification.v1.NotificationService/GetInbox"},
		{name: "stream", method: "/careeria.notification.v1.NotificationService/ConnectStream", calls: 1},
	} {
		t.Run(test.name, func(t *testing.T) {
			ctx := t.Context()
			if test.method != "" {
				var err error
				ctx, err = gatewayruntime.AnnotateContext(ctx, gatewayruntime.NewServeMux(), httptest.NewRequest(http.MethodGet, "/", nil), test.method)
				require.NoError(t, err)
			}
			writer := &deadlineWriter{ResponseWriter: httptest.NewRecorder()}
			require.NoError(t, prepareStreamingResponse(ctx, writer, nil))
			require.Equal(t, test.calls, writer.calls)
			require.True(t, writer.deadline.IsZero())
		})
	}
}
