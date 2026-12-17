package grpc

import (
	"testing"

	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus"

	adminpb "github.com/krackl1n/careeria/contracts/gen/careeria/file/admin/v1"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/file/v1"
	"github.com/krackl1n/careeria/grpc/interceptor"
	grpcserver "github.com/krackl1n/careeria/grpc/server"
	bindinghandler "github.com/krackl1n/careeria/services/file/internal/transport/grpc/filebinding"
	uploadhandler "github.com/krackl1n/careeria/services/file/internal/transport/grpc/fileupload"
	"github.com/krackl1n/careeria/services/file/internal/transport/grpc/principal"
	bindingservice "github.com/krackl1n/careeria/services/file/internal/usecase/filebinding"
	uploadservice "github.com/krackl1n/careeria/services/file/internal/usecase/fileupload"
)

func TestNewServer(t *testing.T) {
	for _, tc := range []struct {
		name      string
		uploads   bool
		bindings  bool
		retention bool
		metrics   bool
		timeout   bool
		address   bool
		wantError bool
	}{
		{name: "valid"}, {name: "missing retention", retention: true, wantError: true}, {name: "missing uploads", uploads: true, wantError: true}, {name: "missing bindings", bindings: true, wantError: true},
		{name: "missing metrics", metrics: true, wantError: true}, {name: "missing timeout provider", timeout: true, wantError: true}, {name: "missing address", address: true, wantError: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var retention adminpb.FileRetentionServiceServer = &adminpb.UnimplementedFileRetentionServiceServer{}
			if tc.retention {
				retention = nil
			}
			var uploads pb.FileUploadServiceServer = &pb.UnimplementedFileUploadServiceServer{}
			var bindings pb.FileBindingServiceServer = &pb.UnimplementedFileBindingServiceServer{}
			metrics, err := interceptor.NewMetrics(interceptor.MetricsConfig{}, prometheus.NewRegistry())
			if err != nil {
				t.Fatal(err)
			}
			cfg := grpcserver.Config{Addr: "127.0.0.1:0"}
			var timeout *interceptor.MethodTimeoutConfig
			if tc.uploads {
				uploads = nil
			}
			if tc.bindings {
				bindings = nil
			}
			if tc.metrics {
				metrics = nil
			}
			if tc.timeout {
				timeout = &interceptor.MethodTimeoutConfig{}
			}
			if tc.address {
				cfg.Addr = ""
			}
			server, err := NewServer(cfg, nil, metrics, uploads, bindings, retention, timeout)
			if (err != nil) != tc.wantError {
				t.Fatalf("error = %v", err)
			}
			if server != nil {
				server.GRPC().Stop()
			}
		})
	}
}

func TestRPCServiceRegistration(t *testing.T) {
	for _, tc := range []struct {
		name    string
		methods int
	}{{pb.FileUploadService_ServiceDesc.ServiceName, 7}, {pb.FileBindingService_ServiceDesc.ServiceName, 6}, {adminpb.FileRetentionService_ServiceDesc.ServiceName, 1}} {
		t.Run(tc.name, func(t *testing.T) {
			f := newRPCFixture(t, nil, nil)
			services := f.server.GRPC().GetServiceInfo()
			info, ok := services[tc.name]
			if !ok || len(services) != 3 || len(info.Methods) != tc.methods {
				t.Fatalf("services = %v", services)
			}
		})
	}
}

func TestNewUploadHandler(t *testing.T) {
	for _, tc := range []struct {
		name           string
		missingService bool
		missingCaller  bool
		wantError      bool
	}{
		{name: "valid concrete usecase"},
		{name: "missing service", missingService: true, wantError: true},
		{name: "missing caller", missingCaller: true, wantError: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var service uploadhandler.Service = &uploadservice.Service{}
			r, err := principal.NewResolver(map[string]uuid.UUID{"candidate": uuid.New()})
			if err != nil {
				t.Fatal(err)
			}
			var callers uploadhandler.CallerResolver = r
			if tc.missingService {
				service = nil
			}
			if tc.missingCaller {
				callers = nil
			}
			_, err = uploadhandler.NewHandler(service, callers)
			if (err != nil) != tc.wantError {
				t.Fatalf("error = %v", err)
			}
		})
	}
}

func TestNewBindingHandler(t *testing.T) {
	for _, tc := range []struct {
		name           string
		missingService bool
		missingCaller  bool
		wantError      bool
	}{
		{name: "valid concrete usecase"},
		{name: "missing service", missingService: true, wantError: true},
		{name: "missing caller", missingCaller: true, wantError: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var service bindinghandler.Service = &bindingservice.Service{}
			r, err := principal.NewResolver(map[string]uuid.UUID{"candidate": uuid.New()})
			if err != nil {
				t.Fatal(err)
			}
			var callers bindinghandler.CallerResolver = r
			if tc.missingService {
				service = nil
			}
			if tc.missingCaller {
				callers = nil
			}
			_, err = bindinghandler.NewHandler(service, callers)
			if (err != nil) != tc.wantError {
				t.Fatalf("error = %v", err)
			}
		})
	}
}
