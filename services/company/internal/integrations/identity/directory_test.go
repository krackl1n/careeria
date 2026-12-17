package identity

import (
	"context"
	"fmt"
	"testing"

	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/identity/admin/v1"
	domain "github.com/krackl1n/careeria/services/company/internal/domain"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type directoryClientStub struct {
	response *pb.RequireActiveIdentitiesResponse
	err      error
	calls    int
	id       string
}

func (s *directoryClientStub) RequireActiveIdentities(_ context.Context, request *pb.RequireActiveIdentitiesRequest, _ ...grpc.CallOption) (*pb.RequireActiveIdentitiesResponse, error) {
	s.calls++
	s.id = request.IdentityIds[0]
	return s.response, s.err
}
func TestNewDirectory(t *testing.T) {
	for _, test := range []struct {
		name    string
		client  Client
		invalid bool
	}{
		{name: "configured client", client: &directoryClientStub{}},
		{name: "missing client", invalid: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			directory, err := NewDirectory(test.client)
			require.Equal(t, test.invalid, err != nil)
			if !test.invalid {
				require.NotNil(t, directory)
			}
		})
	}
}
func TestRequireIdentity(t *testing.T) {
	for _, test := range []struct {
		name            string
		code            codes.Code
		expected        error
		failed          bool
		emptyID         bool
		canceled        bool
		missingResponse bool
	}{
		{name: "active identity"},
		{name: "unknown or inactive identity", code: codes.NotFound, expected: domain.ErrNotFound},
		{name: "invalid request", code: codes.InvalidArgument, expected: domain.ErrInvalid},
		{name: "inactive identity state", code: codes.FailedPrecondition, expected: domain.ErrState},
		{name: "timeout", code: codes.DeadlineExceeded, expected: context.DeadlineExceeded},
		{name: "canceled RPC", code: codes.Canceled, expected: context.Canceled},
		{name: "unavailable", code: codes.Unavailable, failed: true},
		{name: "bad service credential", code: codes.Unauthenticated, failed: true},
		{name: "service denied", code: codes.PermissionDenied, failed: true},
		{name: "provider error", code: codes.Internal, failed: true},
		{name: "empty response", missingResponse: true, failed: true},
		{name: "empty identity", emptyID: true, expected: domain.ErrInvalid},
		{name: "canceled context", canceled: true, expected: context.Canceled},
	} {
		t.Run(test.name, func(t *testing.T) {
			client := &directoryClientStub{response: &pb.RequireActiveIdentitiesResponse{}}
			if test.code != codes.OK {
				client.err = fmt.Errorf("RPC: %w", status.Error(test.code, "private upstream details"))
			}
			if test.missingResponse {
				client.response = nil
			}
			directory, err := NewDirectory(client)
			require.NoError(t, err)
			id := uuid.New()
			if test.emptyID {
				id = uuid.Nil
			}
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			if test.canceled {
				cancel()
			}
			err = directory.RequireIdentity(ctx, id)
			if test.expected != nil {
				require.ErrorIs(t, err, test.expected)
			} else if test.failed {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
			if err != nil {
				require.NotContains(t, err.Error(), "private upstream details")
				_, isStatus := status.FromError(err)
				require.False(t, isStatus)
			}
			if test.emptyID || test.canceled {
				require.Zero(t, client.calls)
			} else {
				require.Equal(t, id.String(), client.id)
				require.Equal(t, 1, client.calls)
			}
		})
	}
}
