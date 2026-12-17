package grpc

import (
	"testing"

	"github.com/prometheus/client_golang/prometheus"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
	"github.com/krackl1n/careeria/grpc/interceptor"
	grpcserver "github.com/krackl1n/careeria/grpc/server"
)

func TestNewServer(t *testing.T) {
	for _, tc := range []struct {
		name                string
		missingConversation bool
		missingMessaging    bool
		missingMetrics      bool
		badTimeout          bool
		badAddress          bool
		wantError           bool
	}{
		{name: "valid dependencies"},
		{name: "conversation handler required", missingConversation: true, wantError: true},
		{name: "messaging handler required", missingMessaging: true, wantError: true},
		{name: "metrics required", missingMetrics: true, wantError: true},
		{name: "timeout provider required", badTimeout: true, wantError: true},
		{name: "address required", badAddress: true, wantError: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var conversations pb.ConversationServiceServer = &pb.UnimplementedConversationServiceServer{}
			var messages pb.MessagingServiceServer = &pb.UnimplementedMessagingServiceServer{}
			metrics, err := interceptor.NewMetrics(interceptor.MetricsConfig{}, prometheus.NewRegistry())
			if err != nil {
				t.Fatal(err)
			}

			cfg := grpcserver.Config{Addr: "127.0.0.1:0"}
			if tc.missingConversation {
				conversations = nil
			}

			if tc.missingMessaging {
				messages = nil
			}

			if tc.missingMetrics {
				metrics = nil
			}

			if tc.badAddress {
				cfg.Addr = ""
			}

			var timeout *interceptor.MethodTimeoutConfig
			if tc.badTimeout {
				timeout = &interceptor.MethodTimeoutConfig{}
			}

			server, err := NewServer(cfg, nil, metrics, conversations, messages, timeout)
			if (err != nil) != tc.wantError {
				t.Fatalf("error=%v", err)
			}

			if server != nil {
				server.GRPC().Stop()
			}
		})
	}
}
