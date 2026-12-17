package grpc

import (
	"testing"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/file/admin/v1"
)

func TestResolveRetainedFiles(t *testing.T) {
	for _, tc := range []struct {
		name        string
		noPrincipal bool
		unknown     bool
		duplicate   bool
		want        codes.Code
	}{
		{name: "retained", want: codes.OK},
		{name: "missing service", noPrincipal: true, want: codes.Unauthenticated},
		{name: "unregistered service", unknown: true, want: codes.PermissionDenied},
		{name: "duplicate files", duplicate: true, want: codes.InvalidArgument},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newRPCFixture(t, nil, nil)
			ctx := t.Context()
			if !tc.noPrincipal {
				id := f.actor.String()
				if tc.unknown {
					id = uuid.NewString()
				}
				ctx = metadata.AppendToOutgoingContext(ctx, "x-principal-sub", id)
			}
			req := &pb.ResolveRetainedFilesRequest{FileIds: []string{f.file.Id}, Purpose: f.file.Purpose, ResourceType: f.binding.ResourceType, ResourceId: f.binding.ResourceId}
			if tc.duplicate {
				req.FileIds = append(req.FileIds, f.file.Id)
			}
			response, err := pb.NewFileRetentionServiceClient(f.conn).ResolveRetainedFiles(ctx, req)
			if status.Code(err) != tc.want {
				t.Fatalf("status: %v, want %s", err, tc.want)
			}
			if tc.want != codes.OK {
				if len(f.stub.calls) != 0 {
					t.Fatal("invalid request reached service")
				}
				return
			}
			if len(response.Files) != 1 || response.Files[0].FileId != f.file.Id || response.Files[0].BindingId != f.binding.Id {
				t.Fatal("wrong file binding")
			}
		})
	}
}
