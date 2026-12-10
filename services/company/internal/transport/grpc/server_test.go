package grpc

import (
	"testing"

	"github.com/prometheus/client_golang/prometheus"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	"github.com/krackl1n/careeria/grpc/interceptor"
	grpcserver "github.com/krackl1n/careeria/grpc/server"
)

func TestNewServer(t *testing.T) {
	for _, tc := range []struct {
		name              string
		missingCompany    bool
		missingMembership bool
		missingMetrics    bool
		badTimeout        bool
		badAddress        bool
		wantError         bool
	}{
		{name: "valid dependencies"},
		{name: "company handler required", missingCompany: true, wantError: true},
		{name: "membership handler required", missingMembership: true, wantError: true},
		{name: "metrics required", missingMetrics: true, wantError: true},
		{name: "timeout provider required", badTimeout: true, wantError: true},
		{name: "address required", badAddress: true, wantError: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var companies pb.CompanyServiceServer = &pb.UnimplementedCompanyServiceServer{}
			var memberships pb.MembershipServiceServer = &pb.UnimplementedMembershipServiceServer{}
			metrics, err := interceptor.NewMetrics(interceptor.MetricsConfig{}, prometheus.NewRegistry())
			if err != nil {
				t.Fatal(err)
			}
			cfg := grpcserver.Config{Addr: "127.0.0.1:0"}
			if tc.missingCompany {
				companies = nil
			}
			if tc.missingMembership {
				memberships = nil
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
			server, err := NewServer(cfg, nil, metrics, companies, memberships, timeout)
			if (err != nil) != tc.wantError {
				t.Fatalf("error=%v", err)
			}
			if server != nil {
				server.GRPC().Stop()
			}
		})
	}
}
